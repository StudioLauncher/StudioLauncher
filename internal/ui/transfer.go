package ui

import (
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/bundle"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// showTransferDialog offers export and import of launch profiles.
func (a *App) showTransferDialog() {
	var d *dialog.CustomDialog
	exportBtn := widget.NewButtonWithIcon(T("transfer.export", "Export profile..."), theme.UploadIcon(), func() {
		d.Hide()
		a.startExport(nil)
	})
	importBtn := widget.NewButtonWithIcon(T("transfer.import", "Import profile..."), theme.DownloadIcon(), func() {
		d.Hide()
		a.chooseImportFile(a.space, nil, nil)
	})
	text := widget.NewLabel(T("transfer.text",
		"An export contains the OBS profile, the scene collections, the assets folder and the list of plugins of the selected launch profile. "+
			"It can be imported on another computer or used in guest mode."))
	text.Wrapping = fyne.TextWrapWord
	backupBtn := widget.NewButtonWithIcon(T("transfer.backup", "Create full backup..."), theme.DocumentSaveIcon(), func() {
		d.Hide()
		a.showBackupDialog()
	})
	restoreBtn := widget.NewButtonWithIcon(T("transfer.restore", "Restore backup..."), theme.HistoryIcon(), func() {
		d.Hide()
		a.chooseRestoreFile()
	})
	backupText := widget.NewLabel(T("transfer.backup.text",
		"A full backup contains everything: all launch profiles, OBS profiles, scene collections, assets and settings, for example to move to a new computer."))
	backupText.Wrapping = fyne.TextWrapWord
	sysBtn := widget.NewButtonWithIcon(T("transfer.system", "Take over installed OBS..."), theme.ComputerIcon(), func() {
		d.Hide()
		a.showSystemImport()
	})
	sysText := widget.NewLabel(T("transfer.system.text",
		"Takes over profiles, scene collections and plugins of an OBS Studio installed the regular way on this computer, on request also its media."))
	sysText.Wrapping = fyne.TextWrapWord
	content := container.NewVBox(
		widget.NewLabelWithStyle(T("transfer.system.title", "Installed OBS"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		sysText, container.NewGridWithColumns(2, sysBtn),
		widget.NewSeparator(),
		widget.NewLabelWithStyle(T("transfer.profile", "Launch profile"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		text, container.NewGridWithColumns(2, exportBtn, importBtn),
		widget.NewSeparator(),
		widget.NewLabelWithStyle(T("transfer.full", "Full backup"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		backupText, container.NewGridWithColumns(2, backupBtn, restoreBtn),
	)
	d = dialog.NewCustom(T("transfer.title", "Import / Export"), T("common.close", "Close"), scrollable(content), a.win)
	a.fit(d, 580, 520)
	d.Show()
}

// startExport asks for the export options. done is called after a
// successful export (used by the guest clean-up flow).
func (a *App) startExport(done func()) {
	prof, ok := a.currentProfile()
	if !ok {
		a.showInfo(T("transfer.title", "Import / Export"), T("export.noprofile", "Select a launch profile first."))
		return
	}
	var names []string
	if cs, err := a.space.OBS().SceneCollections(); err == nil {
		for _, c := range cs {
			if c.Name != prof.SceneCollection {
				names = append(names, c.Name)
			}
		}
	}
	extra := widget.NewCheckGroup(names, nil)
	modeSecure := T("export.mode.secure", "Encrypted (recommended)")
	modePlain := T("export.mode.plain", "Unencrypted")
	mode := widget.NewRadioGroup([]string{modeSecure, modePlain}, nil)
	mode.SetSelected(modeSecure)
	help := widget.NewLabel(T("export.mode.help",
		"Encrypted exports can only be opened with the key that is shown as QR code in the next step. "+
			"The profile can contain stream keys and passwords."))
	help.Wrapping = fyne.TextWrapWord

	items := []fyne.CanvasObject{
		widget.NewLabel(Tf("export.included", "Included: OBS profile \"{{.Profile}}\", scene collection \"{{.Collection}}\", assets and plugin list.",
			map[string]any{"Profile": prof.OBSProfile, "Collection": prof.SceneCollection})),
	}
	if len(names) > 0 {
		items = append(items, widget.NewLabel(T("export.extra", "Additional scene collections:")), extra)
	}
	skipExternal, skipRow := wrappedCheck(T("export.skipexternal", "Leave out media outside the assets folder"), nil)
	skipHelp := widget.NewLabel(T("export.skipexternal.help",
		"Keeps the file small. The paths stay as they are; on the other computer the media must be in the same place, or their folder is registered there as media folder and set to its new place."))
	items = append(items, widget.NewSeparator(), skipRow, skipHelp)
	if folders := a.space.Meta.MediaFolders; len(folders) > 0 {
		items = append(items, widget.NewLabel(Tf("export.mediafolders", "Media from the media folders are not included: {{.List}}",
			map[string]any{"List": strings.Join(folders, ", ")})))
	}
	items = append(items, widget.NewSeparator(), mode, help)
	for _, o := range items {
		if l, ok := o.(*widget.Label); ok {
			l.Wrapping = fyne.TextWrapWord
		}
	}
	content := container.NewVScroll(container.NewVBox(items...))
	d := dialog.NewCustomConfirm(T("export.title", "Export profile"), T("common.next", "Next"), T("common.cancel", "Cancel"), scrollable(content),
		func(ok bool) {
			if !ok {
				return
			}
			opts := bundle.ExportOptions{
				Space: a.space, Profile: prof, Collections: extra.Selected,
				OBSVersion: a.st.SelectedVersion, AppVersion: buildinfo.Version,
				SkipExternal: skipExternal.Checked,
			}
			if mode.Selected == modePlain {
				w := a.newQuestion(T("export.plain.title", "Export without encryption?"),
					T("export.plain.msg", "Anyone who gets hold of the file can read its content, including stream keys and passwords stored in the OBS profile. Continue only if the file stays in a safe place."),
					func(yes bool) {
						if yes {
							a.chooseExportFile(opts, done)
						}
					}, a.win)
				w.SetConfirmText(T("export.plain.confirm", "Export unencrypted"))
				w.SetConfirmImportance(widget.WarningImportance)
				w.Show()
				return
			}
			key, err := bundle.NewKey()
			if err != nil {
				a.showError(err)
				return
			}
			opts.Key = &key
			a.chooseExportFile(opts, done)
		}, a.win)
	a.fit(d, 560, 460)
	d.Show()
}

func (a *App) chooseExportFile(opts bundle.ExportOptions, done func()) {
	fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil {
			a.showError(err)
			return
		}
		if w == nil {
			return // cancelled
		}
		uri := w.URI()
		abort := func() {
			_ = w.Close()
			_ = storage.Delete(uri)
		}
		if opts.Key == nil {
			a.runExport(w, opts, done)
			return
		}
		a.showKeyDialog(*opts.Key, uri.Name(), func(confirmed bool) {
			if !confirmed {
				abort()
				return
			}
			a.runExport(w, opts, done)
		})
	}, a.win)
	fd.SetFileName(obsconfig.SanitizeFileName(opts.Profile.Name) + bundle.Extension)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{bundle.Extension}))
	a.fit(fd, 760, 520)
	fd.Show()
}

// showKeyDialog displays the export key as QR code and text. The export
// only proceeds after the user confirms that the key has been stored.
func (a *App) showKeyDialog(key bundle.Key, fileName string, cb func(bool)) {
	png, err := qrcode.Encode(bundle.QRPayload(key, fileName), qrcode.Medium, 512)
	if err != nil {
		a.showError(err)
		cb(false)
		return
	}
	img := canvas.NewImageFromResource(fyne.NewStaticResource("export-key.png", png))
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(240, 240))

	keyText := widget.NewLabelWithStyle(key.String(), fyne.TextAlignCenter, fyne.TextStyle{Monospace: true, Bold: true})
	help := widget.NewLabel(T("key.help",
		"Scan the QR code with your phone's camera and save the text it shows, for example in a note or a password manager. "+
			"Without this key the file cannot be opened - not even by the StudioLauncher project. The key is not stored on this computer."))
	help.Wrapping = fyne.TextWrapWord

	var d *dialog.CustomDialog
	okBtn := widget.NewButtonWithIcon(T("key.export", "Export"), theme.ConfirmIcon(), func() { d.Hide(); cb(true) })
	okBtn.Importance = widget.HighImportance
	okBtn.Disable()
	stored := widget.NewCheck(T("key.stored", "I have saved the key on my phone"), func(on bool) {
		if on {
			okBtn.Enable()
		} else {
			okBtn.Disable()
		}
	})
	cancelBtn := widget.NewButtonWithIcon(T("common.cancel", "Cancel"), theme.CancelIcon(), func() { d.Hide(); cb(false) })

	content := container.NewVBox(container.NewCenter(img), keyText, help, stored)
	d = dialog.NewCustomWithoutButtons(T("key.title", "Export key"), scrollable(content), a.win)
	d.SetButtons([]fyne.CanvasObject{cancelBtn, okBtn})
	a.fit(d, 520, 560)
	d.Show()
}

func (a *App) runExport(w fyne.URIWriteCloser, opts bundle.ExportOptions, done func()) {
	pd := newProgressDialog(a.win, T("export.title", "Export profile"), T("export.running", "Writing the export file..."))
	go func() {
		sum, err := bundle.Export(w, opts)
		closeErr := w.Close()
		pd.Close()
		fyne.Do(func() {
			if err = errors.Join(err, closeErr); err != nil {
				_ = storage.Delete(w.URI())
				a.showError(err)
				return
			}
			msg := Tf("export.done", "The profile was exported to {{.File}}.", map[string]any{"File": w.URI().Name()})
			msg += leftOutText(sum.MediaFolders, sum.Skipped)
			if len(sum.Missing) > 0 {
				msg += "\n\n" + T("export.missing", "These media files were referenced but not found and are not part of the export:") +
					"\n" + strings.Join(sum.Missing, "\n")
			}
			a.showText(T("export.title", "Export profile"), msg, a.win)
			if done != nil {
				done()
			}
		})
	}()
}

// chooseImportFile lets the user pick a bundle and imports it into target.
// done receives the result with the created launch profile; cancelled is called when the
// user aborts or the import fails. Both callbacks are optional.
func (a *App) chooseImportFile(target space.Space, done func(bundle.ImportResult), cancelled func()) {
	flow := importFlow{target: target, done: done, cancelled: cancelled}
	fd := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil {
			a.showError(err)
			flow.cancel()
			return
		}
		if r == nil {
			flow.cancel()
			return
		}
		flow.path = r.URI().Path()
		_ = r.Close()
		a.importFile(flow)
	}, a.win)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{bundle.Extension}))
	a.fit(fd, 760, 520)
	fd.Show()
}

// importFlow carries the state of one import through its dialogs.
type importFlow struct {
	path      string
	target    space.Space
	done      func(bundle.ImportResult)
	cancelled func()
}

func (f importFlow) cancel() {
	if f.cancelled != nil {
		f.cancelled()
	}
}

func (a *App) importFile(flow importFlow) {
	encrypted, err := bundle.Probe(flow.path)
	if err != nil {
		a.showError(err)
		flow.cancel()
		return
	}
	if !encrypted {
		a.runImport(flow, nil)
		return
	}
	a.askKey(func(k bundle.Key) { a.runImport(flow, &k) }, flow.cancel)
}

// askKey asks for an export key and validates its format and checksum
// before returning it.
func (a *App) askKey(cb func(bundle.Key), cancelled func()) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX")
	entry.TextStyle = fyne.TextStyle{Monospace: true}
	status := widget.NewLabel("")
	status.Importance = widget.DangerImportance
	help := widget.NewLabel(T("key.enter.help", "Enter the key that was shown as QR code when the file was exported. Upper and lower case and the dashes do not matter."))
	help.Wrapping = fyne.TextWrapWord

	var d *dialog.CustomDialog
	submit := func() {
		k, err := bundle.ParseKey(entry.Text)
		switch {
		case errors.Is(err, bundle.ErrKeyChecksum):
			status.SetText(T("key.enter.typo", "The key contains a typing error. Please check it."))
			return
		case err != nil:
			status.SetText(T("key.enter.format", "A key has 28 characters (letters A-Z and digits 2-7)."))
			return
		}
		d.Hide()
		cb(k)
	}
	entry.OnSubmitted = func(string) { submit() }
	okBtn := widget.NewButtonWithIcon(T("key.enter.ok", "Open"), theme.ConfirmIcon(), submit)
	okBtn.Importance = widget.HighImportance
	cancelBtn := widget.NewButtonWithIcon(T("common.cancel", "Cancel"), theme.CancelIcon(), func() {
		d.Hide()
		if cancelled != nil {
			cancelled()
		}
	})
	d = dialog.NewCustomWithoutButtons(T("key.enter.title", "Enter key"), scrollable(container.NewVBox(help, entry, status)), a.win)
	d.SetButtons([]fyne.CanvasObject{cancelBtn, okBtn})
	a.fit(d, 520, 240)
	d.Show()
	a.win.Canvas().Focus(entry)
}

func (a *App) runImport(flow importFlow, key *bundle.Key) {
	pd := newProgressDialog(a.win, T("import.title", "Import profile"), T("import.running", "Importing..."))
	go func() {
		res, err := bundle.Import(flow.path, key, flow.target)
		pd.Close()
		fyne.Do(func() {
			if errors.Is(err, bundle.ErrWrongKey) {
				a.showQuestion(T("import.title", "Import profile"),
					T("import.wrongkey", "The key does not belong to this file. Try again?"),
					func(again bool) {
						if again {
							a.askKey(func(k bundle.Key) { a.runImport(flow, &k) }, flow.cancel)
						} else {
							flow.cancel()
						}
					}, a.win)
				return
			}
			if err != nil {
				a.showError(fmt.Errorf("%s: %w", T("import.failed", "Import failed"), err))
				flow.cancel()
				return
			}
			if flow.target.ID == a.space.ID {
				// The import may have registered media folders.
				if sp, err := a.svc.Spaces.Open(a.space.ID); err == nil {
					a.space = sp
				}
				a.selected = res.Profile.ID
				a.reloadProfiles()
				a.view.refreshAll()
			}
			if note := importMediaText(res); note != "" {
				a.showText(T("import.title", "Import profile"), note, a.win)
			}
			if res.Renamed {
				a.showInfo(T("import.title", "Import profile"), T("import.renamed", "Some names already existed. The imported OBS profile or scene collection was renamed with the suffix \"(Import)\"."))
			}
			if flow.done != nil {
				flow.done(res)
			}
		})
	}()
}

// leftOutText describes media an export or backup refers to without
// containing them.
func leftOutText(folders []string, skipped int) string {
	var out string
	if len(folders) > 0 {
		out += "\n\n" + T("export.done.mediafolders", "Media from these media folders are not included; on the other computer, register the folders as media folders and set them to their place:") +
			"\n" + strings.Join(folders, "\n")
	}
	if skipped > 0 {
		out += "\n\n" + Tf("export.done.skipped", "{{.N}} media outside the assets folder were left out as requested.", map[string]any{"N": skipped})
	}
	return out
}

// importMediaText describes media of an imported profile that are not on
// this computer, or is empty.
func importMediaText(res bundle.ImportResult) string {
	var parts []string
	if len(res.MissingFolders) > 0 {
		parts = append(parts, T("import.mediafolders", "The profile uses media folders that do not exist on this computer. Set them to their place under Media folders in the assets section:")+
			"\n"+strings.Join(res.MissingFolders, "\n"))
	}
	if n := len(res.Missing); n > 0 {
		list := res.Missing
		if n > 10 {
			list = append(append([]string(nil), list[:10]...), "...")
		}
		parts = append(parts, Tf("import.missing", "{{.N}} media used by the scenes are not on this computer:", map[string]any{"N": n})+
			"\n"+strings.Join(list, "\n"))
	}
	return strings.Join(parts, "\n\n")
}
