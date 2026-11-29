package fsutil

import "golang.org/x/sys/unix"

// Magic numbers of statfs(2) for the file systems that matter here.
const (
	msdosMagic  = 0x4d44
	exfatMagic  = 0x2011bab0
	ntfsMagic   = 0x5346544e
	ntfs3Magic  = 0x7366746e
	fuseblkType = 0x65735546
)

// FileSystem returns a lower-case name of the file system that holds path,
// or "" if it is none of the names defined in this package. path must
// exist.
func FileSystem(path string) (string, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return "", err
	}
	switch uint32(st.Type) { //nolint:gosec // f_type is a 32-bit magic number
	case msdosMagic:
		return FSFAT, nil
	case exfatMagic:
		return FSExFAT, nil
	case ntfsMagic, ntfs3Magic, fuseblkType:
		// NTFS on Linux is usually mounted through FUSE (ntfs-3g).
		return FSNTFS, nil
	}
	return "", nil
}
