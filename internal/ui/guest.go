package ui

import (
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/bundle"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// Guest mode
//
// A guest works in a temporary space that is separate from the owner's
// space. The guest either imports an exported profile (file plus key from
// their phone) or starts with an empty profile. When OBS is closed, or when
// the guest leaves guest mode, the launcher offers to export and/or delete
// the guest space so that no OBS data of the guest remains on the computer.

func (a *App) showGuestDialog() {
	var d *dialog.CustomDialog
	text := widget.NewLabel(T("guest.text",
		"Guest mode lets visitors use their own OBS profiles on this computer. "+
			"Their data is kept separate from yours and can be removed completely afterwards."))
	text.Wrapping = fyne.TextWrapWord
	importBtn := widget.NewButtonWithIcon(T("guest.import", "Import my profile..."), theme.DownloadIcon(), func() {
		d.Hide()
		a.startGuest(true)
	})
	importBtn.Importance = widget.HighImportance
	emptyBtn := widget.NewButtonWithIcon(T("guest.empty", "Start with an empty profile"), theme.ContentAddIcon(), func() {
		d.Hide()
		a.startGuest(false)
	})
	d = dialog.NewCustom(T("guest.title", "Guest mode"), T("common.cancel", "Cancel"),
		scrollable(container.NewVBox(text, importBtn, emptyBtn)), a.win)
	a.fit(d, 500, 240)
	d.Show()
}

func (a *App) startGuest(withImport bool) {
	g, err := a.svc.Spaces.NewGuest(T("guest.label", "Guest"))
	if err != nil {
		a.showError(err)
		return
	}
	enter := func() {
		a.space = g
		a.selected = ""
		a.reloadProfiles()
		a.ensureDefaultProfile()
		a.view.refreshAll()
	}
	if !withImport {
		enter()
		return
	}
	a.chooseImportFile(g, func(res bundle.ImportResult) {
		enter()
		a.selected = res.Profile.ID
		a.view.refreshAll()
	}, func() {
		// Nothing was imported; do not leave an empty guest space behind.
		_ = a.svc.Spaces.Remove(g)
	})
}

// offerGuestCleanup asks what to do with the guest's data. final is set
// when the guest explicitly ends guest mode; otherwise the dialog follows
// the end of an OBS session and also offers to keep working.
func (a *App) offerGuestCleanup(final bool) {
	if !a.space.IsGuest() {
		return
	}
	guest := a.space
	var d *dialog.CustomDialog
	text := widget.NewLabel(T("guest.cleanup.text",
		"Do you want to remove your OBS profiles, scene collections and media from this computer? "+
			"Export them first if you want to keep changes made today."))
	text.Wrapping = fyne.TextWrapWord

	removeBtn := widget.NewButtonWithIcon(T("guest.cleanup.remove", "Remove my data"), theme.DeleteIcon(), func() {
		d.Hide()
		a.removeGuest(guest)
	})
	removeBtn.Importance = widget.DangerImportance
	exportBtn := widget.NewButtonWithIcon(T("guest.cleanup.export", "Export, then remove"), theme.UploadIcon(), func() {
		d.Hide()
		a.startExport(func() { a.removeGuest(guest) })
	})
	keepLabel := T("guest.cleanup.continue", "Continue in guest mode")
	if final {
		keepLabel = T("guest.cleanup.keep", "Keep data and leave guest mode")
	}
	keepBtn := widget.NewButton(keepLabel, func() {
		d.Hide()
		if final {
			a.leaveGuest()
		}
	})
	title := T("guest.cleanup.title", "Guest session finished")
	if final {
		title = T("guest.end", "End guest mode")
	}
	d = dialog.NewCustomWithoutButtons(title, scrollable(container.NewVBox(text, exportBtn, removeBtn, keepBtn)), a.win)
	a.fit(d, 500, 260)
	d.Show()
}

func (a *App) removeGuest(g space.Space) {
	a.leaveGuest()
	if err := a.svc.Spaces.Remove(g); err != nil {
		a.showError(fmt.Errorf("%s: %w", T("guest.cleanup.failed", "The guest data could not be removed completely"), err))
		return
	}
	slog.Info("guest space removed", "id", g.ID)
	a.showInfo(T("guest.title", "Guest mode"), T("guest.cleanup.done", "The guest data was removed from this computer."))
}

// leaveGuest switches back to the owner's space.
func (a *App) leaveGuest() {
	sp, err := a.svc.Spaces.Default()
	if err != nil {
		a.showError(err)
		return
	}
	a.space = sp
	a.selected = ""
	a.reloadProfiles()
	a.view.refreshAll()
}

// offerStaleGuestCleanup handles guest spaces left behind by a session that
// ended without clean-up (crash, power loss, closed via task manager).
func (a *App) offerStaleGuestCleanup() {
	guests, err := a.svc.Spaces.Guests()
	if err != nil || len(guests) == 0 {
		return
	}
	d := a.newQuestion(T("guest.stale.title", "Guest data found"),
		Tf("guest.stale.msg", "Data of {{.Count}} earlier guest session(s) is still stored on this computer. Remove it now?", map[string]any{"Count": len(guests)}),
		func(ok bool) {
			if !ok {
				return
			}
			for _, g := range guests {
				if err := a.svc.Spaces.Remove(g); err != nil {
					a.showError(err)
				}
			}
		}, a.win)
	d.SetConfirmText(T("guest.stale.remove", "Remove"))
	d.SetConfirmImportance(widget.DangerImportance)
	d.Show()
}
