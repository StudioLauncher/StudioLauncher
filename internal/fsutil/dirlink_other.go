//go:build !windows

package fsutil

import (
	"fmt"
	"os"
)

// LinkDir creates a symbolic link at link that points to target.
func LinkDir(target, link string) error {
	return os.Symlink(target, link)
}

// UnlinkDir removes a symbolic link without touching its target. It refuses
// to delete real directories.
func UnlinkDir(link string) error {
	fi, err := os.Lstat(link)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !IsLink(fi) {
		return fmt.Errorf("%s is not a link; refusing to remove", link)
	}
	return os.Remove(link)
}
