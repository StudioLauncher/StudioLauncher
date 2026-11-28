package ui

import (
	"log/slog"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/integration"
)

// showIntegrationDialog registers the running executable in the start menu
// (Windows) or application list (Linux) and optionally on the desktop.
func (a *App) showIntegrationDialog() {
	exe, err := appdir.ExecutablePath()
	if err != nil {
		a.showError(err)
		return
	}
	cur := integration.Current()

	where := T("integration.where.linux", "StudioLauncher is added to the application list of the desktop environment.")
	if runtime.GOOS == "windows" {
		where = T("integration.where.windows", "StudioLauncher is added to the start menu and to the list of installed apps, where it can also be removed again.")
	}
	intro := widget.NewLabel(where + " " + T("integration.target", "The entries start this program file:"))
	intro.Wrapping = fyne.TextWrapWord
	target := widget.NewLabelWithStyle(exe, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	target.Wrapping = fyne.TextWrapBreak
	desktop := widget.NewCheck(T("integration.desktop", "Also create a shortcut on the desktop"), nil)
	desktop.SetChecked(cur.Desktop)

	items := []fyne.CanvasObject{intro, target}
	if cur.Registered && !cur.Points(exe) {
		prev := widget.NewLabel(Tf("integration.previous", "Currently registered: {{.Path}} (version {{.Version}}). Registering moves all entries to this file.",
			map[string]any{"Path": cur.Executable, "Version": cur.Version}))
		prev.Wrapping = fyne.TextWrapWord
		items = append(items, prev)
	}
	hint := widget.NewLabel(T("integration.move", "If you move or replace the program file later, start it from the new location and register again."))
	hint.Wrapping = fyne.TextWrapWord
	items = append(items, desktop, hint)

	var d dialog.Dialog
	if cur.Registered {
		remove := widget.NewButtonWithIcon(T("integration.remove", "Remove entries"), theme.DeleteIcon(), func() {
			d.Hide()
			if err := integration.Unregister(); err != nil {
				a.showError(err)
				return
			}
			a.showInfo(T("integration.title", "Desktop integration"), T("integration.removed", "The entries were removed. The program file and your data are kept."))
		})
		remove.Importance = widget.LowImportance
		items = append(items, container.NewHBox(remove))
	}
	d = dialog.NewCustomConfirm(T("integration.title", "Desktop integration"), T("integration.register", "Register"), T("common.cancel", "Cancel"),
		container.NewVBox(items...), func(ok bool) {
			if ok {
				a.registerIntegration(exe, desktop.Checked, true)
			}
		}, a.win)
	d.Resize(fyne.NewSize(560, 420))
	d.Show()
}

// registerIntegration runs the registration in the background because
// creating shortcuts on Windows starts PowerShell.
func (a *App) registerIntegration(exe string, desktop, confirm bool) {
	go func() {
		err := integration.Register(integration.Options{Executable: exe, Version: buildinfo.Version, Desktop: desktop})
		fyne.Do(func() {
			if err != nil {
				a.showError(err)
				return
			}
			if a.st.IntegrationDismissed != "" {
				a.st.IntegrationDismissed = ""
				a.saveState()
			}
			if confirm {
				a.showInfo(T("integration.title", "Desktop integration"), T("integration.done", "StudioLauncher is registered."))
			}
		})
	}()
}

// checkIntegration keeps an existing registration current. When the
// registration points to this executable, the recorded version is updated
// silently. When it points to an older or missing executable, the user is
// asked whether the entries should move to this one.
func (a *App) checkIntegration() {
	if !integration.Supported() {
		return
	}
	exe, err := appdir.ExecutablePath()
	if err != nil {
		return
	}
	cur := integration.Current()
	switch {
	case cur.Points(exe):
		if cur.Version != buildinfo.Version {
			if err := integration.Register(integration.Options{Executable: exe, Version: buildinfo.Version, Desktop: cur.Desktop}); err != nil {
				slog.Warn("updating desktop integration failed", "err", err)
			}
		}
	case cur.Outdated(exe, buildinfo.Version):
		fyne.Do(func() {
			if a.st.IntegrationDismissed == exe {
				return
			}
			msg := Tf("integration.outdated", "The start menu entries of StudioLauncher start another program file:\n{{.Path}} (version {{.Old}})\n\nUpdate them to this version ({{.New}})?",
				map[string]any{"Path": cur.Executable, "Old": cur.Version, "New": buildinfo.Version})
			dialog.ShowConfirm(T("integration.title", "Desktop integration"), msg, func(ok bool) {
				if ok {
					a.registerIntegration(exe, cur.Desktop, false)
					return
				}
				a.st.IntegrationDismissed = exe
				a.saveState()
			}, a.win)
		})
	}
}
