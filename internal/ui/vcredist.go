package ui

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/vcredist"
)

// ensureRuntime calls then once the Visual C++ runtime that OBS needs on
// Windows is installed. If it is missing, the user can install it, start
// anyway (for this session) or cancel. On other systems then runs at once.
func (a *App) ensureRuntime(then func()) {
	if a.runtimeSkipped || !vcredist.Missing() {
		then()
		return
	}
	text := widget.NewLabel(T("vcredist.missing",
		"OBS Studio needs the Microsoft Visual C++ Redistributable (x64), which is missing on this computer or too old. Without it, OBS does not start.\n\n"+
			"StudioLauncher can download it from Microsoft (about 25 MB) and install it. Windows asks for administrator rights."))
	text.Wrapping = fyne.TextWrapWord
	var d dialog.Dialog
	install := widget.NewButton(T("vcredist.install", "Install"), func() {
		d.Hide()
		a.installRuntime(then)
	})
	install.Importance = widget.HighImportance
	anyway := widget.NewButton(T("vcredist.anyway", "Start anyway"), func() {
		d.Hide()
		a.runtimeSkipped = true
		then()
	})
	cancel := widget.NewButton(T("common.cancel", "Cancel"), func() { d.Hide() })
	d = dialog.NewCustomWithoutButtons(T("vcredist.title", "Visual C++ Redistributable"),
		container.NewBorder(nil, container.NewHBox(layout.NewSpacer(), cancel, anyway, install), nil, nil, scrollable(text)), a.win)
	a.fit(d, 520, 280)
	d.Show()
}

// installRuntime downloads, verifies and installs the runtime, then calls
// then if it is installed afterwards.
func (a *App) installRuntime(then func()) {
	pd := newProgressDialog(a.win, T("vcredist.title", "Visual C++ Redistributable"), T("install.starting", "Preparing..."))
	go func() {
		dest := filepath.Join(a.svc.Layout.Cache(), "vc_redist.x64.exe")
		err := vcredist.Download(pd.Context(), dest, func(done, total int64) {
			pd.Update(byteProgress(T("install.download", "Downloading"), done, total), done, total)
		})
		release := func() {}
		if err == nil {
			release, err = vcredist.Lock(dest)
		}
		if err == nil {
			err = vcredist.Verify(dest)
		}
		code := 0
		if err == nil {
			pd.Update(T("vcredist.installing", "Installing. Please confirm the request of Windows..."), 0, -1)
			var proc elevate.Process
			if proc, err = elevate.RunAs(dest, vcredist.InstallArgs, ""); err == nil {
				err = proc.Wait()
				var exit *elevate.ExitError
				if errors.As(err, &exit) {
					code, err = exit.Code, nil
				}
			}
		}
		release()
		_ = os.Remove(dest)
		pd.Close()
		slog.Info("Visual C++ Redistributable installation", "exit_code", code, "err", err)
		fyne.Do(func() { a.runtimeInstalled(code, err, then) })
	}()
}

// installerCancelled is the exit code of the installer when the user
// cancels it.
const installerCancelled = 1602

func (a *App) runtimeInstalled(code int, err error, then func()) {
	title := T("vcredist.title", "Visual C++ Redistributable")
	switch {
	case errors.Is(err, elevate.ErrCancelled) || code == installerCancelled:
		a.showInfo(title, T("vcredist.cancelled", "The installation was cancelled. OBS is not started."))
	case err != nil:
		a.showError(fmt.Errorf("%s: %w", Tf("vcredist.failed",
			"The Visual C++ Redistributable could not be installed. Install it manually from {{.URL}}", map[string]any{"URL": vcredist.URL}), err))
	case !vcredist.Succeeded(code):
		a.showError(errors.New(Tf("vcredist.exitcode",
			"The installer of the Visual C++ Redistributable ended with code {{.Code}}. Install it manually from {{.URL}}",
			map[string]any{"Code": code, "URL": vcredist.URL})))
	case vcredist.RestartRequired(code):
		a.showInfo(title, T("vcredist.restart", "The Visual C++ Redistributable is installed. Windows asks for a restart; if OBS does not start, restart the computer."))
		then()
	case vcredist.Missing():
		a.showError(errors.New(Tf("vcredist.stillmissing",
			"The installer finished, but the Visual C++ Redistributable is still not found. Install it manually from {{.URL}}", map[string]any{"URL": vcredist.URL})))
	default:
		then()
	}
}
