package ui

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/bundle"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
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
	// want is the OBS version of an imported profile; it is selected and
	// downloaded as soon as the list of versions is known.
	want string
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
	w.btn = widget.NewButtonWithIcon(T("welcome.download", "Download OBS Studio"), theme.DownloadIcon(), func() { w.install(true) })
	w.btn.Importance = widget.HighImportance
	w.btn.Disable()

	items := []fyne.CanvasObject{title, text, widget.NewSeparator(),
		widget.NewLabel(T("welcome.version", "Version")), w.sel.Object()}
	if c := sysobs.Detect(); len(c) > 0 && !a.st.SystemImportOffered {
		w.importInst = c[0]
		check, row := wrappedCheck(Tf("welcome.import.full",
			"Take over my OBS profiles, scene collections and plugins from {{.Path}}",
			map[string]any{"Path": string(w.importInst.Config)}), nil)
		check.SetChecked(true)
		w.importCheck = check
		items = append(items, row)
	}
	items = append(items, w.status, container.NewHBox(w.btn))

	// An export or backup brings its own OBS version, so nothing has to be
	// chosen above.
	importText := widget.NewLabel(T("welcome.import.text",
		"Already have an exported launch profile or a full backup? Import it right away; the OBS version it was used with is downloaded automatically."))
	importText.Wrapping = fyne.TextWrapWord
	importBtn := widget.NewButtonWithIcon(T("transfer.import", "Import profile..."), theme.DownloadIcon(), w.importProfile)
	restoreBtn := widget.NewButtonWithIcon(T("transfer.restore", "Restore backup..."), theme.HistoryIcon(), a.chooseRestoreFile)
	items = append(items, widget.NewSeparator(), importText, container.NewGridWithColumns(2, importBtn, restoreBtn))

	if len(a.available) > 0 {
		w.setAvailable(a.available, nil)
	}
	card := widget.NewCard("", "", container.NewVBox(items...))
	return container.NewVScroll(newMaxWidth(640, container.NewPadded(card)))
}

// importProfile imports an exported launch profile and installs the OBS
// version recorded in it.
func (w *welcomeState) importProfile() {
	a := w.a
	a.chooseImportFile(a.space, func(res bundle.ImportResult) {
		a.selected = res.Profile.ID
		a.saveState()
		w.want = res.Manifest.OBSVersion
		if w.want == "" {
			w.status.SetText(T("welcome.import.noversion", "The profile was imported. The export names no OBS version; download one above."))
			return
		}
		if len(a.available) == 0 {
			w.status.SetText(Tf("welcome.import.waiting", "The profile was imported. OBS {{.Version}} is downloaded as soon as the list of versions has been loaded.",
				map[string]any{"Version": displayVersion(w.want)}))
			return
		}
		w.installWanted()
	}, nil)
}

// installWanted downloads the OBS version of an imported profile, or
// explains why that is not possible.
func (w *welcomeState) installWanted() {
	want := w.want
	w.want = ""
	for label, av := range w.byLabel {
		if av.Version.String() != want {
			continue
		}
		if av.Unavailable {
			break
		}
		w.sel.SetSelected(label)
		w.install(false)
		return
	}
	w.status.SetText(Tf("welcome.import.unavailable", "The profile was imported. OBS {{.Version}}, which it was exported with, cannot be downloaded here; download another version above.",
		map[string]any{"Version": displayVersion(want)}))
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
	if w.want != "" && len(opts) > 0 && err == nil {
		defer w.installWanted()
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

// install downloads the selected version. takeOver allows taking over the
// regularly installed OBS when that was offered and is checked; it is not
// done after a profile was imported.
func (w *welcomeState) install(takeOver bool) {
	a := w.a
	av, ok := w.byLabel[w.sel.Selected]
	if !ok {
		return
	}
	a.installVersion(av, func(inst obsruntime.Installed) {
		a.st.SystemImportOffered = true
		if takeOver && w.importCheck != nil && w.importCheck.Checked {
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

// displayVersion returns a stored version identifier ("33.0.3" or
// "33.0.3+owner/name") as shown to the user.
func displayVersion(id string) string {
	if v, err := obsver.Parse(id); err == nil {
		return v.Display()
	}
	return id
}

// versionLabel is the text of a version in selection lists.
func versionLabel(v obsruntime.Available) string {
	label := v.Version.Display()
	if v.Prerelease {
		label += " (" + T("version.beta", "pre-release") + ")"
	}
	if v.Unavailable {
		label += " " + T("version.unavailable", "(Flatpak error)")
	}
	return label
}
