package launch

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/StudioLauncher/StudioLauncher/internal/backup"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// BackupRequest describes a full backup.
type BackupRequest struct {
	// Destination is the file to write.
	Destination string
	// Password protects the backup; empty writes it unencrypted.
	Password string
	// Launcher is the executable placed in front of the backup to make it
	// self-extracting; empty writes a plain .slbackup file.
	Launcher string
	// IncludeOBS adds the downloaded OBS versions and plugins.
	IncludeOBS bool
	// SkipExternal leaves media outside the assets folder out of the
	// backup. Media in registered media folders are never included.
	SkipExternal bool
	Progress     func(done, total int64)
	Context      context.Context
}

// BackupCanIncludeOBS reports whether OBS versions can be part of a backup.
// That is the case for the portable ZIP installations on Windows. Flatpak
// installations consist of OSTree repositories with links and are
// downloaded again instead.
func (s *Service) BackupCanIncludeOBS() bool {
	if s.Runtimes == nil {
		return false
	}
	_, ok := s.Runtimes.Backend.(*obsruntime.ZipBackend)
	return ok
}

// CreateBackup writes a full backup of the regular user's space, the
// launcher settings and optionally the OBS versions and plugins.
func (s *Service) CreateBackup(r BackupRequest) (backup.Summary, error) {
	sp, err := s.Spaces.Default()
	if err != nil {
		return backup.Summary{}, err
	}
	profiles, _ := sp.LoadProfiles()
	o := backup.Options{
		Root: s.Layout.Root, SpaceDir: sp.Root, StateFile: s.Layout.StateFile(),
		CustomPluginsDir: s.Layout.CustomPlugins(),
		AppVersion:       buildinfo.Version, Profiles: len(profiles),
		Password: r.Password, Launcher: r.Launcher, Progress: r.Progress, Context: r.Context,
		MediaFolders: sp.Meta.MediaFolders, SkipExternal: r.SkipExternal,
	}
	if s.Runtimes != nil {
		list, _ := s.Runtimes.List()
		for _, inst := range list {
			o.OBSVersions = append(o.OBSVersions, inst.Version.String())
		}
	}
	// The settings are read from disk; the user interface saves them
	// before a backup.
	if st, err := state.Load(s.Layout.StateFile()); err == nil {
		o.SelectedVersion = st.SelectedVersion
	}
	if r.IncludeOBS {
		zb, ok := s.Runtimes.Backend.(*obsruntime.ZipBackend)
		if !ok {
			return backup.Summary{}, errors.New("OBS versions cannot be included on this platform")
		}
		rel, err := filepath.Rel(s.Layout.Root, zb.Dir)
		if err != nil || !filepath.IsLocal(rel) {
			return backup.Summary{}, errors.New("the OBS folder is outside the data folder")
		}
		o.Runtimes = true
		o.RuntimeDirs = []string{rel}
		o.VersionsFile = s.Layout.VersionsFile()
		o.PluginsDir = s.Layout.Plugins()
	}
	return backup.Create(r.Destination, o)
}

// RestoreBackup restores an opened backup into the data folder. includeOBS
// restores contained OBS versions and plugins when they fit this platform.
// The caller must make sure that no OBS session is running and restart the
// launcher afterwards, because the regular user's space is replaced.
func (s *Service) RestoreBackup(a *backup.Archive, includeOBS bool, progress func(done, total int64)) (backup.Result, error) {
	return a.Restore(backup.RestoreOptions{
		Root: s.Layout.Root, SpaceDir: filepath.Join(s.Layout.Spaces(), space.DefaultID), StateFile: s.Layout.StateFile(),
		CustomPluginsDir: s.Layout.CustomPlugins(),
		Runtimes:         includeOBS, VersionsFile: s.Layout.VersionsFile(), PluginsDir: s.Layout.Plugins(),
		Progress: progress,
	})
}
