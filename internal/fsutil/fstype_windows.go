package fsutil

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// FileSystem returns a lower-case name of the file system that holds path,
// such as "ntfs", "fat" or "exfat". path must exist.
func FileSystem(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	// The volume root needs a trailing backslash, for drive letters
	// (E:\) as well as for shares (\\server\share\).
	root := filepath.VolumeName(abs) + `\`
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return "", err
	}
	var name [windows.MAX_PATH + 1]uint16
	if err := windows.GetVolumeInformation(rootPtr, nil, 0, nil, nil, nil, &name[0], uint32(len(name))); err != nil {
		return "", err
	}
	fs := strings.ToLower(windows.UTF16ToString(name[:]))
	if fs == "fat32" || fs == "fat16" || fs == "fat12" {
		fs = FSFAT
	}
	return fs, nil
}
