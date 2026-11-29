package ui

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
	"github.com/StudioLauncher/StudioLauncher/internal/virtualcam"
)

// virtualCamSetting is the virtual camera section of the settings dialog.
type virtualCamSetting struct {
	box   fyne.CanvasObject
	apply func(*state.State)
}

// virtualCamSettings shows whether the virtual camera of OBS can be used
// and offers to set it up or remove it (Windows). It is nil where the
// virtual camera is not handled.
func (a *App) virtualCamSettings() *virtualCamSetting {
	if !virtualcam.Supported() || a.svc.Runtimes == nil {
		return nil
	}
	enabled := widget.NewCheck(T("settings.virtualcam", "Provide the virtual camera of OBS (recommended)"), nil)
	enabled.SetChecked(!a.st.NoVirtualCam)
	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord
	setup := widget.NewButton(T("settings.virtualcam.setup", "Set up now"), nil)
	remove := widget.NewButton(T("settings.virtualcam.remove", "Remove"), nil)
	buttons := container.NewHBox(setup, remove)

	var refresh func()
	run := func(tasks elevate.Tasks) {
		setup.Disable()
		remove.Disable()
		go func() {
			err := runElevatedTasks(tasks)
			fyne.Do(func() {
				switch {
				case errors.Is(err, elevate.ErrCancelled):
				case err != nil:
					a.showError(fmt.Errorf("%s: %w", T("settings.virtualcam.failed", "The virtual camera could not be changed"), err))
				}
				refresh()
			})
		}()
	}
	refresh = func() {
		buttons.Hide()
		if runtime.GOOS != "windows" {
			if virtualcam.Check("", "") == virtualcam.Ready {
				status.SetText(T("settings.virtualcam.linux.ready",
					"The kernel module v4l2loopback is installed. OBS loads it when the virtual camera starts and asks for the password for that."))
			} else {
				status.SetText(T("settings.virtualcam.linux.missing",
					"Needs the kernel module v4l2loopback, which is not installed: the package v4l2loopback (on some distributions v4l2loopback-dkms or akmod-v4l2loopback). With Secure Boot, the module must be signed. OBS loads the module itself when the virtual camera starts."))
			}
			return
		}
		m64, m32, haveOBS := a.svc.VirtualCamModules()
		st := virtualcam.Check(m64, m32)
		setup.OnTapped = func() { run(elevate.Tasks{VirtualCam64: m64, VirtualCam32: m32}) }
		remove.OnTapped = func() { run(elevate.Tasks{RemoveVirtualCam: true}) }
		setup.Show()
		remove.Show()
		setup.Enable()
		remove.Enable()
		switch st {
		case virtualcam.Ready:
			status.SetText(T("settings.virtualcam.ready", "Set up for all OBS versions."))
			setup.Hide()
		case virtualcam.Outdated:
			status.SetText(T("settings.virtualcam.outdated", "Set up from an older OBS version; it is updated at the next start of OBS with administrator rights."))
			setup.SetText(T("settings.virtualcam.update", "Update now"))
		case virtualcam.Foreign:
			status.SetText(T("settings.virtualcam.foreign", "Set up by another OBS installation on this computer and used by all OBS versions in StudioLauncher as well."))
			setup.Hide()
			remove.Hide()
		default:
			remove.Hide()
			switch {
			case !haveOBS:
				status.SetText(T("settings.virtualcam.noobs", "Is set up once an OBS version is installed."))
				setup.Hide()
			case !a.st.NoOBSAdmin:
				status.SetText(T("settings.virtualcam.missing.admin", "Not set up yet; this happens at the next start of OBS."))
			default:
				status.SetText(T("settings.virtualcam.missing", "Not set up yet. Setting it up needs administrator rights once."))
			}
		}
		if setup.Visible() || remove.Visible() {
			buttons.Show()
		}
	}
	refresh()
	help := widget.NewLabel(T("settings.virtualcam.help",
		"Video applications such as Zoom, Discord or video calls in the browser can use the picture of OBS as a camera. On Windows, StudioLauncher registers the camera of the newest installed OBS version once for all versions (folder StudioLauncher in Program Files)."))
	help.Wrapping = fyne.TextWrapWord
	if runtime.GOOS != "windows" {
		help.SetText(T("settings.virtualcam.help.linux",
			"Video applications such as Zoom, Discord or video calls in the browser can use the picture of OBS as a camera. StudioLauncher points out what is missing for it."))
	}
	return &virtualCamSetting{
		box: container.NewVBox(
			widget.NewLabelWithStyle(T("settings.virtualcam.title", "Virtual camera"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			help, enabled, status, buttons),
		apply: func(s *state.State) { s.NoVirtualCam = !enabled.Checked },
	}
}

// runElevatedTasks lets the elevated helper do tasks and waits for it.
func runElevatedTasks(tasks elevate.Tasks) error {
	self, err := appdir.ExecutablePath()
	if err != nil {
		return err
	}
	proc, err := elevate.StartWith(self, nil, tasks)
	if err != nil {
		return err
	}
	if err := proc.Wait(); err != nil {
		slog.Warn("elevated task failed", "err", err)
		return err
	}
	return nil
}
