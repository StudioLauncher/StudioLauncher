//go:build linux

package integration

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/branding"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
)

// Desktop entry keys that record the registration.
const (
	keyExecutable = "X-StudioLauncher-Executable"
	keyVersion    = "X-StudioLauncher-Version"
)

func supported() bool { return true }

func desktopFileName() string { return buildinfo.AppID + ".desktop" }

// applicationsDir is $XDG_DATA_HOME/applications.
func applicationsDir() (string, error) {
	d, err := dataHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "applications"), nil
}

// iconPath is the logo in the user's hicolor icon theme, the fallback theme
// every desktop searches.
func iconPath() (string, error) {
	d, err := dataHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "icons", "hicolor", "256x256", "apps", buildinfo.AppID+".png"), nil
}

// dataHome is $XDG_DATA_HOME, by default ~/.local/share.
func dataHome() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

// desktopDir returns the user's desktop folder as configured with
// xdg-user-dirs, or "" if there is none.
func desktopDir() string {
	home, _ := os.UserHomeDir()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "xdg-user-dir", "DESKTOP").Output(); err == nil {
		d := strings.TrimSpace(string(out))
		// xdg-user-dir answers with the home directory when no desktop
		// folder is configured; a shortcut there would only clutter it.
		if filepath.IsAbs(d) && filepath.Clean(d) != filepath.Clean(home) {
			if fi, err := os.Stat(d); err == nil && fi.IsDir() {
				return d
			}
		}
		return ""
	}
	if home != "" {
		d := filepath.Join(home, "Desktop")
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			return d
		}
	}
	return ""
}

// desktopEntry renders the desktop entry for o.
func desktopEntry(o Options) []byte {
	var b bytes.Buffer
	b.WriteString("[Desktop Entry]\n")
	b.WriteString("Type=Application\n")
	b.WriteString("Version=1.5\n")
	b.WriteString("Name=" + buildinfo.AppName + "\n")
	b.WriteString("GenericName=OBS Studio launcher\n")
	b.WriteString("GenericName[de]=OBS-Studio-Starter\n")
	b.WriteString("Comment=Versions, launch profiles and plugins for OBS Studio\n")
	b.WriteString("Comment[de]=Versionen, Startprofile und Plugins für OBS Studio\n")
	b.WriteString("Exec=" + execQuote(o.Executable) + "\n")
	b.WriteString("TryExec=" + escapeValue(o.Executable) + "\n")
	// The logo is installed into the user's icon theme under the
	// application id (see iconPath).
	b.WriteString("Icon=" + buildinfo.AppID + "\n")
	b.WriteString("Terminal=false\n")
	b.WriteString("Categories=AudioVideo;Video;\n")
	b.WriteString("Keywords=OBS;stream;recording;\n")
	b.WriteString("StartupNotify=true\n")
	// Window managers on X11 match windows by their WM_CLASS, which the
	// GUI toolkit (GLFW) sets to the window title. On Wayland the
	// application id matches the name of the desktop entry.
	b.WriteString("StartupWMClass=" + buildinfo.AppName + "\n")
	b.WriteString(keyExecutable + "=" + escapeValue(o.Executable) + "\n")
	b.WriteString(keyVersion + "=" + escapeValue(o.Version) + "\n")
	return b.Bytes()
}

// escapeValue applies the string escaping of the desktop entry
// specification.
func escapeValue(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`).Replace(s)
}

// execQuote quotes a path for the Exec key: the argument is enclosed in
// double quotes with ", `, $ and \ escaped by a backslash, % is doubled,
// and the result is escaped as a string value.
func execQuote(p string) string {
	q := `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(p) + `"`
	return escapeValue(strings.ReplaceAll(q, "%", "%%"))
}

// unescapeValue reverses escapeValue.
func unescapeValue(s string) string {
	return strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t", `\r`, "\r").Replace(s)
}

// writeFile replaces path atomically with data, creating its folder.
func writeFile(path string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// bestEffort runs a helper that improves the integration on some desktops
// and is not available on others.
func bestEffort(name string, args ...string) {
	if _, err := exec.LookPath(name); err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, name, args...).Run()
}

func register(o Options) error {
	apps, err := applicationsDir()
	if err != nil {
		return err
	}
	icon, err := iconPath()
	if err != nil {
		return err
	}
	if err := writeFile(icon, branding.Icon, 0o644); err != nil {
		return err
	}
	data := desktopEntry(o)
	menu := filepath.Join(apps, desktopFileName())
	if err := writeFile(menu, data, 0o644); err != nil {
		return err
	}
	bestEffort("update-desktop-database", apps)

	desk := desktopDir()
	if desk == "" {
		if o.Desktop {
			return errors.New("no desktop folder found")
		}
		return nil
	}
	shortcut := filepath.Join(desk, desktopFileName())
	if !o.Desktop {
		if err := os.Remove(shortcut); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	// Desktop shortcuts must be executable; GNOME additionally asks the
	// user to trust them unless they are marked as trusted.
	if err := writeFile(shortcut, data, 0o755); err != nil {
		return err
	}
	bestEffort("gio", "set", shortcut, "metadata::trusted", "true")
	return nil
}

func unregister() error {
	var errs []error
	if icon, err := iconPath(); err == nil {
		if err := os.Remove(icon); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	if apps, err := applicationsDir(); err == nil {
		if err := os.Remove(filepath.Join(apps, desktopFileName())); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
		bestEffort("update-desktop-database", apps)
	}
	if desk := desktopDir(); desk != "" {
		if err := os.Remove(filepath.Join(desk, desktopFileName())); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func current() Status {
	apps, err := applicationsDir()
	if err != nil {
		return Status{}
	}
	st := readEntry(filepath.Join(apps, desktopFileName()))
	if st.Registered {
		if desk := desktopDir(); desk != "" {
			_, err := os.Stat(filepath.Join(desk, desktopFileName()))
			st.Desktop = err == nil
		}
	}
	return st
}

// readEntry extracts the registration keys from a desktop entry.
func readEntry(path string) Status {
	f, err := os.Open(path)
	if err != nil {
		return Status{}
	}
	defer f.Close()
	var st Status
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case keyExecutable:
			st.Executable = unescapeValue(strings.TrimSpace(v))
		case keyVersion:
			st.Version = unescapeValue(strings.TrimSpace(v))
		}
	}
	st.Registered = st.Executable != ""
	return st
}
