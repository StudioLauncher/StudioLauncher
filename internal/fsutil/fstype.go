package fsutil

import "strings"

// File system names returned by FileSystem.
const (
	FSFAT   = "fat"
	FSExFAT = "exfat"
	FSNTFS  = "ntfs"
)

// NoLinks reports whether the file system named fs offers neither symbolic
// links nor junctions. Removable drives are usually formatted this way.
func NoLinks(fs string) bool {
	switch strings.ToLower(fs) {
	case FSFAT, FSExFAT:
		return true
	}
	return false
}
