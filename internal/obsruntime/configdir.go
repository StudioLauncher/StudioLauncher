package obsruntime

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

// movedMarker is written into a configuration directory that was moved
// into an OBS installation for one session. It holds the path of the
// directory's home, relative to the OBS installation's "config" entry, so
// that it stays valid when a removable drive gets another drive letter.
const movedMarker = ".studiolauncher-moved"

// attachConfig makes the configuration directory target appear at link,
// where OBS in portable mode expects it. A directory junction is used where
// the file system supports it. FAT and exFAT drives, which USB sticks are
// usually formatted with, have no links; there the directory itself is
// moved to link for the session and moved back by the returned function.
// Both locations are on the same drive, so moving is a rename.
func attachConfig(link, target string) (detach func() error, err error) {
	if err := RecoverConfig(link); err != nil {
		return nil, err
	}
	linkErr := replaceWithLink(link, target)
	if linkErr == nil {
		return func() error { return fsutil.UnlinkDir(link) }, nil
	}
	name, fsErr := fsutil.FileSystem(filepath.Dir(link))
	if fsErr != nil || !fsutil.NoLinks(name) {
		return nil, linkErr
	}
	if err := moveConfig(link, target); err != nil {
		return nil, err
	}
	slog.Info("file system without links, configuration moved for the session", "fs", name, "path", link)
	return func() error { return RecoverConfig(link) }, nil
}

// moveConfig moves target to link and records where it came from.
func moveConfig(link, target string) error {
	rel, err := filepath.Rel(filepath.Dir(link), target)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(target, movedMarker), []byte(filepath.ToSlash(rel)), 0o644); err != nil {
		return err
	}
	if err := os.Rename(target, link); err != nil {
		_ = os.Remove(filepath.Join(target, movedMarker))
		return fmt.Errorf("move OBS configuration into %s: %w", link, err)
	}
	return nil
}

// RecoverConfig moves a configuration directory that was moved to link for
// a session (see attachConfig) back to its home. Nothing happens when link
// is not such a directory. If the home was created again in the meantime,
// the moved directory is kept next to it with a timestamp, because it holds
// the newer settings.
func RecoverConfig(link string) error {
	fi, err := os.Lstat(link)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && (!fi.IsDir() || fsutil.IsLink(fi))) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(link, movedMarker))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	rel := filepath.FromSlash(strings.TrimSpace(string(data)))
	if !validHome(rel) {
		return fmt.Errorf("invalid marker in %s: %q", link, rel)
	}
	// home is checked by validHome: it lies a few levels above the OBS
	// installation, inside the same data folder.
	home := filepath.Join(filepath.Dir(link), rel)
	if _, err := os.Lstat(home); err == nil { //nolint:gosec // see validHome
		aside := home + ".moved-" + timestamp()
		slog.Warn("configuration home exists, keeping the moved configuration next to it", "home", home, "aside", aside)
		home = aside
	}
	if err := os.MkdirAll(filepath.Dir(home), 0o755); err != nil { //nolint:gosec // see validHome
		return err
	}
	if err := os.Rename(link, home); err != nil { //nolint:gosec // see validHome
		return fmt.Errorf("move OBS configuration back to %s: %w", home, err)
	}
	return os.Remove(filepath.Join(home, movedMarker)) //nolint:gosec // see validHome
}

// maxUp limits how far above the OBS installation the home of a moved
// configuration may lie. An installation is <root>/obs/<platform>/<version>,
// possibly with one more folder from the archive, so at most four levels
// lead to the data folder.
const maxUp = 4

// validHome checks the relative path recorded in a marker: some ".." to
// reach the data folder, then a path that only goes down again.
func validHome(rel string) bool {
	if rel == "" || filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" {
		return false
	}
	parts := strings.Split(filepath.Clean(rel), string(filepath.Separator))
	up := 0
	for up < len(parts) && parts[up] == ".." {
		up++
	}
	rest := filepath.Join(parts[up:]...)
	return up >= 1 && up <= maxUp && rest != "" && filepath.IsLocal(rest)
}
