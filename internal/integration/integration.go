// Package integration registers the portable launcher executable with the
// desktop environment: an entry in the start menu or application list, an
// optional desktop shortcut and, on Windows, an entry in the list of
// installed apps.
//
// StudioLauncher is a single file that can live anywhere. The registration
// therefore always points to the executable the user started it from.
// Registering again from another location (for example a newly downloaded
// version) moves every entry to the new file. The registration itself is
// the record of what was registered: the Windows registry entry and the
// Linux desktop entry carry the path and version of the registered
// executable, so no further state is needed and several data folders do not
// disagree about it.
//
// Removing the registration (Windows: "Uninstall" in the list of installed
// apps, which runs the executable with --unregister) deletes only the
// entries. The executable and the data folder stay where they are.
package integration

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// ErrUnsupported is returned on platforms without desktop integration.
var ErrUnsupported = errors.New("desktop integration is not supported on this platform")

// Options describe a registration.
type Options struct {
	// Executable is the absolute path of the launcher executable.
	Executable string
	// Version is the launcher version of Executable.
	Version string
	// Desktop additionally creates a shortcut on the desktop.
	Desktop bool
}

// Status is the current registration.
type Status struct {
	Registered bool
	Executable string
	Version    string
	Desktop    bool
}

// Supported reports whether this platform offers desktop integration.
func Supported() bool { return supported() }

// Register creates or updates all entries for o. Entries of a previous
// registration are replaced; a desktop shortcut that is no longer wanted is
// removed.
func Register(o Options) error {
	if !filepath.IsAbs(o.Executable) {
		return errors.New("executable path must be absolute")
	}
	return register(o)
}

// Unregister removes all entries. Missing entries are not an error.
func Unregister() error { return unregister() }

// Current reads the registration from the system.
func Current() Status { return current() }

// Points reports whether the registration refers to exe.
func (s Status) Points(exe string) bool {
	if !s.Registered {
		return false
	}
	a, b := filepath.Clean(s.Executable), filepath.Clean(exe)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// Outdated reports whether the registration should be moved to exe, which
// runs version: it points to another file that no longer exists or whose
// version is older than version.
func (s Status) Outdated(exe, version string) bool {
	if !s.Registered || s.Points(exe) {
		return false
	}
	if _, err := os.Stat(s.Executable); err != nil {
		return true
	}
	return newer(version, s.Version)
}

// newer reports whether version a is higher than b. Unparsable versions
// (development builds) are never newer.
func newer(a, b string) bool {
	va, err := semver.NewVersion(a)
	if err != nil {
		return false
	}
	vb, err := semver.NewVersion(b)
	if err != nil {
		return true
	}
	return va.GreaterThan(vb)
}
