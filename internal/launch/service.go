// Package launch ties the building blocks together into the operations the
// user interface offers: installing OBS versions, resolving plugins,
// starting a launch profile and cleaning up afterwards.
//
// The package contains no GUI code, so every operation can be exercised from
// tests and, if needed in the future, from a command line front end.
package launch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/StudioLauncher/StudioLauncher/catalog"
	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// OBSRepo is the GitHub repository OBS releases are read from.
const OBSRepo = "obsproject/obs-studio"

// ProjectCatalogURL is the plugin catalog in the project repository. The
// launcher uses it instead of the embedded copy when it carries a higher
// revision. The repository being unreachable is not an error.
const ProjectCatalogURL = "https://raw.githubusercontent.com/StudioLauncher/StudioLauncher/main/catalog/plugins.json"

// Service is the application core used by the user interface.
type Service struct {
	Layout    appdir.Layout
	HTTP      *http.Client
	UserAgent string
	Runtimes  *obsruntime.Manager
	Plugins   plugin.Store
	Spaces    space.Store
	// LocalPluginsDir is the system wide OBS plugin folder that other
	// software installs plugins into (Windows: ProgramData). Empty
	// disables the detection.
	LocalPluginsDir string
	// Custom holds the plugins provided by the user.
	Custom plugin.CustomStore
	// OBSElevated starts OBS with administrator rights on Windows, which
	// OBS needs to raise the GPU priority of its renderer.
	OBSElevated bool
	// VirtualCam provides the virtual camera of OBS: it is set up on
	// Windows and checked on Linux before OBS starts (see virtualCam).
	VirtualCam       bool
	virtualCamHinted bool
	// OBSMenuText is the translated text of the Tools menu entry that the
	// StudioLauncher module adds to OBS. Empty disables the module.
	OBSMenuText string

	mu      sync.RWMutex
	catalog plugin.Catalog
}

// New wires up a Service for the data root described by layout. It returns
// obsruntime.ErrUnsupported (together with a usable Service for everything
// except OBS management) on platforms without a backend.
func New(layout appdir.Layout) (*Service, error) {
	hc := &http.Client{Timeout: 0, Transport: http.DefaultTransport}
	ua := buildinfo.UserAgent()
	rel := &ghrelease.Client{
		HTTP: &http.Client{Timeout: 30 * time.Second}, Repo: OBSRepo, UserAgent: ua,
		CacheFile: filepath.Join(layout.Cache(), "obs-releases.json"),
	}
	s := &Service{
		Layout: layout, HTTP: hc, UserAgent: ua,
		Plugins: plugin.Store{Root: layout.Plugins(), Downloads: layout.Downloads(), HTTP: hc, UserAgent: ua},
		Spaces:  space.Store{Dir: layout.Spaces()},
		Custom:  plugin.CustomStore{Root: layout.CustomPlugins()},
	}
	s.catalog = s.baseCatalog()
	if runtime.GOOS == "windows" {
		if pd := os.Getenv("ProgramData"); pd != "" {
			s.LocalPluginsDir = filepath.Join(pd, "obs-studio", "plugins")
		}
	}
	be, err := obsruntime.Default(obsruntime.Config{
		RuntimesDir: layout.Runtimes(), DownloadsDir: layout.Downloads(), CacheDir: layout.Cache(),
		HTTP: hc, UserAgent: ua, Releases: rel,
	})
	if err != nil {
		return s, err
	}
	s.Runtimes = &obsruntime.Manager{
		Backend: be, File: layout.VersionsFile(),
		HTTP: &http.Client{Timeout: 30 * time.Second}, UserAgent: ua, CacheDir: layout.Cache(),
	}
	return s, nil
}

func (s *Service) catalogCacheFile(i int) string {
	return filepath.Join(s.Layout.Cache(), fmt.Sprintf("catalog-%d.json", i))
}

// Catalog returns the current plugin catalog.
func (s *Service) Catalog() plugin.Catalog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.catalog
}

func (s *Service) projectCacheFile() string {
	return filepath.Join(s.Layout.Cache(), "catalog-project.json")
}

// baseCatalog returns the embedded catalog or the cached copy of the
// project catalog, whichever has the higher revision.
func (s *Service) baseCatalog() plugin.Catalog {
	base, _ := plugin.Parse(catalog.Embedded)
	if data, err := os.ReadFile(s.projectCacheFile()); err == nil {
		if c, err := plugin.Parse(data); err == nil && c.Revision > base.Revision {
			return c
		}
	}
	return base
}

// LocalPlugins lists plugins that other software installed system wide for
// the platform of the OBS backend, such as the Stream Deck integration.
func (s *Service) LocalPlugins() []plugin.Installed {
	if s.Runtimes == nil || s.LocalPluginsDir == "" {
		return nil
	}
	return plugin.LocalPlugins(s.LocalPluginsDir, s.Runtimes.Backend.PluginPlatform())
}

// RefreshCatalog rebuilds the plugin catalog. The base is the embedded
// catalog; with online set, the project catalog is downloaded and replaces
// it when its revision is higher. The user's extra catalogs are merged on
// top (later sources win). Failures of the project catalog are only
// logged, failures of extra catalogs are returned joined. The catalog is
// updated with whatever could be loaded, so an unreachable source never
// removes plugins.
func (s *Service) RefreshCatalog(ctx context.Context, extra []string, online bool) error {
	base := s.baseCatalog()
	if online {
		c, err := plugin.Fetch(ctx, &http.Client{Timeout: 20 * time.Second}, ProjectCatalogURL, s.UserAgent, "")
		switch {
		case err != nil:
			slog.Info("project catalog unavailable", "err", err)
		case c.Revision > base.Revision:
			slog.Info("using newer project catalog", "revision", c.Revision, "embedded", base.Revision)
			base = c
			if err := jsonfile.Write(s.projectCacheFile(), c); err != nil {
				slog.Warn("caching project catalog failed", "err", err)
			}
		}
	}
	parts := []plugin.Catalog{base}
	var errs []error
	for i, url := range extra {
		c, err := plugin.Fetch(ctx, &http.Client{Timeout: 20 * time.Second}, url, s.UserAgent, s.catalogCacheFile(i))
		if err != nil {
			slog.Warn("catalog source unavailable", "url", url, "err", err)
			errs = append(errs, err)
		}
		if len(c.Plugins) > 0 {
			parts = append(parts, c)
		}
	}
	merged := plugin.Merge(parts...)
	s.mu.Lock()
	s.catalog = merged
	s.mu.Unlock()
	return errors.Join(errs...)
}

// CleanupStale removes leftovers of sessions that ended abnormally: the
// per-launch run directories and config links inside OBS installations.
func (s *Service) CleanupStale() {
	entries, _ := os.ReadDir(s.Layout.Run())
	for _, e := range entries {
		_ = fsutil.RemoveTree(filepath.Join(s.Layout.Run(), e.Name()))
	}
	// Plugin folders placed into the OBS configuration for a Flatpak
	// session (see plugin.AssembleUserDir).
	spaces := []space.Space{}
	if sp, err := s.Spaces.Default(); err == nil {
		spaces = append(spaces, sp)
	}
	if gs, err := s.Spaces.Guests(); err == nil {
		spaces = append(spaces, gs...)
	}
	for _, sp := range spaces {
		if err := plugin.RemoveUserDir(filepath.Join(string(sp.OBS()), "plugins")); err != nil {
			slog.Warn("could not remove stale plugin folders", "space", sp.ID, "err", err)
		}
	}
	if s.Runtimes == nil {
		return
	}
	list, _ := s.Runtimes.List()
	for _, inst := range list {
		link := filepath.Join(inst.Path, "config")
		// A configuration moved into the installation on a drive without
		// links (see obsruntime) goes back to its space first.
		if err := obsruntime.RecoverConfig(link); err != nil {
			slog.Warn("could not move OBS configuration back", "path", link, "err", err)
		}
		if fi, err := os.Lstat(link); err == nil && fsutil.IsLink(fi) {
			if err := fsutil.UnlinkDir(link); err != nil {
				slog.Warn("could not remove stale config link", "path", link, "err", err)
			}
		}
	}
}

// SyncAssetsRoot rewrites media paths in all scene collections of sp when
// the assets directory moved since the last launch (renamed user, portable
// launcher on another drive letter).
func (s *Service) SyncAssetsRoot(sp *space.Space) error {
	cur := sp.AssetsDir()
	if sp.Meta.AssetsRoot != "" && sp.Meta.AssetsRoot != cur {
		n, err := assets.RebaseDir(sp.OBS().ScenesDir(), sp.Meta.AssetsRoot, cur)
		if err != nil {
			return err
		}
		slog.Info("rebased media paths", "from", sp.Meta.AssetsRoot, "to", cur, "values", n)
	}
	if sp.Meta.AssetsRoot != cur {
		sp.Meta.AssetsRoot = cur
		return sp.SaveMeta()
	}
	return nil
}

// UpdateAvailable returns the newest installable version if it is newer
// than every installed version. ok is false when OBS is up to date, when
// nothing is installed yet, or when the list could not be loaded.
func (s *Service) UpdateAvailable(ctx context.Context, includePrerelease bool) (obsruntime.Available, bool, error) {
	if s.Runtimes == nil {
		return obsruntime.Available{}, false, obsruntime.ErrUnsupported
	}
	newest, ok := s.Runtimes.Latest(includePrerelease)
	if !ok {
		return obsruntime.Available{}, false, nil
	}
	// Updates are offered for the official builds only; custom builds
	// are chosen deliberately in the version list.
	av, err := s.Runtimes.Backend.Available(ctx, includePrerelease)
	if len(av) == 0 {
		return obsruntime.Available{}, false, err
	}
	if newest.Version.Less(av[0].Version) {
		return av[0], true, err
	}
	return obsruntime.Available{}, false, err
}

// CollectMedia copies media that the scene collection references outside
// the assets directory into "<assets>/collected/<hash>/<name>" and points the
// collection to the copies. Afterwards the collection is fully portable.
// Missing files are left untouched. It returns the number of copied items.
func (s *Service) CollectMedia(sp space.Space, collection string) (int, error) {
	col, ok := sp.OBS().FindSceneCollection(collection)
	if !ok {
		return 0, fmt.Errorf("scene collection %q not found", collection)
	}
	return collectMediaFile(sp, col.File)
}

func collectMediaFile(sp space.Space, file string) (int, error) {
	doc, err := assets.Load(file)
	if err != nil {
		return 0, err
	}
	copied := map[string]string{}
	var copyErr error
	n := assets.Transform(doc, func(ref string) (string, bool) {
		if copyErr != nil || !assets.LooksLikePath(ref) || assets.Within(ref, sp.AssetsDir()) {
			return ref, false
		}
		src := filepath.FromSlash(ref)
		fi, err := os.Stat(src)
		if err != nil {
			return ref, false
		}
		if dst, ok := copied[src]; ok {
			return filepath.ToSlash(dst), true
		}
		sum := sha256.Sum256([]byte(ref))
		dst := filepath.Join(sp.AssetsDir(), "collected", hex.EncodeToString(sum[:4]), filepath.Base(src))
		if fi.IsDir() {
			copyErr = fsutil.CopyDir(src, dst)
		} else {
			copyErr = fsutil.CopyFile(src, dst)
		}
		if copyErr != nil {
			return ref, false
		}
		copied[src] = dst
		return filepath.ToSlash(dst), true
	})
	if copyErr != nil {
		return 0, copyErr
	}
	if n == 0 {
		return 0, nil
	}
	return len(copied), assets.Save(file, doc)
}
