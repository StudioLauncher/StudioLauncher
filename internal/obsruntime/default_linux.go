//go:build linux

package obsruntime

import (
	"path/filepath"
	"time"
)

// Default returns the backend for this platform.
func Default(c Config) (Backend, error) {
	return &FlatpakBackend{
		Dir:           filepath.Join(c.RuntimesDir, "flatpak"),
		CacheFile:     filepath.Join(c.CacheDir, "flatpak-commits.json"),
		Releases:      c.Releases,
		ReleaseMaxAge: 6 * time.Hour,
	}, nil
}
