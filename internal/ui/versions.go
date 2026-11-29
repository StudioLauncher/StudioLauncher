package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
)

// updateCandidate returns the newest downloadable version if it is newer
// than every installed one and the hint was not dismissed for it.
func (a *App) updateCandidate() (obsruntime.Available, bool) {
	if len(a.available) == 0 || len(a.installed) == 0 {
		return obsruntime.Available{}, false
	}
	newest, ok := a.svc.Runtimes.Latest(a.st.IncludePrereleases)
	if !ok {
		return obsruntime.Available{}, false
	}
	for _, av := range a.available {
		if (av.Prerelease && !a.st.IncludePrereleases) || av.Unavailable {
			continue
		}
		if newest.Version.Less(av.Version) && av.Version.String() != a.st.DismissedUpdate {
			return av, true
		}
		break
	}
	return obsruntime.Available{}, false
}

// installVersion downloads and installs av with a progress dialog. After a
// successful installation the version becomes the selected one, which
// implements "new version is preselected after an upgrade".
func (a *App) installVersion(av obsruntime.Available, then func(obsruntime.Installed)) {
	pd := newProgressDialog(a.win,
		Tf("install.title", "Installing OBS Studio {{.Version}}", map[string]any{"Version": av.Version.Display()}),
		T("install.starting", "Preparing..."))
	go func() {
		inst, err := a.svc.Runtimes.Install(pd.Context(), av, func(stage string, done, total int64) {
			switch stage {
			case "download":
				pd.Update(byteProgress(T("install.download", "Downloading"), done, total), done, total)
			case "extract":
				pd.Update(T("install.extract", "Unpacking..."), done, total)
			case "flatpak":
				pd.Update(T("install.flatpak", "Installing from Flathub. This can take several minutes on the first installation..."), done, total)
			}
		})
		pd.Close()
		fyne.Do(func() {
			if errors.Is(err, obsruntime.ErrNotOnFlathub) {
				a.showInfo(T("install.failed", "Installation failed"),
					Tf("install.notonflathub", "OBS Studio {{.Version}} is no longer offered on Flathub. Please choose a newer version.", map[string]any{"Version": av.Version.Display()}))
				return
			}
			if err != nil {
				a.showError(fmt.Errorf("%s: %w", T("install.failed", "Installation failed"), err))
				return
			}
			newest := true
			for _, have := range a.installed {
				if !have.Version.Less(inst.Version) {
					newest = false
				}
			}
			a.st.SelectedVersion = inst.Version.String()
			a.saveState()
			if a.view != nil && a.view.pending == inst.Version.String() {
				a.view.pending = ""
			}
			a.reloadInstalled()
			if newest {
				a.followUpdate(inst.Version.String())
			}
			if a.view != nil {
				a.view.refreshVersions()
				a.view.refreshBanners()
			}
			if then != nil {
				then(inst)
			}
		})
	}()
}

// checkForUpdates refreshes the version list on request.
func (a *App) checkForUpdates() {
	pd := newProgressDialog(a.win, T("update.check.title", "Check for updates"), T("update.check.msg", "Loading the list of OBS versions..."))
	go func() {
		a.refreshAvailable(pd.Context())
		pd.Close()
		fyne.Do(func() {
			if _, ok := a.updateCandidate(); !ok {
				a.showInfo(T("update.check.title", "Check for updates"), T("update.none", "The newest OBS Studio version is installed."))
			}
		})
	}()
}

// showCleanupDialog lists installed versions with their last use and size
// and removes the selected ones after a second confirmation.
func (a *App) showCleanupDialog() {
	if len(a.installed) == 0 {
		a.showInfo(T("cleanup.title", "Remove OBS versions"), T("cleanup.none", "No OBS versions are installed."))
		return
	}
	type row struct {
		inst  obsruntime.Installed
		check *widget.Check
		size  *widget.Label
	}
	var rows []*row
	grid := container.NewGridWithColumns(3,
		widget.NewLabelWithStyle(T("cleanup.version", "Version"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle(T("cleanup.lastused", "Last used"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle(T("cleanup.size", "Size"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)
	for _, inst := range a.installed {
		label := inst.Version.Display()
		if inst.Version.String() == a.st.SelectedVersion {
			label += " (" + T("cleanup.selected", "selected") + ")"
		}
		r := &row{inst: inst, check: widget.NewCheck(label, nil), size: widget.NewLabel("...")}
		last := T("cleanup.never", "never")
		if !inst.LastUsed.IsZero() {
			last = inst.LastUsed.Local().Format("2006-01-02 15:04")
		}
		grid.Add(r.check)
		grid.Add(widget.NewLabel(last))
		grid.Add(r.size)
		rows = append(rows, r)
	}
	go func() {
		for _, r := range rows {
			s := fsutil.HumanSize(a.svc.Runtimes.Size(r.inst))
			fyne.Do(func() { r.size.SetText(s) })
		}
	}()

	intro := widget.NewLabel(T("cleanup.intro", "Select the versions to remove. Profiles, scene collections and assets are not affected."))
	intro.Wrapping = fyne.TextWrapWord
	content := container.NewBorder(intro, nil, nil, nil, container.NewVScroll(grid))

	d := dialog.NewCustomConfirm(T("cleanup.title", "Remove OBS versions"), T("cleanup.remove", "Remove selected"), T("common.cancel", "Cancel"), scrollable(content),
		func(ok bool) {
			if !ok {
				return
			}
			var chosen []obsruntime.Installed
			var names, ids []string
			for _, r := range rows {
				if r.check.Checked {
					chosen = append(chosen, r.inst)
					names = append(names, r.inst.Version.Display())
					ids = append(ids, r.inst.Version.String())
				}
			}
			if len(chosen) == 0 {
				return
			}
			msg := Tf("cleanup.confirm.msg", "The following OBS versions will be deleted permanently: {{.List}}. This cannot be undone. Versions can be downloaded again later.",
				map[string]any{"List": strings.Join(names, ", ")})
			if pinned := a.profilesPinnedTo(ids); len(pinned) > 0 {
				msg += "\n\n" + Tf("cleanup.confirm.pinned", "These launch profiles start one of these versions: {{.Profiles}}. Starting them downloads the version again.",
					map[string]any{"Profiles": strings.Join(pinned, ", ")})
			}
			confirm := a.newQuestion(T("cleanup.confirm.title", "Delete permanently?"), msg,
				func(yes bool) {
					if yes {
						a.removeVersions(chosen)
					}
				}, a.win)
			confirm.SetConfirmText(T("cleanup.delete", "Delete"))
			confirm.SetConfirmImportance(widget.DangerImportance)
			confirm.Show()
		}, a.win)
	a.fit(d, 560, 420)
	d.Show()
}

// followUpdate makes the launch profiles that are not pinned to an OBS
// version start the newly installed version v, which is newer than all
// versions installed before.
func (a *App) followUpdate(v string) {
	changed := false
	for i := range a.profiles {
		if a.profiles[i].OBSVersion == "" && a.profiles[i].StartOBSVersion != v {
			a.profiles[i].StartOBSVersion = v
			changed = true
		}
	}
	if changed {
		a.saveProfiles()
	}
	if a.view != nil {
		a.view.syncedFor = ""
	}
}

// profilesPinnedTo returns the names of the launch profiles in the current
// space that are pinned to one of versions.
func (a *App) profilesPinnedTo(versions []string) []string {
	var out []string
	for _, p := range a.profiles {
		for _, v := range versions {
			if p.OBSVersion == v {
				out = append(out, p.Name)
				break
			}
		}
	}
	return out
}

func (a *App) removeVersions(list []obsruntime.Installed) {
	pd := newProgressDialog(a.win, T("cleanup.title", "Remove OBS versions"), T("cleanup.running", "Removing..."))
	go func() {
		var errs []string
		for _, inst := range list {
			if err := a.svc.Runtimes.Remove(context.Background(), inst.Version.String()); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", inst.Version.Display(), err))
			}
		}
		pd.Close()
		fyne.Do(func() {
			a.reloadInstalled()
			a.saveState()
			if len(errs) > 0 {
				a.showError(fmt.Errorf("%s", strings.Join(errs, "\n")))
			}
			a.showAppropriateView()
		})
	}()
}
