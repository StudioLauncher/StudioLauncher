// Package instance prevents two launcher processes from using the same data
// root at the same time. Concurrent instances would race on the config
// links inside OBS installations and on the state files.
//
// The lock is an operating system file lock (flock on Unix, an exclusive
// share mode on Windows). It is released automatically when the process
// ends, so a crash never leaves a stale lock behind.
package instance

import "errors"

// ErrLocked is returned when another instance holds the lock.
var ErrLocked = errors.New("StudioLauncher is already running")

// Lock acquires the lock file at path. The returned function releases it.
func Lock(path string) (func(), error) { return lock(path) }
