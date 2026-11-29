//go:build !windows

package vcredist

// Installed is only meaningful on Windows.
func Installed() (Version, bool) { return Version{}, false }

// Missing is always false outside Windows.
func Missing() bool { return false }

// Verify accepts nothing outside Windows.
func Verify(string) error { return ErrUntrusted }

// Lock does nothing outside Windows.
func Lock(string) (func(), error) { return func() {}, nil }
