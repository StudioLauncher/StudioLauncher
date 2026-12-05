package ui

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/backup"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// minPasswordLength is the shortest accepted backup password.
const minPasswordLength = 8

// showBackupDialog asks for the options of a full backup.
func (a *App) showBackupDialog() {
	if a.running != nil {
		a.showInfo(T("backup.title", "Full backup"), T("backup.running", "Please close OBS first."))
		return
	}
	text := widget.NewLabel(T("backup.text",
		"A full backup contains all launch profiles, OBS profiles, scene collections, assets and launcher settings, for example to move to a new computer. "+
			"Media outside the assets folder that scenes use are included as well, except those in media folders."))
	text.Wrapping = fyne.TextWrapWord

	modeSecure := T("backup.mode.secure", "Protect with a password (recommended)")
	modePlain := T("backup.mode.plain", "Without password and encryption")
	pw := widget.NewPasswordEntry()
	pw.SetPlaceHolder(T("backup.password", "Password"))
	pw2 := widget.NewPasswordEntry()
	pw2.SetPlaceHolder(T("backup.password.repeat", "Repeat password"))
	pwBox := container.NewVBox(pw, pw2)
	mode := widget.NewRadioGroup([]string{modeSecure, modePlain}, func(s string) {
		if s == modePlain {
			pwBox.Hide()
		} else {
			pwBox.Show()
		}
	})
	mode.Required = true
	mode.SetSelected(modeSecure)
	pwHelp := widget.NewLabel(T("backup.password.help", "The password cannot be recovered. Without it the backup cannot be restored. The backup can contain stream keys and passwords."))
	pwHelp.Wrapping = fyne.TextWrapWord

	sfx := widget.NewCheck(T("backup.sfx", "Self-extracting: the backup file contains StudioLauncher and restores itself when started"), nil)
	sfx.SetChecked(true)
	skipExternal, skipRow := wrappedCheck(T("export.skipexternal", "Leave out media outside the assets folder"), nil)
	items := []fyne.CanvasObject{text, widget.NewSeparator(), mode, pwBox, pwHelp, widget.NewSeparator(), sfx, skipRow}
	withOBS := widget.NewCheck(T("backup.obs", "Include OBS versions and plugins"), nil)
	if a.svc.BackupCanIncludeOBS() {
		obsHelp := widget.NewLabel(T("backup.obs.help", "Makes the backup several hundred megabytes larger per OBS version. Without them, the OBS versions are downloaded again when restoring."))
		obsHelp.Wrapping = fyne.TextWrapWord
		items = append(items, withOBS, obsHelp)
	} else {
		obsHelp := widget.NewLabel(T("backup.obs.flatpak", "OBS versions are downloaded again from Flathub when restoring."))
		obsHelp.Wrapping = fyne.TextWrapWord
		items = append(items, obsHelp)
	}
	for _, o := range items {
		if l, ok := o.(*widget.Label); ok {
			l.Wrapping = fyne.TextWrapWord
		}
	}

	confirm := func(ok bool) {
		if !ok {
			return
		}
		req := launch.BackupRequest{IncludeOBS: withOBS.Checked, SkipExternal: skipExternal.Checked}
		if sfx.Checked {
			exe, err := appdir.ExecutablePath()
			if err != nil {
				a.showError(err)
				return
			}
			req.Launcher = exe
		}
		if mode.Selected == modePlain {
			w := a.newQuestion(T("backup.plain.title", "Back up without encryption?"),
				T("backup.plain.msg", "Anyone who gets hold of the file can read its content, including stream keys and passwords stored in the OBS profiles. Continue only if the file stays in a safe place."),
				func(yes bool) {
					if yes {
						a.chooseBackupFile(req)
					}
				}, a.win)
			w.SetConfirmText(T("backup.plain.confirm", "Back up unencrypted"))
			w.SetConfirmImportance(widget.WarningImportance)
			w.Show()
			return
		}
		switch {
		case len([]rune(pw.Text)) < minPasswordLength:
			a.showInfo(T("backup.title", "Full backup"), Tf("backup.password.short", "The password needs at least {{.N}} characters.", map[string]any{"N": minPasswordLength}))
			return
		case pw.Text != pw2.Text:
			a.showInfo(T("backup.title", "Full backup"), T("backup.password.mismatch", "The passwords do not match."))
			return
		}
		req.Password = pw.Text
		a.chooseBackupFile(req)
	}
	d := dialog.NewCustomConfirm(T("backup.title", "Full backup"), T("common.next", "Next"), T("common.cancel", "Cancel"),
		container.NewVScroll(container.NewVBox(items...)), confirm, a.win)
	a.fit(d, 600, 560)
	d.Show()
}

// backupFileName proposes a file name: an executable for self-extracting
// backups, .slbackup otherwise.
func backupFileName(sfx bool) string {
	base := T("backup.filename", "StudioLauncher-Backup") + "-" + time.Now().Format("2006-01-02")
	switch {
	case !sfx:
		return base + backup.Extension
	case runtime.GOOS == "windows":
		return base + ".exe"
	default:
		return base + ".run"
	}
}

func (a *App) chooseBackupFile(req launch.BackupRequest) {
	fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil {
			a.showError(err)
			return
		}
		if w == nil {
			return
		}
		// The backup is written by path, so that it can be renamed into
		// place when complete.
		path := w.URI().Path()
		_ = w.Close()
		req.Destination = path
		a.runBackup(req)
	}, a.win)
	fd.SetFileName(backupFileName(req.Launcher != ""))
	a.fit(fd, 760, 520)
	fd.Show()
}

func (a *App) runBackup(req launch.BackupRequest) {
	a.saveState()
	pd := newProgressDialog(a.win, T("backup.title", "Full backup"), T("backup.writing", "Writing the backup..."))
	req.Context = pd.Context()
	req.Progress = func(done, total int64) {
		pd.Update(byteProgress(T("backup.writing.short", "Backing up"), done, total), done, total)
	}
	go func() {
		sum, err := a.svc.CreateBackup(req)
		pd.Close()
		fyne.Do(func() {
			if err != nil {
				_ = os.Remove(req.Destination)
				a.showError(fmt.Errorf("%s: %w", T("backup.failed", "Backup failed"), err))
				return
			}
			msg := Tf("backup.done", "The backup was written to\n{{.File}}\n({{.Size}}, {{.Profiles}} launch profiles, {{.Collections}} scene collections).",
				map[string]any{"File": req.Destination, "Size": fsutil.HumanSize(sum.Size), "Profiles": sum.Manifest.Profiles, "Collections": sum.Manifest.Collections})
			if req.Launcher != "" {
				msg += "\n\n" + T("backup.done.sfx", "On the new computer, start the file to restore the backup.")
			}
			msg += leftOutText(a.space.Meta.MediaFolders, sum.Skipped)
			if len(sum.Missing) > 0 {
				msg += "\n\n" + T("export.missing", "These media files were referenced but not found and are not part of the export:") +
					"\n" + strings.Join(sum.Missing, "\n")
			}
			a.showText(T("backup.title", "Full backup"), msg, a.win)
		})
	}()
}

// chooseRestoreFile restores a backup from within the running launcher.
func (a *App) chooseRestoreFile() {
	if a.running != nil {
		a.showInfo(T("restore.title", "Restore backup"), T("backup.running", "Please close OBS first."))
		return
	}
	fd := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil {
			a.showError(err)
			return
		}
		if r == nil {
			return
		}
		path := r.URI().Path()
		_ = r.Close()
		a.openBackup(path, func(arc *backup.Archive) {
			a.confirmRestore(arc, nil, func(includeOBS bool, downloads []string) {
				a.runRestore(arc, includeOBS, downloads, nil, func() {
					exe, err := appdir.ExecutablePath()
					if err == nil {
						err = a.restartWith(exe)
					}
					if err != nil {
						a.showError(err)
					}
				})
			})
		})
	}, a.win)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{backup.Extension, ".exe", ".run"}))
	a.fit(fd, 760, 520)
	fd.Show()
}

// openBackup checks the file and asks for the password if needed.
func (a *App) openBackup(path string, opened func(*backup.Archive)) {
	info, err := backup.Inspect(path)
	if err != nil {
		a.showError(restoreError(err))
		return
	}
	open := func(password string, retry func()) {
		pd := newProgressDialog(a.win, T("restore.title", "Restore backup"), T("restore.checking", "Checking and opening the backup..."))
		go func() {
			arc, err := backup.Open(path, password, a.svc.Layout.Downloads())
			pd.Close()
			fyne.Do(func() {
				switch {
				case errors.Is(err, backup.ErrWrongPassword) && retry != nil:
					a.showQuestion(T("restore.title", "Restore backup"), T("restore.wrongpassword", "The password is wrong. Try again?"),
						func(again bool) {
							if again {
								retry()
							}
						}, a.win)
				case err != nil:
					a.showError(restoreError(err))
				default:
					opened(arc)
				}
			})
		}()
	}
	if !info.Encrypted {
		open("", nil)
		return
	}
	var ask func()
	ask = func() {
		entry := widget.NewPasswordEntry()
		help := widget.NewLabel(T("restore.password.help", "This backup is protected with a password."))
		help.Wrapping = fyne.TextWrapWord
		d := dialog.NewCustomConfirm(T("restore.password", "Password"), T("key.enter.ok", "Open"), T("common.cancel", "Cancel"),
			scrollable(container.NewVBox(help, entry)), func(ok bool) {
				if ok {
					open(entry.Text, ask)
				}
			}, a.win)
		entry.OnSubmitted = func(string) { d.Hide(); open(entry.Text, ask) }
		a.fit(d, 460, 200)
		d.Show()
		a.win.Canvas().Focus(entry)
	}
	ask()
}

func restoreError(err error) error {
	switch {
	case errors.Is(err, backup.ErrNoBackup):
		return errors.New(T("restore.nobackup", "The file is not a StudioLauncher backup."))
	case errors.Is(err, backup.ErrDamaged):
		return errors.New(T("restore.damaged", "The backup file is damaged or incomplete."))
	}
	return fmt.Errorf("%s: %w", T("restore.failed", "Restore failed"), err)
}

// confirmRestore shows what the backup contains and what will happen.
// extra adds widgets (used by the restore wizard of self-extracting
// backups); confirmed receives the chosen options.
func (a *App) confirmRestore(arc *backup.Archive, extra []fyne.CanvasObject, confirmed func(includeOBS bool, downloads []string)) {
	m := arc.Manifest
	summary := widget.NewLabel(Tf("restore.summary",
		"Backup of {{.Date}}, made with StudioLauncher {{.Version}} on {{.Platform}}: {{.Profiles}} launch profiles, {{.Collections}} scene collections, {{.Size}}.",
		map[string]any{
			"Date": m.Created.Local().Format("02.01.2006 15:04"), "Version": m.AppVersion, "Platform": platformName(m.Platform),
			"Profiles": m.Profiles, "Collections": m.Collections, "Size": fsutil.HumanSize(m.Bytes),
		}))
	summary.Wrapping = fyne.TextWrapWord
	target := widget.NewLabel(Tf("restore.target", "Target: {{.Dir}}\nExisting profiles and settings are moved to the folder \"restore-backups\" there and are not deleted.",
		map[string]any{"Dir": a.svc.Layout.Root}))
	target.Wrapping = fyne.TextWrapWord
	items := []fyne.CanvasObject{summary, target}

	withOBS := widget.NewCheck(T("restore.obs", "Restore the OBS versions and plugins contained in the backup"), nil)
	if arc.RuntimesUsable() {
		withOBS.SetChecked(true)
		items = append(items, withOBS)
	}
	// OBS versions of the backup that are not installed here can be
	// downloaded after the restore. Versions restored from the backup
	// itself are skipped at that point.
	var missing []string
	for _, v := range m.OBSVersions {
		if a.svc.Runtimes == nil {
			break
		}
		if _, ok := a.svc.Runtimes.Get(v); !ok {
			missing = append(missing, v)
		}
	}
	downloads := widget.NewCheckGroup(missing, nil)
	if len(missing) > 0 {
		preselect := missing[:1]
		for _, v := range missing {
			if v == m.SelectedVersion {
				preselect = []string{v}
			}
		}
		downloads.SetSelected(preselect)
		items = append(items, widget.NewLabel(T("restore.download", "Download these OBS versions after the restore if they are not part of the backup:")), downloads)
	}
	items = append(items, extra...)
	d := dialog.NewCustomConfirm(T("restore.title", "Restore backup"), T("restore.start", "Restore"), T("common.cancel", "Cancel"),
		container.NewVScroll(container.NewVBox(items...)), func(ok bool) {
			if !ok {
				_ = arc.Close()
				a.restoreCancelled()
				return
			}
			confirmed(withOBS.Checked, downloads.Selected)
		}, a.win)
	a.fit(d, 600, 480)
	d.Show()
}

func platformName(goos string) string {
	switch goos {
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	}
	return goos
}

// runRestore performs the restore. before runs in the background ahead
// of the restore (installing the launcher in the wizard); after runs on
// the UI thread when everything succeeded.
func (a *App) runRestore(arc *backup.Archive, includeOBS bool, downloads []string, before func() error, after func()) {
	pd := newBlockingProgressDialog(a.win, T("restore.title", "Restore backup"), T("restore.running", "Restoring..."))
	go func() {
		defer arc.Close()
		var err error
		if before != nil {
			err = before()
		}
		var res backup.Result
		if err == nil {
			res, err = a.svc.RestoreBackup(arc, includeOBS, func(done, total int64) {
				pd.Update(byteProgress(T("restore.running.short", "Restoring"), done, total), done, total)
			})
		}
		if err == nil && len(downloads) > 0 {
			err = setPendingDownloads(a.svc.Layout.StateFile(), downloads)
		}
		pd.Close()
		fyne.Do(func() {
			if err != nil {
				a.showError(restoreError(err))
				return
			}
			slog.Info("backup restored", "moved_aside", res.MovedAside, "restored_versions", res.RestoredVersions)
			// The restored settings must not be overwritten when this
			// instance exits.
			a.noSave = true
			msg := T("restore.done", "The backup was restored. StudioLauncher starts again now.")
			if res.MovedAside != "" {
				msg += "\n\n" + Tf("restore.done.aside", "The previous profiles and settings are in\n{{.Dir}}", map[string]any{"Dir": res.MovedAside})
			}
			d := a.newText(T("restore.title", "Restore backup"), msg, a.win)
			d.SetOnClosed(after)
			d.Show()
		})
	}()
}

func setPendingDownloads(stateFile string, versions []string) error {
	st, err := state.Load(stateFile)
	if err != nil {
		return err
	}
	st.PendingDownloads = versions
	return state.Save(stateFile, st)
}

// restartWith starts exe as a new launcher instance with the data
// directory of this one and quits this one. The new instance waits until
// this one has released the instance lock.
func (a *App) restartWith(exe string, args ...string) error {
	return a.restartWithRoot(exe, a.svc.Layout.Root, args...)
}

// restartWithRoot is restartWith with the data directory root. The
// directory is passed explicitly, because the new instance would otherwise
// prefer a portable data folder next to exe.
func (a *App) restartWithRoot(exe, root string, args ...string) error {
	args = append(append([]string{}, args...), "--data-dir", root)
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = append(os.Environ(), appdir.EnvRestart+"=1")
	if err := cmd.Start(); err != nil {
		return err
	}
	a.noSave = true
	a.fa.Quit()
	return nil
}

// restoreCancelled is called when a restore is aborted. The restore wizard
// of self-extracting backups quits, the main window stays open.
func (a *App) restoreCancelled() {
	if a.restoreOnly {
		a.fa.Quit()
	}
}

// processPendingDownloads installs the OBS versions selected when a backup
// was restored, one after another.
func (a *App) processPendingDownloads() {
	pending := a.st.PendingDownloads
	if len(pending) == 0 {
		return
	}
	a.st.PendingDownloads = nil
	a.saveState()
	var next func(i int)
	next = func(i int) {
		for ; i < len(pending); i++ {
			if _, ok := a.svc.Runtimes.Get(pending[i]); ok {
				continue
			}
			for _, av := range a.available {
				if av.Version.String() == pending[i] && !av.Unavailable {
					j := i
					a.installVersion(av, func(obsruntime.Installed) {
						a.showAppropriateView()
						next(j + 1)
					})
					return
				}
			}
			slog.Warn("OBS version from backup is not available for download", "version", pending[i])
		}
	}
	next(0)
}
