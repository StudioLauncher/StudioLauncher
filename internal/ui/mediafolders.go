package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/launch"
)

// refreshMediaWarning names registered media folders that do not exist on
// this computer, for example after an import or a restore on another
// computer.
func (v *mainView) refreshMediaWarning() {
	missing := launch.MissingMediaFolders(v.a.space)
	if len(missing) == 0 {
		v.mediaWarning.Hide()
		return
	}
	v.mediaWarning.SetText(Tf("mediafolders.missing.short", "Media folders not found: {{.List}}. Set them to their place under Media folders.",
		map[string]any{"List": strings.Join(missing, ", ")}))
	v.mediaWarning.Wrapping = fyne.TextWrapWord
	v.mediaWarning.Show()
}

// showMediaFolders manages the media folders of the space: folders with
// large media collections that stay where they are (see package launch).
func (a *App) showMediaFolders() {
	if a.running != nil {
		a.showInfo(T("mediafolders.title", "Media folders"), T("backup.running", "Please close OBS first."))
		return
	}
	help := widget.NewLabel(T("mediafolders.help",
		"Media in these folders stay where they are: they are not copied into the assets folder and not packed into exports and full backups. "+
			"If a folder is somewhere else on another computer, choose its new place with Change; StudioLauncher then adjusts the paths in all scene collections."))
	help.Wrapping = fyne.TextWrapWord
	list := container.NewVBox()
	var d dialog.Dialog

	var fill func()
	fill = func() {
		list.Objects = nil
		folders := a.space.Meta.MediaFolders
		if len(folders) == 0 {
			list.Add(widget.NewLabel(T("mediafolders.none", "No media folders yet.")))
		}
		missing := map[string]bool{}
		for _, f := range launch.MissingMediaFolders(a.space) {
			missing[f] = true
		}
		for _, f := range folders {
			label := widget.NewLabel(f)
			label.Wrapping = fyne.TextWrapBreak
			status := widget.NewLabel(T("mediafolders.found", "found"))
			status.Importance = widget.SuccessImportance
			if missing[f] {
				status.SetText(T("mediafolders.notfound", "not found on this computer"))
				status.Importance = widget.WarningImportance
			}
			change := widget.NewButtonWithIcon(T("mediafolders.change", "Change..."), theme.FolderOpenIcon(), func() {
				a.chooseFolder(func(dir string) { a.relocateMediaFolder(f, dir, fill) })
			})
			remove := widget.NewButtonWithIcon(T("mediafolders.remove", "Remove"), theme.DeleteIcon(), func() {
				a.showQuestion(T("mediafolders.title", "Media folders"),
					Tf("mediafolders.remove.confirm", "Remove {{.Folder}} from the media folders? The media and the paths in the scenes stay unchanged; exports and backups include the media again.",
						map[string]any{"Folder": f}),
					func(ok bool) {
						if !ok {
							return
						}
						if err := a.svc.RemoveMediaFolder(&a.space, f); err != nil {
							a.showError(err)
						}
						fill()
					}, a.win)
			})
			list.Add(container.NewVBox(label, container.NewHBox(status, layout.NewSpacer(), change, remove), widget.NewSeparator()))
		}
		list.Refresh()
		if a.view != nil {
			a.view.refreshMediaWarning()
		}
	}
	add := widget.NewButtonWithIcon(T("mediafolders.add", "Add folder..."), theme.ContentAddIcon(), func() {
		a.chooseFolder(func(dir string) {
			if err := a.svc.AddMediaFolder(&a.space, dir); err != nil {
				a.showError(mediaFolderError(err))
			}
			fill()
		})
	})
	fill()
	content := container.NewBorder(container.NewVBox(help, widget.NewSeparator()), container.NewHBox(add), nil, nil, container.NewVScroll(list))
	d = dialog.NewCustom(T("mediafolders.title", "Media folders"), T("common.close", "Close"), content, a.win)
	a.fit(d, 640, 480)
	d.Show()
}

// relocateMediaFolder points the paths below oldDir to newDir.
func (a *App) relocateMediaFolder(oldDir, newDir string, done func()) {
	if filepath.Clean(oldDir) == filepath.Clean(newDir) {
		return
	}
	pd := newBlockingProgressDialog(a.win, T("mediafolders.title", "Media folders"), T("mediafolders.updating", "Adjusting the paths in the scene collections..."))
	go func() {
		n, err := a.svc.RelocateMediaFolder(&a.space, oldDir, newDir)
		pd.Close()
		fyne.Do(func() {
			done()
			if err != nil {
				a.showError(mediaFolderError(err))
				return
			}
			a.showInfo(T("mediafolders.title", "Media folders"), Tf("mediafolders.updated", "{{.N}} paths now point to {{.Folder}}.",
				map[string]any{"N": n, "Folder": newDir}))
		})
	}()
}

// chooseFolder lets the user pick a folder.
func (a *App) chooseFolder(cb func(string)) {
	fd := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
		if err != nil {
			a.showError(err)
			return
		}
		if u == nil {
			return
		}
		cb(u.Path())
	}, a.win)
	a.fit(fd, 760, 520)
	fd.Show()
}

func mediaFolderError(err error) error {
	switch {
	case errors.Is(err, launch.ErrMediaFolderInvalid):
		return errors.New(T("mediafolders.err.invalid", "The folder does not exist."))
	case errors.Is(err, launch.ErrMediaFolderAssets):
		return errors.New(T("mediafolders.err.assets", "The folder is the assets folder, lies inside it or contains it. Media in the assets folder are handled automatically."))
	case errors.Is(err, launch.ErrMediaFolderNested):
		return errors.New(T("mediafolders.err.nested", "The folder is a media folder already or lies inside one."))
	}
	return fmt.Errorf("%s: %w", T("mediafolders.err", "The media folder could not be changed"), err)
}
