package plugin

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

// userDirMarker marks module folders that StudioLauncher placed into an
// OBS user plugin folder, so that only those are removed again.
const userDirMarker = ".studiolauncher"

// AssembleUserDir links plugins into the user plugin folder of an OBS
// configuration, "<config>/obs-studio/plugins", in the layout
//
//	<dir>/<module>/bin/64bit/<module>.so
//	<dir>/<module>/data/
//
// OBS from Flathub ignores OBS_PLUGINS_PATH; it loads plugins from its
// extensions and from this folder below XDG_CONFIG_HOME, in every version
// since 28 (newer versions call it the legacy user path). The launcher
// points XDG_CONFIG_HOME to the space, so the folder belongs to the
// launch. Module folders that exist without marker were put there by the
// user and are left alone. The returned folders are removed with
// RemoveUserDir after the session.
func AssembleUserDir(dir string, plugins []Installed) ([]string, error) {
	var created []string
	for _, p := range plugins {
		target := filepath.Join(dir, p.Module)
		if _, err := os.Stat(target); err == nil {
			if _, err := os.Stat(filepath.Join(target, userDirMarker)); err != nil {
				continue // the user's own plugin folder
			}
			if err := fsutil.RemoveTree(target); err != nil {
				return created, err
			}
		}
		if err := fsutil.LinkOrCopyTree(p.BinDir(), filepath.Join(target, "bin", "64bit")); err != nil {
			return created, err
		}
		created = append(created, target)
		if err := mirrorOptional(p.DataDir(), filepath.Join(target, "data")); err != nil {
			return created, err
		}
		if err := os.WriteFile(filepath.Join(target, userDirMarker), nil, 0o644); err != nil {
			return created, err
		}
	}
	return created, nil
}

// RemoveUserDir removes the module folders that AssembleUserDir created
// below dir, also those left behind by a session that ended abnormally.
func RemoveUserDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		if _, err := os.Stat(filepath.Join(p, userDirMarker)); err == nil {
			errs = append(errs, fsutil.RemoveTree(p))
		}
	}
	return errors.Join(errs...)
}
