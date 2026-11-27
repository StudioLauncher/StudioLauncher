// Package fsutil contains file system helpers shared by several packages.
//
// The most important function is RemoveTree. OBS installations managed by
// the launcher temporarily contain a directory link ("config") that points
// into the user's data. A naive recursive delete that follows such a link
// would destroy profiles and scene collections. RemoveTree never descends
// into symbolic links or Windows junctions; it removes the link itself.
package fsutil

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// IsLink reports whether fi describes a symbolic link or another reparse
// point (Windows junctions are reported as os.ModeIrregular since Go 1.23).
func IsLink(fi fs.FileInfo) bool {
	return fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0
}

// RemoveTree deletes path recursively without following links. A missing
// path is not an error.
func RemoveTree(path string) error {
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if IsLink(fi) || !fi.IsDir() {
		return removeFile(path)
	}
	// Directories inside OSTree deployments (Flatpak) can be read-only;
	// entries can only be removed from a writable directory.
	if fi.Mode().Perm()&0o700 != 0o700 {
		_ = os.Chmod(path, fi.Mode().Perm()|0o700)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := RemoveTree(filepath.Join(path, e.Name())); err != nil {
			return err
		}
	}
	return os.Remove(path)
}

func removeFile(path string) error {
	err := os.Remove(path)
	if err != nil && errors.Is(err, fs.ErrPermission) {
		// Read-only files (common in extracted archives on Windows) must be
		// made writable before they can be deleted.
		if chmodErr := os.Chmod(path, 0o644); chmodErr == nil {
			err = os.Remove(path)
		}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// CopyFile copies a regular file, creating parent directories as needed.
func CopyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fi.Mode().Perm()|0o200)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// CopyDir copies the directory tree src to dst. Links are skipped.
func CopyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case IsLink(info):
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		default:
			return CopyFile(p, target)
		}
	})
}

// LinkOrCopy creates a hard link from src to dst and falls back to copying
// when linking is not possible (different volume, FAT file system).
func LinkOrCopy(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Link(src, dst); err == nil {
		return nil
	}
	return CopyFile(src, dst)
}

// LinkOrCopyTree mirrors the regular files of src into dst using LinkOrCopy.
func LinkOrCopyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return LinkOrCopy(p, target)
	})
}

// DirSize returns the total size of all regular files below path without
// following links.
func DirSize(path string) (int64, error) {
	var total int64
	err := filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total, err
}

// FileSHA256 returns the hex encoded SHA-256 digest of a file.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// FindFile searches root (breadth first, up to maxDepth levels) for a file
// with the given base name, compared case-insensitively. It returns the
// first match.
func FindFile(root, name string, maxDepth int) (string, error) {
	type item struct {
		dir   string
		depth int
	}
	queue := []item{{root, 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		entries, err := os.ReadDir(cur.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			p := filepath.Join(cur.dir, e.Name())
			if e.IsDir() {
				if cur.depth < maxDepth {
					queue = append(queue, item{p, cur.depth + 1})
				}
				continue
			}
			if strings.EqualFold(e.Name(), name) {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("%s not found below %s", name, root)
}

// HumanSize formats a byte count with binary units.
func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
