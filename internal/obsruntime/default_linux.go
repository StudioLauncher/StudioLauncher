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
		Releases:      c.Releases,
		ReleaseMaxAge: 6 * time.Hour,
		Downloads:     c.DownloadsDir,
		HTTP:          c.HTTP,
		UserAgent:     c.UserAgent,
	}, nil
}
