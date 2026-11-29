package ui

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

// locationPill shows where the data of this session is kept: "portable" or
// the name of the computer. A click offers to switch the location.
func (a *App) locationPill() fyne.CanvasObject {
	if a.svc == nil {
		return container.NewHBox()
	}
	l := a.svc.Layout
	icon := theme.ComputerIcon()
	if l.Portable {
		icon = theme.StorageIcon()
	}
	return newPill(icon, locationName(l), a.showLocationDialog)
}

// locationName is the short name of a data directory.
func locationName(l appdir.Layout) string {
	if l.Portable {
		return T("location.portable", "portable")
	}
	if local, err := appdir.LocalLayout(); err == nil && !appdir.SamePath(local.Root, l.Root) {
		return T("location.custom", "own folder")
	}
	if host, err := os.Hostname(); err == nil && host != "" {
		return host
	}
	return T("location.thispc", "this PC")
}

// locationOption describes one of the two data locations.
type locationOption struct {
	layout   appdir.Layout
	title    string
	text     string
	button   string
	icon     fyne.Resource
	disabled string // reason why the location cannot be used
	warning  string
}

// locationOptions returns the per-user location and the portable location
// next to the program file.
func locationOptions() []locationOption {
	var opts []locationOption
	if l, err := appdir.LocalLayout(); err == nil {
		o := locationOption{
			layout: l,
			title:  T("location.local.title", "Use StudioLauncher on this PC (recommended)"),
			text: T("location.local.text",
				"The data is kept in the application data folder of your user account. Suitable for the computer you usually stream from."),
			button: T("location.local.use", "Use on this PC"),
			icon:   theme.ComputerIcon(),
		}
		if err := l.Writable(); err != nil {
			o.disabled = Tf("location.notwritable", "The folder cannot be written: {{.Err}}", map[string]any{"Err": err.Error()})
		}
		opts = append(opts, o)
	}
	if l, err := appdir.PortableLayout(); err == nil {
		o := locationOption{
			layout: l,
			title:  T("location.portable.title", "Use StudioLauncher portably"),
			text: T("location.portable.text",
				"The data is kept in the folder StudioLauncherData next to the program file, for example on a USB stick. "+
					"OBS versions, profiles, plugins and settings move with it. Every OBS version needs several hundred megabytes."),
			button: T("location.portable.use", "Use portably"),
			icon:   theme.StorageIcon(),
		}
		if err := l.Writable(); err != nil {
			o.disabled = Tf("location.portable.notwritable",
				"The folder next to the program file cannot be written ({{.Err}}). Copy StudioLauncher to a writable drive, for example a USB stick, and start it there.",
				map[string]any{"Err": err.Error()})
		} else if fs, err := fsutil.FileSystem(filepath.Dir(l.Root)); err == nil && runtime.GOOS == "linux" && (fsutil.NoLinks(fs) || fs == fsutil.FSNTFS) {
			o.warning = Tf("location.portable.linuxfs",
				"This drive uses the file system {{.FS}}. On Linux, OBS versions can only be installed on drives with a Linux file system such as ext4.",
				map[string]any{"FS": fs})
		}
		opts = append(opts, o)
	}
	return opts
}

// locationCards shows the locations side by side. current is the root in
// use (empty on the first start); pick is called with the chosen layout.
func locationCards(current string, pick func(appdir.Layout)) fyne.CanvasObject {
	var cards []fyne.CanvasObject
	for i, o := range locationOptions() {
		status := T("location.status.new", "Will be created.")
		switch {
		case current != "" && appdir.SamePath(current, o.layout.Root):
			status = T("location.status.current", "In use.")
		case o.layout.HasData():
			status = T("location.status.data", "Contains StudioLauncher data.")
		}
		text := widget.NewLabel(o.text)
		text.Wrapping = fyne.TextWrapWord
		path := widget.NewLabel(Tf("location.path", "Folder: {{.Path}}", map[string]any{"Path": o.layout.Root}) + "\n" + status)
		path.Wrapping = fyne.TextWrapBreak
		path.Importance = widget.LowImportance
		items := []fyne.CanvasObject{
			container.NewBorder(nil, nil, widget.NewIcon(o.icon), nil,
				widget.NewLabelWithStyle(o.title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
			text, path,
		}
		for _, msg := range []string{o.disabled, o.warning} {
			if msg == "" {
				continue
			}
			l := widget.NewLabel(msg)
			l.Wrapping = fyne.TextWrapWord
			l.Importance = widget.WarningImportance
			items = append(items, l)
		}
		layout := o.layout
		btn := widget.NewButton(o.button, func() { pick(layout) })
		if i == 0 && current == "" {
			btn.Importance = widget.HighImportance
		}
		if o.disabled != "" || (current != "" && appdir.SamePath(current, o.layout.Root)) {
			btn.Disable()
		}
		items = append(items, container.NewHBox(btn))
		cards = append(cards, widget.NewCard("", "", container.NewVBox(items...)))
	}
	return container.NewVBox(cards...)
}

// firstStartView asks where to keep the data before anything is created.
func (a *App) firstStartView(open Opener) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(T("welcome.title", "Welcome to StudioLauncher"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	text := widget.NewLabel(T("location.first.text",
		"Where should StudioLauncher keep its data? The choice can be changed later with the label next to the name at the top left."))
	text.Wrapping = fyne.TextWrapWord
	var busy bool
	cards := locationCards("", func(l appdir.Layout) {
		if busy {
			return
		}
		busy = true
		svc, backendErr, err := open(l)
		if err != nil {
			busy = false
			a.showError(fmt.Errorf("%s: %w", T("location.failed", "The folder cannot be used"), err))
			return
		}
		slog.Info("data location chosen", "root", l.Root, "portable", l.Portable)
		a.start(svc, backendErr, true)
	})
	content := container.NewVBox(title, text, widget.NewSeparator(), cards)
	return container.NewBorder(
		container.NewVBox(container.NewPadded(widget.NewLabelWithStyle(buildinfo.AppName, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})), widget.NewSeparator()),
		nil, nil, nil,
		container.NewVScroll(newMaxWidth(680, container.NewPadded(content))),
	)
}

// showLocationDialog shows both locations and switches to the other one by
// restarting the launcher with it.
func (a *App) showLocationDialog() {
	current := a.svc.Layout.Root
	text := widget.NewLabel(T("location.dialog.text",
		"StudioLauncher keeps all data in one folder. Switching restarts StudioLauncher with the other folder; the data in both folders stays as it is. "+
			"When a StudioLauncherData folder with data lies next to the program file, it is used at start."))
	text.Wrapping = fyne.TextWrapWord
	var d dialog.Dialog
	cards := locationCards(current, func(l appdir.Layout) {
		d.Hide()
		a.switchLocation(l)
	})
	d = a.customDialog(T("location.title", "Data location"), T("common.close", "Close"), container.NewVBox(text, cards), 640, 600)
	d.Show()
}

// switchLocation restarts the launcher with the data directory l.
func (a *App) switchLocation(l appdir.Layout) {
	if a.running != nil {
		a.showInfo(T("location.title", "Data location"), T("backup.running", "Please close OBS first."))
		return
	}
	msg := Tf("location.switch", "StudioLauncher restarts with the data in\n{{.Path}}", map[string]any{"Path": l.Root})
	if !l.HasData() {
		msg = Tf("location.switch.new", "StudioLauncher restarts with a new, empty data folder in\n{{.Path}}\n\nOBS versions and profiles can then be installed or imported there.", map[string]any{"Path": l.Root})
	}
	a.showQuestion(T("location.title", "Data location"), msg, func(ok bool) {
		if !ok {
			return
		}
		exe, err := appdir.ExecutablePath()
		if err == nil {
			a.saveState()
			err = a.restartWithRoot(exe, l.Root)
		}
		if err != nil {
			a.showError(err)
		}
	}, a.win)
}
