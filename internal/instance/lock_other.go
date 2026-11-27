//go:build !unix && !windows

package instance

// lock is a no-op on platforms without a supported locking primitive.
func lock(string) (func(), error) { return func() {}, nil }
