package ui

import (
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"

	"github.com/StudioLauncher/StudioLauncher/internal/launch"
)

// runStartup prepares the launch profile that the command line asks for
// (Startup.Setup) with a progress dialog: the profile is selected or
// created, its OBS version and plugins are set and a missing OBS version is
// downloaded. With Startup.Start, OBS is started afterwards as with the
// start button. Problems are shown in the window, which stays open.
func (a *App) runStartup() {
	if a.startup.Setup == nil || a.running != nil {
		return
	}
	req := *a.startup.Setup
	start := a.startup.Start
	a.startup.Setup = nil
	sp := a.space
	catalogs, online := a.st.ExtraCatalogs, !a.st.OfflineCatalog
	opt := launch.SetupOptions{
		LastProfile:        a.st.LastProfile[sp.ID],
		DefaultProfile:     DefaultProfileName(),
		SelectedVersion:    a.st.SelectedVersion,
		IncludePrereleases: a.st.IncludePrereleases,
	}
	pd := newProgressDialog(a.win, T("startup.title", "Preparing the launch profile"), T("install.starting", "Preparing..."))
	go func() {
		ctx := pd.Context()
		// Plugins named on the command line must be known, so the
		// catalog is brought up to date first.
		if err := a.svc.RefreshCatalog(ctx, catalogs, online); err != nil {
			slog.Info("catalog refresh incomplete", "err", err)
		}
		r, err := a.svc.Setup(ctx, &sp, req, opt, func(stage, name string, done, total int64) {
			pd.Update(startupProgress(stage, name, done, total), done, total)
		})
		pd.Close()
		fyne.Do(func() { a.startupDone(r, err, start) })
	}()
}

// startupProgress is the text of the progress dialog of runStartup.
func startupProgress(stage, name string, done, total int64) string {
	switch stage {
	case "download":
		return byteProgress("OBS Studio "+name+": "+T("install.download", "Downloading"), done, total)
	case "extract":
		return "OBS Studio " + name + ": " + T("install.extract", "Unpacking...")
	case "flatpak":
		return T("install.flatpak", "Installing from Flathub. This can take several minutes on the first installation...")
	case "plugin":
		return byteProgress(Tf("start.plugin", "Downloading plugin {{.Name}}", map[string]any{"Name": name}), done, total)
	}
	return ""
}

// startupDone shows the result of runStartup and starts OBS if requested.
func (a *App) startupDone(r launch.Ready, err error, start bool) {
	a.reloadInstalled()
	a.reloadProfiles()
	if a.view != nil {
		a.view.syncedFor = ""
		a.view.pending = ""
	}
	if err != nil {
		a.showAppropriateView()
		a.showError(fmt.Errorf("%s: %w", T("startup.failed", "The launch profile could not be prepared"), err))
		return
	}
	a.selected = r.Profile.ID
	a.st.LastProfile[a.space.ID] = r.Profile.ID
	a.st.SelectedVersion = r.OBS.Version.String()
	a.saveState()
	a.welcome = nil
	a.showAppropriateView()
	if !start {
		if len(r.Notices) > 0 {
			a.showText(T("startup.notes", "Notes on the launch profile"), noticeText(r.Notices), a.win)
		}
		return
	}
	// The start reports plugins for other systems itself.
	var notes []launch.Notice
	for _, n := range r.Notices {
		if n.Key != "notice.plugin.othersystem" {
			notes = append(notes, n)
		}
	}
	if len(notes) > 0 {
		// The window is hidden while OBS runs; a system notification shows
		// the notes right away.
		a.fa.SendNotification(fyne.NewNotification(T("startup.notes", "Notes on the launch profile"), noticeText(notes)))
	}
	a.startProfile(r.Profile, r.OBS)
}
