package ui

import (
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// startSelected starts OBS with the selected launch profile and version.
// The launcher window is hidden while OBS runs and shown again afterwards.
func (a *App) startSelected() {
	if a.running != nil {
		a.showInfo(T("start.title", "Start OBS"), T("start.running", "OBS is already running."))
		return
	}
	prof, ok := a.currentProfile()
	if !ok {
		return
	}
	if strings.TrimSpace(prof.OBSProfile) == "" || strings.TrimSpace(prof.SceneCollection) == "" {
		a.showInfo(T("start.title", "Start OBS"), T("start.incomplete", "Select an OBS profile and a scene collection first."))
		return
	}
	if a.view != nil && a.view.pending != "" {
		a.downloadAndStart(prof, a.view.pending)
		return
	}
	inst, ok := a.svc.Runtimes.Get(a.st.SelectedVersion)
	if !ok {
		a.showInfo(T("start.title", "Start OBS"), T("start.noversion", "Select an installed OBS version first."))
		return
	}
	if prof.OBSVersion != "" && prof.OBSVersion != inst.Version.String() {
		a.showQuestion(T("start.title", "Start OBS"),
			Tf("start.pinned", "The launch profile {{.Profile}} is set to OBS {{.Pinned}}. Start it with OBS {{.Selected}} anyway? OBS may then convert its settings for that version.",
				map[string]any{"Profile": prof.Name, "Pinned": displayVersion(prof.OBSVersion), "Selected": inst.Version.Display()}),
			func(ok bool) {
				if ok {
					a.startProfile(prof, inst)
				}
			}, a.win)
		return
	}
	a.startProfile(prof, inst)
}

// downloadAndStart installs the OBS version a launch profile is pinned to
// and starts the profile with it.
func (a *App) downloadAndStart(prof space.Profile, version string) {
	for _, av := range a.available {
		if av.Version.String() == version && !av.Unavailable {
			a.installVersion(av, func(inst obsruntime.Installed) { a.startProfile(prof, inst) })
			return
		}
	}
	msg := Tf("start.notavailable", "OBS {{.Version}}, which this launch profile is set to, cannot be downloaded. Choose another version at the bottom.",
		map[string]any{"Version": displayVersion(version)})
	if len(a.available) == 0 {
		msg = T("start.versionsmissing", "The list of OBS versions has not been loaded yet. Check the internet connection and try again.")
	}
	a.showInfo(T("start.title", "Start OBS"), msg)
}

// startProfile starts OBS version inst with the launch profile prof once
// the runtime libraries OBS needs are present.
func (a *App) startProfile(prof space.Profile, inst obsruntime.Installed) {
	a.ensureRuntime(func() { a.launchProfile(prof, inst) })
}

// launchProfile starts OBS version inst with the launch profile prof.
func (a *App) launchProfile(prof space.Profile, inst obsruntime.Installed) {
	a.st.LastProfile[a.space.ID] = prof.ID
	a.saveState()

	pd := newProgressDialog(a.win, T("start.title", "Start OBS"), T("start.preparing", "Preparing OBS..."))
	sp := a.space
	go func() {
		sess, err := a.svc.Start(pd.Context(), &sp, prof, inst, func(name string, done, total int64) {
			pd.Update(byteProgress(Tf("start.plugin", "Downloading plugin {{.Name}}", map[string]any{"Name": name}), done, total), done, total)
		})
		pd.Close()
		if err != nil {
			fyne.Do(func() { a.showError(fmt.Errorf("%s: %w", T("start.failed", "OBS could not be started"), err)) })
			return
		}
		fyne.Do(func() {
			a.space = sp
			a.running = sess
			if len(sess.Warnings) > 0 {
				// The window is about to be hidden; a system notification
				// makes the user aware of skipped plugins right away.
				a.fa.SendNotification(fyne.NewNotification(T("start.warnings", "Notes on the last start"), noticeText(sess.Warnings)))
			}
			a.win.Hide()
		})

		if err := sess.Wait(); err != nil {
			slog.Warn("session cleanup incomplete", "err", err)
		}

		fyne.Do(func() {
			a.running = nil
			a.win.Show()
			a.win.RequestFocus()
			a.reloadInstalled()
			a.reloadProfiles()
			a.view.refreshAll()
			var notes []string
			if len(sess.Warnings) > 0 {
				notes = append(notes, noticeText(sess.Warnings))
			}
			if len(sess.NotLoaded) > 0 {
				notes = append(notes, Tf("start.notloaded",
					"OBS did not load these custom plugins: {{.Plugins}}. They may not be compatible with OBS {{.OBS}}; the OBS log file names the reason.",
					map[string]any{"Plugins": strings.Join(sess.NotLoaded, ", "), "OBS": inst.Version.Display()}))
			}
			if len(notes) > 0 {
				a.showSessionNotes(strings.Join(notes, "\n\n"), hasNotice(sess.Warnings, launch.NoticeVirtualCamLinux))
			}
			if a.space.IsGuest() {
				a.offerGuestCleanup(false)
			}
		})
	}()
}

// noticeText translates the notices of a launch, one per line.
func noticeText(ns []launch.Notice) string {
	lines := make([]string, 0, len(ns))
	for _, n := range ns {
		lines = append(lines, "• "+translateNotice(n.Key, n.Text, n.Args))
	}
	return strings.Join(lines, "\n")
}

// hasNotice reports whether ns contains a notice with key.
func hasNotice(ns []launch.Notice, key string) bool {
	for _, n := range ns {
		if n.Key == key {
			return true
		}
	}
	return false
}

// showSessionNotes shows the notes of the last OBS session. When the
// kernel module of the virtual camera is missing (Linux), the dialog links
// the installation guide of the documentation and offers to switch the
// virtual camera off, which ends the notice.
func (a *App) showSessionNotes(text string, virtualCam bool) {
	if !virtualCam {
		a.showText(T("start.warnings", "Notes on the last start"), text, a.win)
		return
	}
	const w = 560
	msg, h := scrollText(text, w)
	link := widget.NewHyperlink(T("notes.virtualcam.guide", "How to install v4l2loopback on common distributions"), nil)
	if u, err := url.Parse(docsPage("user-guide/troubleshooting/#v4l2loopback")); err == nil {
		link.URL = u
	}
	off, offRow := wrappedCheck(T("notes.virtualcam.off", "Do not show this notice again: switch off the virtual camera in the settings"), nil)
	content := container.NewBorder(nil, container.NewVBox(widget.NewSeparator(), link, offRow), nil, nil, msg)
	d := dialog.NewCustom(T("start.warnings", "Notes on the last start"), T("common.ok", "OK"), content, a.win)
	d.SetOnClosed(func() {
		if !off.Checked {
			return
		}
		a.st.NoVirtualCam = true
		a.saveState()
		ApplySettings(a.svc, a.st)
	})
	a.fit(d, w, h+210)
	d.Show()
}
