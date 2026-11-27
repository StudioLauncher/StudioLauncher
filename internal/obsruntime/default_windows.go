//go:build windows

package obsruntime

import (
	"path/filepath"
	"runtime"
	"time"
)

// Default returns the backend for this platform.
func Default(c Config) (Backend, error) {
	arch := "x64"
	if runtime.GOARCH == "arm64" {
		arch = "arm64"
	}
	return &ZipBackend{
		Releases:      c.Releases,
		Dir:           filepath.Join(c.RuntimesDir, "windows-"+arch),
		Downloads:     c.DownloadsDir,
		HTTP:          c.HTTP,
		UserAgent:     c.UserAgent,
		Arch:          arch,
		ReleaseMaxAge: 6 * time.Hour,
	}, nil
}
