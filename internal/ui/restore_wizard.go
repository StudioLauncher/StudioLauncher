package ui

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/backup"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/integration"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// installTarget is where the restore wizard installs the launcher: the
// per-user program folder on Windows and ~/.local/bin on Linux. Neither
// requires administrator rights.
func installTarget() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			return "", errors.New("LOCALAPPDATA is not set")
		}
		return filepath.Join(base, "Programs", buildinfo.AppName, buildinfo.AppName+".exe"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin", "studiolauncher"), nil
}

// RunRestore shows the restore wizard of the self-extracting backup
// archive (the running executable) and returns when the window closes.
// After a successful restore the wizard starts the installed launcher.
func RunRestore(svc *launch.Service, archive string) {
	initI18n()
	fa := app.NewWithID(buildinfo.AppID)
	fa.Settings().SetTheme(launcherTheme{})
	fa.SetIcon(theme.MediaVideoIcon())
	a := &App{fa: fa, svc: svc, st: state.State{LastProfile: map[string]string{}}, restoreOnly: true, noSave: true}
	a.win = fa.NewWindow(buildinfo.AppName + " - " + T("restore.title", "Restore backup"))
	a.win.SetMaster()
	a.win.Resize(fyne.NewSize(760, 480))
	a.win.CenterOnScreen()

	title := widget.NewLabelWithStyle(T("wizard.title", "Restore StudioLauncher backup"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	text := widget.NewLabel(T("wizard.text",
		"This file is a full backup of StudioLauncher. The restore installs StudioLauncher on this computer and restores the launch profiles, OBS profiles, scene collections, assets and settings."))
	text.Wrapping = fyne.TextWrapWord
	start := widget.NewButtonWithIcon(T("wizard.start", "Restore..."), theme.DownloadIcon(), func() { a.startWizard(archive) })
	start.Importance = widget.HighImportance
	quit := widget.NewButtonWithIcon(T("main.exit", "Exit"), theme.LogoutIcon(), fa.Quit)
	a.win.SetContent(container.NewBorder(
		container.NewVBox(container.NewPadded(title), widget.NewSeparator()),
		container.NewPadded(container.NewHBox(quit, layout.NewSpacer(), start)),
		nil, nil,
		container.NewPadded(container.NewVBox(text)),
	))
	fa.Lifecycle().SetOnStarted(func() { a.startWizard(archive) })
	a.win.ShowAndRun()
}

func (a *App) startWizard(archive string) {
	target, targetErr := installTarget()
	a.openBackup(archive, func(arc *backup.Archive) {
		install, installRow := wrappedCheck(Tf("wizard.install", "Install StudioLauncher to {{.Path}}", map[string]any{"Path": target}), nil)
		menu := widget.NewCheck(T("wizard.menu", "Add to the start menu / application list"), nil)
		desktop := widget.NewCheck(T("integration.desktop", "Also create a shortcut on the desktop"), nil)
		install.OnChanged = func(on bool) {
			if on {
				menu.Enable()
				desktop.Enable()
			} else {
				menu.Disable()
				desktop.Disable()
			}
		}
		var extra []fyne.CanvasObject
		if targetErr == nil {
			install.SetChecked(true)
			extra = append(extra, widget.NewSeparator(), installRow)
			if integration.Supported() {
				menu.SetChecked(true)
				extra = append(extra, menu, desktop)
			}
		}
		a.confirmRestore(arc, extra, func(includeOBS bool, downloads []string) {
			installed := install.Checked && targetErr == nil
			before := func() error {
				if !installed {
					return nil
				}
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					return err
				}
				if err := backup.ExtractLauncher(archive, target); err != nil {
					return err
				}
				if menu.Checked && integration.Supported() {
					return integration.Register(integration.Options{Executable: target, Version: buildinfo.Version, Desktop: desktop.Checked})
				}
				return nil
			}
			a.runRestore(arc, includeOBS, downloads, before, func() {
				// Start the installed launcher, or this file without the
				// restore wizard when nothing was installed.
				exe, args := target, []string(nil)
				if !installed {
					exe, args = archive, []string{"--skip-restore"}
				}
				if err := a.restartWith(exe, args...); err != nil {
					a.showError(err)
				}
			})
		})
	})
}
