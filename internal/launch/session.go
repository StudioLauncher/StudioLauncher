package launch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

func obsRoot(p string) obsconfig.Root { return obsconfig.Root(p) }

// Session is a running OBS process started from a launch profile.
type Session struct {
	// Warnings lists non-fatal problems, e.g. plugins that are not
	// available for the selected OBS version and were skipped.
	Warnings []string

	done   chan struct{}
	err    error
	runDir string
}

// Wait blocks until OBS has exited and the session has been cleaned up.
func (s *Session) Wait() error {
	<-s.done
	return s.err
}

// Done returns a channel that is closed when the session has ended.
func (s *Session) Done() <-chan struct{} { return s.done }

// PluginProgress reports plugin downloads before a launch.
type PluginProgress func(pluginName string, done, total int64)

// resolvePlugins makes sure every plugin of the profile is available for
// inst and returns what the backend needs.
//
// For plugins from the store the release is chosen as follows: a release
// pinned in the profile is used even if the catalog does not list it as
// compatible (the user chose it deliberately; a warning is returned).
// Otherwise the newest compatible release from the catalog is installed,
// falling back to an already installed compatible release when the
// download fails. Plugins installed system wide by other software are added
// unless the profile disables them.
func (s *Service) resolvePlugins(ctx context.Context, prof space.Profile, inst obsruntime.Installed, p PluginProgress) (req obsruntime.LaunchRequest, warnings []string, err error) {
	platform := s.Runtimes.Backend.PluginPlatform()
	cat := s.Catalog()
	selected := map[string]bool{}
	for _, id := range prof.Plugins {
		if strings.HasPrefix(id, plugin.LocalIDPrefix) {
			continue
		}
		selected[id] = true
		entry, inCatalog := cat.Find(id)

		if platform == plugin.PlatformFlatpak {
			if !inCatalog {
				warnings = append(warnings, fmt.Sprintf("plugin %s is no longer listed in the catalog and was skipped", id))
				continue
			}
			c, ok := entry.Best(platform, inst.Version)
			if !ok {
				warnings = append(warnings, fmt.Sprintf("%s is not available as Flatpak extension for OBS %s", entry.Name, inst.Version))
				continue
			}
			req.FlatpakPlugins = append(req.FlatpakPlugins, obsruntime.FlatpakPlugin{Module: entry.Module, Ref: c.Artifact.FlatpakRef})
			continue
		}

		got, warn, err := s.resolveStorePlugin(ctx, id, entry, inCatalog, prof.PluginVersions[id], platform, inst, p)
		warnings = append(warnings, warn...)
		if err != nil {
			return req, warnings, err
		}
		if got != nil {
			req.Plugins = append(req.Plugins, *got)
		}
	}

	if platform != plugin.PlatformFlatpak {
		modules := map[string]bool{}
		for _, pl := range req.Plugins {
			modules[pl.Module] = true
		}
		for _, lp := range s.LocalPlugins() {
			if !prof.LocalEnabled(lp.ID) {
				continue
			}
			if modules[lp.Module] {
				warnings = append(warnings, fmt.Sprintf("%s is installed on this computer and selected from the catalog; the catalog version is used", lp.Name))
				continue
			}
			modules[lp.Module] = true
			req.Plugins = append(req.Plugins, lp)
		}
	}

	if platform == plugin.PlatformFlatpak {
		for _, e := range cat.Plugins {
			if !selected[e.ID] && e.Module != "" && e.Supports(platform) {
				req.FlatpakDisabled = append(req.FlatpakDisabled, e.Module)
			}
		}
	}
	return req, warnings, nil
}

// resolveStorePlugin returns the store plugin to load for one plugin id of
// a profile, or nil when it has to be skipped.
func (s *Service) resolveStorePlugin(ctx context.Context, id string, entry plugin.Entry, inCatalog bool, pinned, platform string, inst obsruntime.Installed, p PluginProgress) (*plugin.Installed, []string, error) {
	var warnings []string
	name := id
	if inCatalog {
		name = entry.Name
	}
	obs := inst.Version

	if pinned != "" {
		if inCatalog {
			if c, ok := entry.Select(platform, obs, pinned); ok && c.Release.Version == pinned {
				if !c.Compatible {
					warnings = append(warnings, fmt.Sprintf("%s %s is not listed as compatible with OBS %s; it is loaded because it was chosen in the profile", name, pinned, obs))
				}
				got, err := s.Plugins.Install(ctx, c.Candidate, progressFor(p, name))
				if err == nil {
					return &got, warnings, nil
				}
				slog.Warn("installing pinned plugin version failed", "plugin", id, "version", pinned, "err", err)
			}
		}
		if have, ok := s.Plugins.ResolveVersion(id, platform, pinned, obs); ok {
			if !have.Compatible(obs) {
				warnings = append(warnings, fmt.Sprintf("%s %s is not listed as compatible with OBS %s; it is loaded because it was chosen in the profile", name, pinned, obs))
			}
			return &have, warnings, nil
		}
		warnings = append(warnings, fmt.Sprintf("%s %s chosen in the profile is not available; the automatic choice is used", name, pinned))
	}

	if inCatalog {
		if c, ok := entry.Best(platform, obs); ok {
			got, err := s.Plugins.Install(ctx, c, progressFor(p, name))
			if err == nil {
				return &got, warnings, nil
			}
			if have, ok := s.Plugins.Resolve(id, platform, obs); ok {
				slog.Warn("plugin download failed, using installed version", "plugin", id, "err", err)
				return &have, warnings, nil
			}
			return nil, warnings, fmt.Errorf("install %s: %w", name, err)
		}
	}
	if have, ok := s.Plugins.Resolve(id, platform, obs); ok {
		return &have, warnings, nil
	}
	if !inCatalog {
		return nil, append(warnings, fmt.Sprintf("plugin %s is not installed and not listed in the catalog", id)), nil
	}
	return nil, append(warnings, fmt.Sprintf("%s has no release for OBS %s on this platform; choose a version in the profile to load it anyway", name, obs)), nil
}

func progressFor(p PluginProgress, name string) download.Progress {
	if p == nil {
		return nil
	}
	return func(done, total int64) { p(name, done, total) }
}

// Start prepares and starts OBS for prof in sp using inst. The returned
// session ends when OBS exits; temporary files and links are removed
// automatically at that point.
func (s *Service) Start(ctx context.Context, sp *space.Space, prof space.Profile, inst obsruntime.Installed, p PluginProgress) (*Session, error) {
	if s.Runtimes == nil {
		return nil, obsruntime.ErrUnsupported
	}
	root := sp.OBS()
	if _, err := root.EnsureProfile(prof.OBSProfile); err != nil {
		return nil, err
	}
	if _, err := root.EnsureSceneCollection(prof.SceneCollection); err != nil {
		return nil, err
	}
	if err := s.SyncAssetsRoot(sp); err != nil {
		return nil, fmt.Errorf("update media paths: %w", err)
	}
	if err := backupBeforeUpgrade(sp, inst.Version); err != nil {
		return nil, fmt.Errorf("back up OBS configuration: %w", err)
	}

	req, warnings, err := s.resolvePlugins(ctx, prof, inst, p)
	if err != nil {
		return nil, err
	}

	runDir := filepath.Join(s.Layout.Run(), time.Now().Format("20060102-150405")+"-"+space.NewID()[:6])
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return nil, err
	}
	req.ConfigDir = sp.ConfigDir()
	req.OBSConfig = root
	req.SpaceRoot = sp.Root
	req.XDGDir = sp.XDGDir()
	req.Profile = prof.OBSProfile
	req.Collection = prof.SceneCollection
	req.RunDir = runDir

	prep, err := s.Runtimes.Backend.Prepare(ctx, inst, req)
	if err != nil {
		_ = fsutil.RemoveTree(runDir)
		return nil, err
	}
	slog.Info("starting OBS", "version", inst.Version.String(), "space", sp.ID, "profile", prof.Name, "plugins", len(req.Plugins)+len(req.FlatpakPlugins))
	if err := prep.Cmd.Start(); err != nil {
		_ = prep.Cleanup()
		_ = fsutil.RemoveTree(runDir)
		return nil, fmt.Errorf("start OBS: %w", err)
	}

	if err := s.Runtimes.Touch(inst.Version.String()); err != nil {
		slog.Warn("could not record version usage", "err", err)
	}
	s.touchProfile(sp, prof.ID)

	sess := &Session{Warnings: warnings, done: make(chan struct{}), runDir: runDir}
	go func() {
		defer close(sess.done)
		waitErr := prep.Cmd.Wait()
		cleanErr := prep.Cleanup()
		rmErr := fsutil.RemoveTree(runDir)
		var exitErr interface{ ExitCode() int }
		if errors.As(waitErr, &exitErr) {
			slog.Info("OBS exited", "code", exitErr.ExitCode())
			waitErr = nil // OBS reports crashes itself; a non-zero code is not a launcher error
		}
		sess.err = errors.Join(waitErr, cleanErr, rmErr)
		if sess.err != nil {
			slog.Warn("session ended with errors", "err", sess.err)
		}
	}()
	return sess, nil
}

func (s *Service) touchProfile(sp *space.Space, id string) {
	ps, err := sp.LoadProfiles()
	if err != nil {
		return
	}
	for i := range ps {
		if ps[i].ID == id {
			ps[i].LastUsed = time.Now()
		}
	}
	_ = sp.SaveProfiles(ps)
}

// keepBackups is the number of configuration snapshots kept per space.
const keepBackups = 5

// backupBeforeUpgrade copies the OBS profiles and scene collections of sp
// before a newer OBS version than the last one used starts for the first
// time. Newer OBS versions may migrate files to formats that older versions
// do not read; the snapshot makes switching back safe.
func backupBeforeUpgrade(sp *space.Space, v obsver.Version) error {
	last, err := obsver.Parse(sp.Meta.LastOBSVersion)
	if err == nil && last.Less(v) {
		src := filepath.Join(string(sp.OBS()), "basic")
		if _, statErr := os.Stat(src); statErr == nil {
			name := time.Now().Format("20060102-150405") + "-obs-" + last.String()
			dst := filepath.Join(sp.BackupsDir(), name, "basic")
			if err := fsutil.CopyDir(src, dst); err != nil {
				return err
			}
			slog.Info("configuration backed up before upgrade", "from", last.String(), "to", v.String(), "path", dst)
			pruneBackups(sp.BackupsDir(), keepBackups)
		}
	}
	if sp.Meta.LastOBSVersion != v.String() {
		sp.Meta.LastOBSVersion = v.String()
		return sp.SaveMeta()
	}
	return nil
}

// pruneBackups removes the oldest snapshots so that at most keep remain.
// Snapshot names start with a timestamp, so lexical order is age order.
func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		_ = fsutil.RemoveTree(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}
