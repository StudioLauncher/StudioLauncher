//go:build !linux && !windows

package fsutil

// FileSystem is not implemented on this platform and returns "".
func FileSystem(string) (string, error) { return "", nil }
