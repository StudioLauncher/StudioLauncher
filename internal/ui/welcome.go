package ui

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
	"github.com/StudioLauncher/StudioLauncher/internal/sysobs"
)

// welcomeState is the first-run screen shown while no OBS version is
// installed.
type welcomeState struct {
	a           *App
	sel         *dropDown
	status      *widget.Label
	btn         *widget.Button
	importCheck *widget.Check
	importInst  sysobs.Installation
	byLabel     map[string]obsruntime.Available
}

func (a *App) welcomeView() fyne.CanvasObject {
	w := &welcomeState{a: a, byLabel: map[string]obsruntime.Available{}}
	a.welcome = w

	title := widget.NewLabelWithStyle(T("welcome.title", "Welcome to StudioLauncher"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	text := widget.NewLabel(T("welcome.text",
		"StudioLauncher manages OBS Studio versions, launch profiles and plugins. "+
			"To get started, download OBS Studio. It is stored in StudioLauncher's own data folder "+
			"and does not change other OBS installations on this computer."))
	text.Wrapping = fyne.TextWrapWord

	w.sel = newDropDown(a.win, nil, nil)
	w.sel.PlaceHolder = T("welcome.loading", "Loading available versions...")
	w.sel.Refresh()
	w.status = widget.NewLabel("")
	w.status.Wrapping = fyne.TextWrapWord
	w.btn = widget.NewButtonWithIcon(T("welcome.download", "Download OBS Studio"), theme.DownloadIcon(), w.install)
	w.btn.Importance = widget.HighImportance
	w.btn.Disable()

	items := []fyne.CanvasObject{title, text, widget.NewSeparator(),
		widget.NewLabel(T("welcome.version", "Version")), w.sel.Object()}
	if c := sysobs.Detect(); len(c) > 0 && !a.st.SystemImportOffered {
		w.importInst = c[0]
		w.importCheck = widget.NewCheck(Tf("welcome.import.full",
			"Take over my OBS profiles, scene collections and plugins from {{.Path}}",
			map[string]any{"Path": string(w.importInst.Config)}), nil)
		w.importCheck.SetChecked(true)
		items = append(items, w.importCheck)
	}
	items = append(items, w.status, container.NewHBox(w.btn))

	if len(a.available) > 0 {
		w.setAvailable(a.available, nil)
	}
	card := widget.NewCard("", "", container.NewVBox(items...))
	return container.NewCenter(container.NewGridWrap(fyne.NewSize(600, 430), card))
}

func (w *welcomeState) setAvailable(av []obsruntime.Available, err error) {
	var opts []string
	w.byLabel = map[string]obsruntime.Available{}
	disabled := map[string]bool{}
	for _, v := range av {
		label := versionLabel(v)
		w.byLabel[label] = v
		disabled[label] = v.Unavailable
		opts = append(opts, label)
	}
	w.sel.Options = opts
	w.sel.Disabled = disabled
	// The list is sorted newest first; preselect the newest installable
	// stable version, or the newest installable one.
	pick := ""
	for _, o := range opts {
		if !disabled[o] && !w.byLabel[o].Prerelease {
			pick = o
			break
		}
	}
	if pick == "" {
		for _, o := range opts {
			if !disabled[o] {
				pick = o
				break
			}
		}
	}
	if pick != "" {
		w.sel.SetSelected(pick)
		w.btn.Enable()
		w.status.SetText("")
	}
	switch {
	case errors.Is(err, obsruntime.ErrFlatpakMissing):
		w.btn.Disable()
		w.status.SetText(T("welcome.noflatpak", "Flatpak is required to run OBS Studio on Linux but was not found. Install Flatpak from your distribution and restart StudioLauncher (see https://flatpak.org/setup/)."))
	case err != nil && len(opts) == 0:
		w.status.SetText(T("welcome.offline", "The list of OBS versions could not be loaded. Check the internet connection and restart StudioLauncher."))
	}
	w.sel.Refresh()
}

func (w *welcomeState) install() {
	a := w.a
	av, ok := w.byLabel[w.sel.Selected]
	if !ok {
		return
	}
	a.installVersion(av, func(inst obsruntime.Installed) {
		a.st.SystemImportOffered = true
		if w.importCheck != nil && w.importCheck.Checked {
			res, err := a.svc.ImportSystem(a.space, launch.SystemImportOptions{Installation: w.importInst, Plugins: true, CollectMedia: true})
			if err != nil {
				a.showError(err)
			} else {
				a.selected = res.Profile.ID
			}
		}
		a.reloadProfiles()
		a.ensureDefaultProfile()
		a.welcome = nil
		a.saveState()
		a.showAppropriateView()
	})
}

// ensureDefaultProfile creates a first launch profile when the space has
// none, so that the user can start OBS right away.
func (a *App) ensureDefaultProfile() {
	if len(a.profiles) > 0 {
		return
	}
	name := T("profile.default", "Default")
	p := space.NewProfile(name, name, name)
	a.profiles = []space.Profile{p}
	a.selected = p.ID
	a.saveProfiles()
}

// versionLabel is the text of a version in selection lists.
func versionLabel(v obsruntime.Available) string {
	label := v.Version.String()
	if v.Prerelease {
		label += " (" + T("version.beta", "pre-release") + ")"
	}
	if v.Unavailable {
		label += " " + T("version.unavailable", "(Flatpak error)")
	}
	return label
}
