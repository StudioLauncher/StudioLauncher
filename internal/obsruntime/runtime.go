// Package obsruntime installs, removes and starts OBS Studio versions.
//
// A Backend encapsulates how OBS is obtained and isolated on one platform:
//
//   - ZipBackend (Windows) uses the official ZIP archives from the OBS GitHub
//     releases and runs them in OBS' portable mode. Each version lives in its
//     own directory; the "config" directory OBS expects next to its binaries
//     is a junction into the active user space.
//   - FlatpakBackend (Linux) uses the official Flathub build. Each version is
//     installed into a private Flatpak installation (FLATPAK_USER_DIR) and
//     pinned to the Flathub commit of that version. Configuration is
//     redirected into the active user space through XDG_CONFIG_HOME.
//
// Manager keeps the registry of installed versions (versions.json) on top of
// a backend and records when each version was last used, which drives the
// clean-up dialog.
package obsruntime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"sort"
	"sync"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// ErrUnsupported is returned on platforms without a backend.
var ErrUnsupported = errors.New("this platform is not supported")

// Progress reports installation progress. stage is a short, translatable
// identifier ("download", "extract", "flatpak"); total is -1 if unknown.
type Progress func(stage string, done, total int64)

// Available is an OBS version that can be installed.
type Available struct {
	Backend    string
	Version    obsver.Version
	Prerelease bool
	Published  time.Time
	ReleaseURL string

	// ZipBackend
	URL    string
	SHA256 string
	Size   int64

	// FlatpakBackend
	Remote string
	Branch string
	// Candidates are the Flathub commits that probably carry this version,
	// newest first.
	Candidates []string

	// Unavailable marks versions that exist upstream but cannot be
	// installed with this backend (no Flathub build, Flatpak missing).
	Unavailable bool
}

// Installed is an installed OBS version.
type Installed struct {
	Backend string         `json:"backend"`
	Version obsver.Version `json:"version"`
	Path    string         `json:"path"`
	// Executable is the OBS binary relative to Path (ZipBackend). Empty
	// entries written by older launcher versions fall back to the x64 path.
	Executable  string    `json:"executable,omitempty"`
	Branch      string    `json:"branch,omitempty"`
	Commit      string    `json:"commit,omitempty"`
	InstalledAt time.Time `json:"installed_at"`
	LastUsed    time.Time `json:"last_used,omitzero"`
}

// FlatpakPlugin is a plugin delivered as Flatpak extension.
type FlatpakPlugin struct {
	Module string
	Ref    string
}

// LaunchRequest carries everything a backend needs to start OBS.
type LaunchRequest struct {
	// ConfigDir contains the "obs-studio" configuration directory.
	ConfigDir string
	// OBSConfig is ConfigDir/obs-studio.
	OBSConfig obsconfig.Root
	// SpaceRoot is the active user space; sandboxed backends must grant
	// access to it.
	SpaceRoot string
	// XDGDir is a private directory for XDG data and cache homes.
	XDGDir     string
	Profile    string
	Collection string
	// RunDir is a scratch directory owned by this launch.
	RunDir string

	// Plugins linked into a per-launch plugin tree: store, system wide,
	// custom and built-in plugins. The FlatpakBackend uses it for plugins
	// that are not Flatpak extensions.
	Plugins []plugin.Installed
	// FlatpakPlugins to enable and FlatpakDisabled modules to disable
	// (FlatpakBackend).
	FlatpakPlugins  []FlatpakPlugin
	FlatpakDisabled []string
	// ExtraPaths are additional directories the started OBS needs to
	// access, such as an assets directory outside the space.
	ExtraPaths []string
	// Env are additional environment variables (KEY=value) for OBS.
	Env []string
}

// Prepared is a ready-to-start OBS process.
type Prepared struct {
	Cmd *exec.Cmd
	// Cleanup reverts temporary changes (links, marker files). It must be
	// called after the process has exited, also on failure.
	Cleanup func() error
}

// Backend is implemented per platform.
type Backend interface {
	// Name identifies the backend in versions.json.
	Name() string
	// PluginPlatform is the catalog platform the backend consumes.
	PluginPlatform() string
	// Available lists installable versions, newest first.
	Available(ctx context.Context, includePrerelease bool) ([]Available, error)
	// Install installs a version and returns its registry entry.
	Install(ctx context.Context, a Available, p Progress) (Installed, error)
	// Uninstall removes an installed version from disk.
	Uninstall(ctx context.Context, inst Installed) error
	// Prepare builds the OBS command for a launch.
	Prepare(ctx context.Context, inst Installed, req LaunchRequest) (*Prepared, error)
}

// Manager combines a backend with the registry of installed versions and
// the repositories of custom builds.
type Manager struct {
	Backend Backend
	File    string
	// HTTP, UserAgent and CacheDir are used for the release lists of
	// custom build repositories (see SetSources).
	HTTP      *http.Client
	UserAgent string
	CacheDir  string
	// GitHubAPI overrides the GitHub API address (tests).
	GitHubAPI string

	mu      sync.Mutex
	sources []string
}

type registry struct {
	Version   int         `json:"version"`
	Installed []Installed `json:"installed"`
}

func (m *Manager) load() (registry, error) {
	var r registry
	if err := jsonfile.ReadOptional(m.File, &r); err != nil {
		return registry{}, err
	}
	return r, nil
}

func (m *Manager) save(r registry) error {
	r.Version = 1
	return jsonfile.Write(m.File, r)
}

// List returns installed versions of the active backend, newest first.
func (m *Manager) List() ([]Installed, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, err := m.load()
	if err != nil {
		return nil, err
	}
	var out []Installed
	for _, i := range r.Installed {
		if i.Backend == m.Backend.Name() {
			out = append(out, i)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[b].Version.Less(out[a].Version) })
	return out, nil
}

// Get returns the installed entry for version v.
func (m *Manager) Get(v string) (Installed, bool) {
	list, _ := m.List()
	for _, i := range list {
		if i.Version.String() == v {
			return i, true
		}
	}
	return Installed{}, false
}

// Latest returns the newest installed version. Pre-releases are only
// considered when includePrerelease is set.
func (m *Manager) Latest(includePrerelease bool) (Installed, bool) {
	list, _ := m.List()
	for _, i := range list {
		if includePrerelease || !i.Version.Prerelease() {
			return i, true
		}
	}
	if len(list) > 0 {
		return list[0], true
	}
	return Installed{}, false
}

// Install installs a and records it. An existing entry for the same version
// is replaced.
func (m *Manager) Install(ctx context.Context, a Available, p Progress) (Installed, error) {
	inst, err := m.Backend.Install(ctx, a, p)
	if err != nil {
		return Installed{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, err := m.load()
	if err != nil {
		return Installed{}, err
	}
	kept := r.Installed[:0]
	for _, i := range r.Installed {
		if i.Backend != inst.Backend || !i.Version.Equal(inst.Version) {
			kept = append(kept, i)
		}
	}
	r.Installed = append(kept, inst)
	return inst, m.save(r)
}

// extensionDeployer is implemented by backends that install plugins into
// the OBS installation (FlatpakBackend: Flatpak extensions).
type extensionDeployer interface {
	deployExtension(ctx context.Context, inst Installed, r ExtensionRequest) (Extension, error)
	extensionVersions(ref string) []string
}

// ErrNoExtensions is returned by DeployExtension for backends without
// plugin extensions.
var ErrNoExtensions = errors.New("this OBS installation has no plugin extensions")

// DeployExtension installs the plugin extension of r into the installation
// of inst, or switches it to the build r selects (see FlatpakBackend). The
// start installs missing extensions as well, but without choosing a build.
func (m *Manager) DeployExtension(ctx context.Context, inst Installed, r ExtensionRequest) (Extension, error) {
	if d, ok := m.Backend.(extensionDeployer); ok {
		return d.deployExtension(ctx, inst, r)
	}
	return Extension{}, ErrNoExtensions
}

// ExtensionVersions returns the versions of the plugin extension ref that
// were deployed on this computer and can be chosen again, newest first.
func (m *Manager) ExtensionVersions(ref string) []string {
	if d, ok := m.Backend.(extensionDeployer); ok {
		return d.extensionVersions(ref)
	}
	return nil
}

// Remove uninstalls version v and deletes its registry entry.
func (m *Manager) Remove(ctx context.Context, v string) error {
	inst, ok := m.Get(v)
	if !ok {
		return fmt.Errorf("version %s is not installed", v)
	}
	if err := m.Backend.Uninstall(ctx, inst); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, err := m.load()
	if err != nil {
		return err
	}
	kept := r.Installed[:0]
	for _, i := range r.Installed {
		if i.Backend != inst.Backend || !i.Version.Equal(inst.Version) {
			kept = append(kept, i)
		}
	}
	r.Installed = kept
	return m.save(r)
}

// Touch records that version v has just been used.
func (m *Manager) Touch(v string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, err := m.load()
	if err != nil {
		return err
	}
	for i := range r.Installed {
		if r.Installed[i].Backend == m.Backend.Name() && r.Installed[i].Version.String() == v {
			r.Installed[i].LastUsed = time.Now()
		}
	}
	return m.save(r)
}

// Size returns the disk usage of an installed version.
func (m *Manager) Size(inst Installed) int64 {
	n, _ := fsutil.DirSize(inst.Path)
	return n
}
