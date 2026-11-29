//go:build !windows && !linux

package virtualcam

import "errors"

// Supported reports whether the virtual camera is handled on this system.
func Supported() bool { return false }

// FindModules is only meaningful on Windows.
func FindModules(string) (m64, m32 string, ok bool) { return "", "", false }

// Check is not implemented on this platform.
func Check(string, string) State { return Unsupported }

// Install is only available on Windows.
func Install(string, string) error { return errUnsupported }

// Remove is only available on Windows.
func Remove() error { return errUnsupported }

// errUnsupported is returned by Install and Remove outside Windows.
var errUnsupported = errors.New("the virtual camera is set up by OBS itself on this system")
