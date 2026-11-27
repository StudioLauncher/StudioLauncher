package launch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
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
func (s *Service) resolvePlugins(ctx context.Context, prof space.Profile, inst obsruntime.Installed, p PluginProgress) (req obsruntime.LaunchRequest, warnings []string, err error) {
	platform := s.Runtimes.Backend.PluginPlatform()
	cat := s.Catalog()
	selected := map[string]bool{}
	for _, id := range prof.Plugins {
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

		if have, ok := s.Plugins.Resolve(id, platform, inst.Version); ok {
			// Prefer a newer compatible release from the catalog if one
			// exists; otherwise use what is installed.
			if inCatalog {
				if c, ok := entry.Best(platform, inst.Version); ok && c.Release.Version != have.Version {
					if got, err := s.Plugins.Install(ctx, c, progressFor(p, entry.Name)); err == nil {
						have = got
					} else {
						slog.Warn("plugin update failed, using installed version", "plugin", id, "err", err)
					}
				}
			}
			req.Plugins = append(req.Plugins, have)
			continue
		}
		if !inCatalog {
			warnings = append(warnings, fmt.Sprintf("plugin %s is not installed and not listed in the catalog", id))
			continue
		}
		c, ok := entry.Best(platform, inst.Version)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s has no release for OBS %s on this platform", entry.Name, inst.Version))
			continue
		}
		got, err := s.Plugins.Install(ctx, c, progressFor(p, entry.Name))
		if err != nil {
			return req, warnings, fmt.Errorf("install %s: %w", entry.Name, err)
		}
		req.Plugins = append(req.Plugins, got)
	}

	if platform == plugin.PlatformFlatpak {
		for _, e := range cat.Plugins {
			if !selected[e.ID] && e.Supports(platform) {
				req.FlatpakDisabled = append(req.FlatpakDisabled, e.Module)
			}
		}
	}
	return req, warnings, nil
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
