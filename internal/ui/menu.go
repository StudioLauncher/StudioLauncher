package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/logging"
)

// Documentation and issue tracker.
const (
	docsURL   = "https://studiolauncher.github.io/StudioLauncher/"
	issuesURL = buildinfo.RepoURL + "/issues"
)

func (a *App) buildMenu() *fyne.MainMenu {
	quit := fyne.NewMenuItem(T("menu.quit", "Quit"), a.quit)
	quit.IsQuit = true
	file := fyne.NewMenu(T("menu.file", "File"),
		fyne.NewMenuItem(T("transfer.import", "Import profile..."), func() { a.chooseImportFile(a.space, nil, nil) }),
		fyne.NewMenuItem(T("transfer.export", "Export profile..."), func() { a.startExport(nil) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(T("guest.title", "Guest mode")+"...", a.showGuestDialog),
		fyne.NewMenuItemSeparator(),
		quit,
	)
	obs := fyne.NewMenu("OBS",
		fyne.NewMenuItem(T("update.check.title", "Check for updates"), a.checkForUpdates),
		fyne.NewMenuItem(T("cleanup.title", "Remove OBS versions")+"...", a.showCleanupDialog),
	)
	tools := fyne.NewMenu(T("menu.tools", "Tools"),
		fyne.NewMenuItem(T("settings.title", "Settings")+"...", a.showSettings),
		fyne.NewMenuItem(T("menu.datadir", "Open data folder"), func() { a.openPath(a.svc.Layout.Root) }),
		fyne.NewMenuItem(T("menu.log", "Open log file"), func() { a.openPath(logging.Path(a.svc.Layout.Logs())) }),
	)
	help := fyne.NewMenu(T("menu.help", "Help"),
		fyne.NewMenuItem(T("menu.docs", "Documentation"), func() { a.openURL(docsURL) }),
		fyne.NewMenuItem(T("menu.issue", "Report a problem"), func() { a.openURL(issuesURL) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(T("about.title", "About StudioLauncher"), a.showAbout),
	)
	return fyne.NewMainMenu(file, obs, tools, help)
}

// setupTray adds a system tray entry on desktop platforms. It is the way
// back to the launcher while it is hidden during an OBS session.
func (a *App) setupTray() {
	desk, ok := a.fa.(desktop.App)
	if !ok {
		return
	}
	show := fyne.NewMenuItem(T("tray.show", "Show StudioLauncher"), func() {
		a.win.Show()
		a.win.RequestFocus()
	})
	desk.SetSystemTrayMenu(fyne.NewMenu(buildinfo.AppName, show))
	desk.SetSystemTrayIcon(theme.MediaVideoIcon())
}

func (a *App) showSettings() {
	pre := widget.NewCheck(T("settings.prerelease", "Offer OBS pre-releases (beta, release candidate)"), nil)
	pre.SetChecked(a.st.IncludePrereleases)
	catalogs := widget.NewMultiLineEntry()
	catalogs.SetPlaceHolder("https://example.org/plugins.json")
	catalogs.SetText(strings.Join(a.st.ExtraCatalogs, "\n"))
	catalogs.SetMinRowsVisible(3)
	dataDir := widget.NewLabel(a.svc.Layout.Root)
	dataDir.Truncation = fyne.TextTruncateEllipsis
	catHelp := widget.NewLabel(T("settings.catalogs.help", "Additional plugin catalogs, one URL per line. Catalogs must use HTTPS and list a SHA-256 checksum for every download."))
	catHelp.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		pre,
		widget.NewSeparator(),
		widget.NewLabelWithStyle(T("settings.catalogs", "Plugin catalogs"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		catHelp, catalogs,
		widget.NewSeparator(),
		widget.NewLabelWithStyle(T("settings.datadir", "Data folder"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewBorder(nil, nil, nil,
			widget.NewButtonWithIcon(T("main.assets.open", "Open folder"), theme.FolderOpenIcon(), func() { a.openPath(a.svc.Layout.Root) }),
			dataDir),
	)
	d := dialog.NewCustomConfirm(T("settings.title", "Settings"), T("common.save", "Save"), T("common.cancel", "Cancel"), content,
		func(ok bool) {
			if !ok {
				return
			}
			changedPre := pre.Checked != a.st.IncludePrereleases
			a.st.IncludePrereleases = pre.Checked
			var urls []string
			for _, l := range strings.Split(catalogs.Text, "\n") {
				if l = strings.TrimSpace(l); strings.HasPrefix(l, "https://") {
					urls = append(urls, l)
				}
			}
			a.st.ExtraCatalogs = urls
			a.saveState()
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				_ = a.svc.RefreshCatalog(ctx, urls)
				fyne.Do(func() { a.view.refreshPlugins() })
				if changedPre {
					a.refreshAvailable(ctx)
				}
			}()
		}, a.win)
	d.Resize(fyne.NewSize(560, 440))
	d.Show()
}

func (a *App) showAbout() {
	version := buildinfo.Version
	if c := buildinfo.ShortCommit(); c != "" {
		version += " (" + c + ")"
	}
	text := widget.NewLabel(fmt.Sprintf("%s %s\n\n%s\n\n%s",
		buildinfo.AppName, version,
		T("about.license", "Licensed under the GNU Lesser General Public License, version 3 or later."),
		T("about.disclaimer", "StudioLauncher is an independent project and is not affiliated with or endorsed by the OBS Project. "+
			"OBS, OBS Studio and Open Broadcaster Software are registered trademarks of Wizards of OBS LLC. "+
			"OBS Studio is downloaded unmodified from the official sources.")))
	text.Wrapping = fyne.TextWrapWord
	links := container.NewHBox(
		widget.NewButton(T("menu.docs", "Documentation"), func() { a.openURL(docsURL) }),
		widget.NewButton("GitHub", func() { a.openURL(buildinfo.RepoURL) }),
	)
	d := dialog.NewCustom(T("about.title", "About StudioLauncher"), T("common.close", "Close"), container.NewVBox(text, links), a.win)
	d.Resize(fyne.NewSize(520, 320))
	d.Show()
}

func unsupportedView(err error) fyne.CanvasObject {
	msg := T("unsupported.msg", "StudioLauncher supports Windows (OBS ZIP releases) and Linux (OBS from Flathub).")
	if err != nil {
		msg += "\n\n" + err.Error()
	}
	l := widget.NewLabel(msg)
	l.Wrapping = fyne.TextWrapWord
	return container.NewCenter(container.NewGridWrap(fyne.NewSize(480, 200), l))
}
