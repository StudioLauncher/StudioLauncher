package virtualcam

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

// Supported reports whether the virtual camera is handled on this system.
func Supported() bool { return true }

// FindModules is only meaningful on Windows.
func FindModules(string) (m64, m32 string, ok bool) { return "", "", false }

// Check reports Ready when the v4l2loopback kernel module is loaded or
// installed, which OBS needs for its virtual camera, and Missing
// otherwise.
func Check(string, string) State {
	if data, err := os.ReadFile("/proc/modules"); err == nil && bytes.Contains(data, []byte("v4l2loopback ")) {
		return Ready
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if exec.CommandContext(ctx, "modinfo", "v4l2loopback").Run() == nil {
		return Ready
	}
	// modinfo lives in /sbin on some distributions, which is not always on
	// the PATH of desktop sessions.
	for _, p := range []string{"/usr/sbin/modinfo", "/sbin/modinfo"} {
		if exec.CommandContext(ctx, p, "v4l2loopback").Run() == nil {
			return Ready
		}
	}
	return Missing
}

// Install is only available on Windows.
func Install(string, string) error { return errUnsupported }

// Remove is only available on Windows.
func Remove() error { return errUnsupported }

// errUnsupported is returned by Install and Remove outside Windows.
var errUnsupported = errors.New("the virtual camera is set up by OBS itself on this system")
