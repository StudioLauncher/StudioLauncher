package obsruntime

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/archive"
	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/softgl"
)

// MinZipVersion is the oldest OBS version offered for download. Older
// releases use plugin and configuration layouts that are not supported.
const MinZipVersion = "30.0.0"

// ZipBackend manages portable OBS installations from the official ZIP
// archives (Windows).
type ZipBackend struct {
	Releases  *ghrelease.Client
	Dir       string // installation root, one sub directory per version
	Downloads string
	HTTP      *http.Client
	UserAgent string
	// Arch is "x64" or "arm64".
	Arch string
	// ReleaseMaxAge limits how often the release list is refreshed.
	ReleaseMaxAge time.Duration
}

// Name implements Backend.
func (b *ZipBackend) Name() string { return "windows-zip-" + b.Arch }

// PluginPlatform implements Backend.
func (b *ZipBackend) PluginPlatform() string {
	if b.Arch == "arm64" {
		return plugin.PlatformWindowsARM64
	}
	return plugin.PlatformWindowsX64
}

// Asset name patterns in order of preference. OBS has renamed its archives
// several times; the list covers 30.0 up to the current naming scheme.
func assetPatterns(arch string) []*regexp.Regexp {
	if arch == "arm64" {
		return []*regexp.Regexp{regexp.MustCompile(`(?i)^OBS-Studio-.+-Windows-arm64\.zip$`)}
	}
	return []*regexp.Regexp{
		regexp.MustCompile(`(?i)^OBS-Studio-.+-Windows-x64\.zip$`),
		regexp.MustCompile(`(?i)^OBS-Studio-.+-Windows\.zip$`),
		regexp.MustCompile(`(?i)^OBS-Studio-.+-Full-x64\.zip$`),
		regexp.MustCompile(`(?i)^OBS-Studio-[0-9][0-9.]*(-(beta|rc)[0-9]+)?\.zip$`),
	}
}

// PickAsset selects the portable archive for arch from a release.
func PickAsset(rel ghrelease.Release, arch string) (ghrelease.Asset, bool) {
	for _, re := range assetPatterns(arch) {
		for _, a := range rel.Assets {
			n := strings.ToLower(a.Name)
			if strings.Contains(n, "pdb") || strings.Contains(n, "installer") || strings.Contains(n, "symbols") {
				continue
			}
			if re.MatchString(a.Name) {
				return a, true
			}
		}
	}
	return ghrelease.Asset{}, false
}

// customAssetPattern matches the portable archive of a custom build when it
// is not named like the official one.
func customAssetPattern(arch string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)windows.*` + arch + `.*\.zip$`)
}

// customAvailable implements customBuilds: the release needs a ZIP archive
// for the architecture, named like the official one or containing
// "windows" and the architecture, with a published SHA-256 digest.
func (b *ZipBackend) customAvailable(rel ghrelease.Release, v obsver.Version) (Available, bool) {
	a, ok := PickAsset(rel, b.Arch)
	if !ok {
		re := customAssetPattern(b.Arch)
		for _, x := range rel.Assets {
			n := strings.ToLower(x.Name)
			if re.MatchString(x.Name) && !strings.Contains(n, "pdb") && !strings.Contains(n, "symbols") && !strings.Contains(n, "installer") {
				a, ok = x, true
				break
			}
		}
	}
	if !ok {
		return Available{}, false
	}
	sum := assetDigest(rel, a)
	if sum == "" {
		slog.Info("custom OBS build without SHA-256 digest skipped", "version", v.String(), "asset", a.Name)
		return Available{}, false
	}
	return Available{Backend: b.Name(), Version: v, URL: a.URL, SHA256: sum, Size: a.Size}, true
}

// Available implements Backend.
func (b *ZipBackend) Available(ctx context.Context, includePrerelease bool) ([]Available, error) {
	rels, err := b.Releases.List(ctx, b.ReleaseMaxAge)
	if len(rels) == 0 && err != nil {
		return nil, err
	}
	minV := obsver.MustParse(MinZipVersion)
	var out []Available
	for _, r := range rels {
		v, perr := obsver.Parse(r.TagName)
		if perr != nil || v.Less(minV) {
			continue
		}
		pre := r.Prerelease || v.Prerelease()
		if pre && !includePrerelease {
			continue
		}
		a, ok := PickAsset(r, b.Arch)
		if !ok {
			continue
		}
		sum := a.SHA256()
		if sum == "" {
			sum = r.ChecksumFromBody(a.Name)
		}
		out = append(out, Available{
			Backend: b.Name(), Version: v, Prerelease: pre, Published: r.PublishedAt,
			ReleaseURL: r.HTMLURL, URL: a.URL, SHA256: sum, Size: a.Size,
		})
	}
	sortAvailable(out)
	// err is non-nil when a cached list was returned after a network error;
	// the caller may show it as a warning.
	return out, err
}

// Install implements Backend.
func (b *ZipBackend) Install(ctx context.Context, a Available, p Progress) (Installed, error) {
	if p == nil {
		p = func(string, int64, int64) {}
	}
	if a.SHA256 == "" {
		slog.Warn("no checksum published for OBS archive; integrity relies on TLS only", "version", a.Version.String())
	}
	zipPath := filepath.Join(b.Downloads, fmt.Sprintf("OBS-Studio-%s-%s.zip", a.Version.PathName(), b.Arch))
	if _, err := download.File(ctx, a.URL, zipPath, download.Options{
		Client: b.HTTP, UserAgent: b.UserAgent, SHA256: a.SHA256,
		Progress: func(done, total int64) { p("download", done, total) },
	}); err != nil {
		return Installed{}, err
	}
	defer os.Remove(zipPath)

	p("extract", 0, -1)
	final := filepath.Join(b.Dir, a.Version.PathName())
	staging := final + ".partial"
	if err := fsutil.RemoveTree(staging); err != nil {
		return Installed{}, err
	}
	if err := archive.ExtractZip(zipPath, staging); err != nil {
		_ = fsutil.RemoveTree(staging)
		return Installed{}, err
	}
	exe, err := fsutil.FindFile(staging, "obs64.exe", 4)
	if err != nil {
		_ = fsutil.RemoveTree(staging)
		return Installed{}, fmt.Errorf("archive does not contain obs64.exe: %w", err)
	}
	// The OBS root is two levels above bin/64bit/obs64.exe.
	rel, _ := filepath.Rel(staging, filepath.Dir(filepath.Dir(filepath.Dir(exe))))

	if err := b.removeDir(final); err != nil {
		return Installed{}, err
	}
	if err := os.Rename(staging, final); err != nil {
		return Installed{}, err
	}
	root := filepath.Join(final, rel)
	if err := os.WriteFile(filepath.Join(root, "portable_mode.txt"), nil, 0o644); err != nil {
		return Installed{}, err
	}
	exeRel, err := filepath.Rel(filepath.Join(staging, rel), exe)
	if err != nil {
		return Installed{}, err
	}
	p("extract", 1, 1)
	return Installed{Backend: b.Name(), Version: a.Version, Path: root, Executable: exeRel, InstalledAt: time.Now()}, nil
}

// removeDir deletes an installation directory after removing a possibly
// remaining config junction and moving a configuration that was moved in
// for a session back to its space. fsutil.RemoveTree never follows links,
// the explicit unlink only makes the intent obvious.
func (b *ZipBackend) removeDir(dir string) error {
	var recoverErr error
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Name() == "config" {
			if fi, err := os.Lstat(p); err == nil && fsutil.IsLink(fi) {
				_ = fsutil.UnlinkDir(p)
			} else if err := RecoverConfig(p); err != nil {
				// A configuration moved here for a session must never be
				// deleted together with the installation.
				recoverErr = err
			}
			return filepath.SkipDir
		}
		return nil
	})
	if recoverErr != nil {
		return recoverErr
	}
	return fsutil.RemoveTree(dir)
}

// Uninstall implements Backend.
func (b *ZipBackend) Uninstall(_ context.Context, inst Installed) error {
	dir := filepath.Join(b.Dir, inst.Version.PathName())
	rel, err := filepath.Rel(b.Dir, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("refusing to remove %s outside of %s", dir, b.Dir)
	}
	return b.removeDir(dir)
}

// Prepare implements Backend.
func (b *ZipBackend) Prepare(_ context.Context, inst Installed, req LaunchRequest) (*Prepared, error) {
	exe := filepath.Join(inst.Path, "bin", "64bit", "obs64.exe")
	if inst.Executable != "" {
		exe = filepath.Join(inst.Path, inst.Executable)
	}
	if _, err := os.Stat(exe); err != nil {
		return nil, fmt.Errorf("OBS %s is damaged or incomplete (%s missing); reinstall it", inst.Version, exe)
	}
	// Re-create the marker in case a user or antivirus removed it; without
	// it OBS would write into %APPDATA% instead of the user space.
	if err := os.WriteFile(filepath.Join(inst.Path, "portable_mode.txt"), nil, 0o644); err != nil {
		return nil, err
	}

	link := filepath.Join(inst.Path, "config")
	detach, err := attachConfig(link, req.ConfigDir)
	if err != nil {
		return nil, err
	}

	pluginEnv, err := plugin.Assemble(req.RunDir, inst.Version, req.Plugins)
	if err != nil {
		_ = detach()
		return nil, err
	}

	args := []string{"--portable", "--disable-updater"}
	if req.Profile != "" {
		args = append(args, "--profile", req.Profile)
	}
	if req.Collection != "" {
		args = append(args, "--collection", req.Collection)
	}
	cmd := exec.Command(exe, args...)
	// OBS resolves its data and portable config relative to the working
	// directory, which therefore has to be the directory of obs64.exe.
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = append(append(cleanEnv(), pluginEnv...), req.Env...)

	return &Prepared{
		Cmd:     cmd,
		Cleanup: detach,
	}, nil
}

func timestamp() string { return time.Now().Format("20060102-150405") }

// replaceWithLink makes link point to target. A real directory found at
// link (created when the version was started outside the launcher) is kept
// as a timestamped backup rather than deleted.
func replaceWithLink(link, target string) error {
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	fi, err := os.Lstat(link)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	case fsutil.IsLink(fi):
		if err := fsutil.UnlinkDir(link); err != nil {
			return err
		}
	default:
		backup := link + ".backup-" + timestamp()
		slog.Warn("moving unmanaged OBS config directory aside", "from", link, "to", backup)
		if err := os.Rename(link, backup); err != nil {
			return err
		}
	}
	return fsutil.LinkDir(target, link)
}

// cleanEnv returns the process environment without plugin path variables
// inherited from the user's environment, so that only the plugins selected
// in the launch profile are loaded. The variables that select the software
// renderer for the launcher window are removed as well; OBS renders with
// Direct3D and must not inherit them.
func cleanEnv() []string {
	soft := softgl.Active()
	var out []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(k) {
		case plugin.EnvPluginsPath, plugin.EnvPluginsDataPath, "OBS_LEGACY_PLUGINS_PATH", "OBS_LEGACY_PLUGINS_DATA_PATH",
			softgl.EnvActive, appdir.EnvExecutable, appdir.EnvRestart:
			continue
		case "GALLIUM_DRIVER":
			if soft {
				continue
			}
		}
		out = append(out, kv)
	}
	return out
}

// sortAvailable sorts newest first; for the same version the official
// build comes first and custom builds follow by repository.
func sortAvailable(a []Available) {
	sort.SliceStable(a, func(i, j int) bool {
		if c := a[i].Version.Compare(a[j].Version); c != 0 {
			return c > 0
		}
		return a[i].Version.Source() < a[j].Version.Source()
	})
}
