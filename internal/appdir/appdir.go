// Package appdir resolves the on-disk layout used for all persistent data.
//
// Everything StudioLauncher stores lives below a single root directory so that
// the application can be removed or moved without leaving files behind.
// The root is determined in this order:
//
//  1. an explicit path passed on the command line (--data-dir),
//  2. the STUDIOLAUNCHER_HOME environment variable,
//  3. the portable data directory "StudioLauncherData" next to the
//     executable, when it holds launcher data or a marker file named
//     "studiolauncher.portable" exists next to the executable (USB stick
//     use),
//  4. the per-user data directory of the operating system, when it holds
//     launcher data: %LOCALAPPDATA%\StudioLauncher on Windows and
//     $XDG_DATA_HOME/StudioLauncher (default ~/.local/share/StudioLauncher)
//     on Linux.
//
// When neither location holds data, the launcher starts for the first time
// and the user chooses between the two (see Choice).
//
// The local (non-roaming) location is used on Windows on purpose: OBS
// installations are several hundred megabytes large and must not be synced
// by roaming profiles.
package appdir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// DirName is the name of the directory created inside the OS data dir.
	DirName = "StudioLauncher"
	// EnvHome overrides the data root when set.
	EnvHome = "STUDIOLAUNCHER_HOME"
	// PortableMarker enables the portable layout next to the executable.
	PortableMarker = "studiolauncher.portable"
	// PortableDirName is the data directory used in portable layout.
	PortableDirName = "StudioLauncherData"
)

// Layout describes the directory structure below the data root. All paths
// are absolute.
type Layout struct {
	Root string
	// Portable is set for the data directory next to the executable.
	Portable bool
	// FirstStart is set when no data directory exists yet; Root is then
	// the per-user location and nothing has been created.
	FirstStart bool
}

// Resolve determines the data root according to the precedence documented in
// the package comment. It does not create any directories; call Ensure for
// that.
func Resolve(override string) (Layout, error) {
	explicit := override
	if explicit == "" {
		explicit = os.Getenv(EnvHome)
	}
	if explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return Layout{}, fmt.Errorf("resolve data dir %q: %w", explicit, err)
		}
		l := Layout{Root: abs}
		if p, err := PortableLayout(); err == nil && SamePath(p.Root, abs) {
			l.Portable = true
		}
		return l, nil
	}
	if p, err := PortableLayout(); err == nil {
		if p.HasData() || fileExists(filepath.Join(filepath.Dir(p.Root), PortableMarker)) {
			return p, nil
		}
	}
	l, err := LocalLayout()
	if err != nil {
		return Layout{}, err
	}
	l.FirstStart = !l.HasData()
	return l, nil
}

// LocalLayout is the per-user data directory of this computer.
func LocalLayout() (Layout, error) {
	base, err := defaultBase()
	if err != nil {
		return Layout{}, err
	}
	return Layout{Root: filepath.Join(base, DirName)}, nil
}

// PortableLayout is the data directory next to the executable.
func PortableLayout() (Layout, error) {
	exe, err := ExecutablePath()
	if err != nil {
		return Layout{}, err
	}
	return Layout{Root: filepath.Join(filepath.Dir(exe), PortableDirName), Portable: true}, nil
}

// HasData reports whether the root holds launcher data: the settings or the
// list of installed OBS versions. An empty or foreign directory does not
// count.
func (l Layout) HasData() bool {
	return fileExists(l.StateFile()) || fileExists(l.VersionsFile())
}

// Writable reports whether the data directory can be written, or created
// if it does not exist yet. Nothing is left behind: the test file is
// written into the directory or, if it does not exist yet, into its
// nearest existing parent.
func (l Layout) Writable() error {
	dir := l.Root
	for {
		fi, err := os.Stat(dir)
		if err == nil {
			if !fi.IsDir() {
				return fmt.Errorf("%s is not a folder", dir)
			}
			break
		}
		parent := filepath.Dir(dir)
		if !errors.Is(err, os.ErrNotExist) || parent == dir {
			return err
		}
		dir = parent
	}
	f, err := os.CreateTemp(dir, ".studiolauncher-write-test-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// SamePath compares two absolute paths, ignoring case on Windows.
func SamePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func defaultBase() (string, error) {
	switch runtime.GOOS {
	case "windows":
		// os.UserCacheDir returns %LocalAppData% on Windows.
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return d, nil
		}
		return os.UserCacheDir()
	case "linux", "freebsd", "openbsd", "netbsd":
		if d := os.Getenv("XDG_DATA_HOME"); d != "" && filepath.IsAbs(d) {
			return d, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("determine home directory: %w", err)
		}
		return filepath.Join(home, ".local", "share"), nil
	default:
		d, err := os.UserConfigDir()
		if err != nil {
			return "", errors.New("no per-user data directory available on this platform")
		}
		return d, nil
	}
}

// EnvExecutable carries the path of the executable the user started when
// the launcher re-executes itself from another location (software
// rendering on Windows, see package softgl).
const EnvExecutable = "STUDIOLAUNCHER_EXE"

// EnvRestart is set when the launcher starts a new instance of itself and
// exits, for example after restoring a backup. The new instance waits for
// the instance lock instead of failing.
const EnvRestart = "STUDIOLAUNCHER_RESTART"

// ExecutablePath returns the path of the executable the user started. It
// differs from os.Executable when the launcher runs as a relocated copy.
func ExecutablePath() (string, error) {
	if p := os.Getenv(EnvExecutable); p != "" {
		return p, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

// Runtimes is the directory holding installed OBS Studio versions.
func (l Layout) Runtimes() string { return filepath.Join(l.Root, "obs") }

// Plugins is the directory holding downloaded and normalised plugins.
func (l Layout) Plugins() string { return filepath.Join(l.Root, "plugins") }

// CustomPlugins is the directory with plugins provided by the user.
func (l Layout) CustomPlugins() string { return filepath.Join(l.Root, "custom-plugins") }

// Spaces is the directory holding user and guest spaces (configuration,
// launch profiles and assets).
func (l Layout) Spaces() string { return filepath.Join(l.Root, "spaces") }

// Run is the scratch directory for per-launch data such as assembled plugin
// trees. Its content is disposable.
func (l Layout) Run() string { return filepath.Join(l.Root, "run") }

// Cache holds re-downloadable metadata such as release lists and catalogs.
func (l Layout) Cache() string { return filepath.Join(l.Root, "cache") }

// Logs holds the launcher log files.
func (l Layout) Logs() string { return filepath.Join(l.Root, "logs") }

// Downloads is the staging directory for partially downloaded archives.
func (l Layout) Downloads() string { return filepath.Join(l.Root, "downloads") }

// StateFile is the launcher state (selections, window geometry, settings).
func (l Layout) StateFile() string { return filepath.Join(l.Root, "state.json") }

// VersionsFile is the registry of installed OBS versions.
func (l Layout) VersionsFile() string { return filepath.Join(l.Root, "versions.json") }

// LockFile guards against two launcher instances operating on the same root.
func (l Layout) LockFile() string { return filepath.Join(l.Root, "launcher.lock") }

// Ensure creates the root and all top-level directories.
func (l Layout) Ensure() error {
	for _, d := range []string{l.Root, l.Runtimes(), l.Plugins(), l.Spaces(), l.Run(), l.Cache(), l.Logs(), l.Downloads()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", d, err)
		}
	}
	return nil
}
