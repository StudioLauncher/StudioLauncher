package obsconfig

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// copyTree copies regular files from src to dst. Unlike fsutil.CopyDir it
// skips the backup files (*.bak) OBS writes next to scene collections, which
// would otherwise show up as duplicates after an import.
//
// The source is read through an os.Root, so all reads are confined to src
// even if a directory inside it is replaced by a link while copying.
func copyTree(src, dst string) error {
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	return fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() || strings.HasSuffix(strings.ToLower(d.Name()), ".bak") {
			return nil
		}
		return copyFromRoot(root, rel, target)
	})
}

// copyTreeKeep is copyTree without replacing files that exist in dst.
func copyTreeKeep(src, dst string) error {
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	return fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() || strings.HasSuffix(strings.ToLower(d.Name()), ".bak") {
			return nil
		}
		if _, err := os.Stat(target); err == nil {
			return nil
		}
		return copyFromRoot(root, rel, target)
	})
}

func copyFromRoot(root *os.Root, rel, target string) error {
	in, err := root.Open(filepath.FromSlash(rel))
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
