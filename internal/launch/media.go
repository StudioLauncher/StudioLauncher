package launch

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// Media used in scene collections can lie in three places:
//
//   - the assets folder of the space, which moves with the space and is
//     part of every export and backup,
//   - media folders registered by the user (space.Meta.MediaFolders):
//     large collections that stay where they are. They are neither copied
//     into the assets folder nor packed into exports and backups; when
//     they are found elsewhere on another computer, RelocateMediaFolder
//     points all paths to the new place,
//   - anywhere else ("external" media): collected into the assets folder
//     on request and packed into exports and backups unless the user
//     leaves them out.

// MediaStats counts copied media.
type MediaStats struct {
	// Items are the referenced files and folders that were copied, Files
	// the files they contain and Bytes their size.
	Items int
	Files int
	Bytes int64
}

func (m *MediaStats) add(o MediaStats) {
	m.Items += o.Items
	m.Files += o.Files
	m.Bytes += o.Bytes
}

// CollectMedia copies media that the scene collection references outside
// the assets folder and the registered media folders into
// "<assets>/collected/<hash>/<name>" and points the collection to the
// copies. Afterwards the collection is portable. Missing files are left
// untouched.
func (s *Service) CollectMedia(sp space.Space, collection string) (MediaStats, error) {
	col, ok := sp.OBS().FindSceneCollection(collection)
	if !ok {
		return MediaStats{}, fmt.Errorf("scene collection %q not found", collection)
	}
	return collectMediaFile(sp, col.File)
}

func collectMediaFile(sp space.Space, file string) (MediaStats, error) {
	var st MediaStats
	doc, err := assets.Load(file)
	if err != nil {
		return st, err
	}
	copied := map[string]string{}
	var copyErr error
	n := assets.Transform(doc, func(ref string) (string, bool) {
		if copyErr != nil || !assets.LooksLikePath(ref) || assets.Within(ref, sp.AssetsDir()) || InMediaFolder(sp, ref) {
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
		st.add(sizeOf(dst))
		return filepath.ToSlash(dst), true
	})
	if copyErr != nil {
		return st, copyErr
	}
	st.Items = len(copied)
	if n == 0 {
		return st, nil
	}
	return st, assets.Save(file, doc)
}

// sizeOf counts the files below p (or p itself) and their size.
func sizeOf(p string) MediaStats {
	var st MediaStats
	_ = filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			st.Files++
			st.Bytes += fi.Size()
		}
		return nil
	})
	return st
}

// InMediaFolder reports whether the path ref lies in one of the media
// folders registered for sp.
func InMediaFolder(sp space.Space, ref string) bool {
	for _, d := range sp.Meta.MediaFolders {
		if assets.Within(ref, d) {
			return true
		}
	}
	return false
}

// Errors of AddMediaFolder.
var (
	ErrMediaFolderInvalid = errors.New("the folder does not exist")
	ErrMediaFolderAssets  = errors.New("the folder contains the assets folder or lies inside it")
	ErrMediaFolderNested  = errors.New("the folder is a media folder already or lies inside one")
)

// AddMediaFolder registers dir as media folder of sp. A folder that
// contains registered folders replaces them.
func (s *Service) AddMediaFolder(sp *space.Space, dir string) error {
	dir = filepath.Clean(dir)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() || !filepath.IsAbs(dir) {
		return ErrMediaFolderInvalid
	}
	if assets.Within(dir, sp.AssetsDir()) || assets.Within(sp.AssetsDir(), dir) {
		return ErrMediaFolderAssets
	}
	if InMediaFolder(*sp, dir) {
		return ErrMediaFolderNested
	}
	folders := []string{dir}
	for _, d := range sp.Meta.MediaFolders {
		if !assets.Within(d, dir) {
			folders = append(folders, d)
		}
	}
	sp.Meta.MediaFolders = sortedFolders(folders)
	return sp.SaveMeta()
}

// RemoveMediaFolder unregisters dir. Paths in the scene collections stay as
// they are.
func (s *Service) RemoveMediaFolder(sp *space.Space, dir string) error {
	var folders []string
	for _, d := range sp.Meta.MediaFolders {
		if d != dir {
			folders = append(folders, d)
		}
	}
	sp.Meta.MediaFolders = folders
	return sp.SaveMeta()
}

// RelocateMediaFolder registers newDir instead of oldDir and points every
// path below oldDir in the scene collections of sp to newDir, for example
// after a move to another computer or another drive letter. It returns the
// number of changed paths. OBS must not run.
func (s *Service) RelocateMediaFolder(sp *space.Space, oldDir, newDir string) (int, error) {
	newDir = filepath.Clean(newDir)
	if fi, err := os.Stat(newDir); err != nil || !fi.IsDir() || !filepath.IsAbs(newDir) {
		return 0, ErrMediaFolderInvalid
	}
	if assets.Within(newDir, sp.AssetsDir()) || assets.Within(sp.AssetsDir(), newDir) {
		return 0, ErrMediaFolderAssets
	}
	n, err := assets.RebaseDir(sp.OBS().ScenesDir(), oldDir, newDir)
	if err != nil {
		return n, err
	}
	var folders []string
	for _, d := range sp.Meta.MediaFolders {
		if d != oldDir && d != newDir {
			folders = append(folders, d)
		}
	}
	sp.Meta.MediaFolders = sortedFolders(append(folders, newDir))
	slog.Info("relocated media folder", "from", oldDir, "to", newDir, "values", n)
	return n, sp.SaveMeta()
}

// MissingMediaFolders returns the registered folders of sp that do not
// exist on this computer.
func MissingMediaFolders(sp space.Space) []string {
	var out []string
	for _, d := range sp.Meta.MediaFolders {
		if fi, err := os.Stat(filepath.FromSlash(d)); err != nil || !fi.IsDir() {
			out = append(out, d)
		}
	}
	return out
}

func sortedFolders(in []string) []string {
	out := append([]string(nil), in...)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}
