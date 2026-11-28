//go:build windows

package integration

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
)

const (
	// uninstallKey is the per-user entry in "Installed apps".
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + buildinfo.AppName
	// appPathsKey lets "StudioLauncher" be started from the Run dialog.
	appPathsKey = `Software\Microsoft\Windows\CurrentVersion\App Paths\` + buildinfo.AppName + ".exe"

	valueExecutable = "StudioLauncherExecutable"
	valueDesktop    = "StudioLauncherDesktop"

	shortcutName = buildinfo.AppName + ".lnk"
)

func supported() bool { return true }

func shortcutPath(folder *windows.KNOWNFOLDERID) (string, error) {
	dir, err := windows.KnownFolderPath(folder, windows.KF_FLAG_CREATE)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, shortcutName), nil
}

// createShortcut writes a .lnk file through the WScript.Shell COM object,
// which every Windows installation provides. The values are passed in
// environment variables, so no quoting of paths inside the script is
// needed.
func createShortcut(lnk, target string) error {
	const script = `$ErrorActionPreference = 'Stop'
$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:SL_LINK)
$s.TargetPath = $env:SL_TARGET
$s.WorkingDirectory = $env:SL_DIR
$s.IconLocation = $env:SL_TARGET + ',0'
$s.Description = $env:SL_DESCRIPTION
$s.Save()`
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.Env = append(os.Environ(),
		"SL_LINK="+lnk,
		"SL_TARGET="+target,
		"SL_DIR="+filepath.Dir(target),
		"SL_DESCRIPTION=Versionen, Startprofile und Plugins für OBS Studio",
	)
	// CREATE_NO_WINDOW: no console window flashes up.
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if out, err := cmd.CombinedOutput(); err != nil {
		return errors.New("creating shortcut failed: " + strings.TrimSpace(string(out)))
	}
	return nil
}

func register(o Options) error {
	menu, err := shortcutPath(windows.FOLDERID_Programs)
	if err != nil {
		return err
	}
	if err := createShortcut(menu, o.Executable); err != nil {
		return err
	}
	desk, err := shortcutPath(windows.FOLDERID_Desktop)
	if err != nil {
		return err
	}
	if o.Desktop {
		if err := createShortcut(desk, o.Executable); err != nil {
			return err
		}
	} else if err := os.Remove(desk); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallKey, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	quoted := `"` + o.Executable + `"`
	strs := map[string]string{
		"DisplayName":          buildinfo.AppName,
		"DisplayVersion":       o.Version,
		"Publisher":            buildinfo.AppName,
		"DisplayIcon":          o.Executable + ",0",
		"InstallLocation":      filepath.Dir(o.Executable),
		"UninstallString":      quoted + " --unregister",
		"QuietUninstallString": quoted + " --unregister --quiet",
		"URLInfoAbout":         buildinfo.RepoURL,
		valueExecutable:        o.Executable,
	}
	for name, v := range strs {
		if err := k.SetStringValue(name, v); err != nil {
			return err
		}
	}
	desktop := uint32(0)
	if o.Desktop {
		desktop = 1
	}
	dwords := map[string]uint32{"NoModify": 1, "NoRepair": 1, valueDesktop: desktop}
	if fi, err := os.Stat(o.Executable); err == nil {
		dwords["EstimatedSize"] = uint32(fi.Size() / 1024)
	}
	for name, v := range dwords {
		if err := k.SetDWordValue(name, v); err != nil {
			return err
		}
	}

	ap, _, err := registry.CreateKey(registry.CURRENT_USER, appPathsKey, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer ap.Close()
	if err := ap.SetStringValue("", o.Executable); err != nil {
		return err
	}
	return ap.SetStringValue("Path", filepath.Dir(o.Executable))
}

func unregister() error {
	var errs []error
	for _, folder := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Programs, windows.FOLDERID_Desktop} {
		if p, err := shortcutPath(folder); err == nil {
			if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
		}
	}
	for _, key := range []string{uninstallKey, appPathsKey} {
		if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil && !errors.Is(err, registry.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func current() Status {
	k, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.QUERY_VALUE)
	if err != nil {
		return Status{}
	}
	defer k.Close()
	exe, _, err := k.GetStringValue(valueExecutable)
	if err != nil || exe == "" {
		return Status{}
	}
	version, _, _ := k.GetStringValue("DisplayVersion")
	desktop, _, _ := k.GetIntegerValue(valueDesktop)
	st := Status{Registered: true, Executable: exe, Version: version, Desktop: desktop == 1}
	if p, err := shortcutPath(windows.FOLDERID_Desktop); err == nil {
		_, err := os.Stat(p)
		st.Desktop = err == nil
	}
	return st
}
