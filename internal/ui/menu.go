package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
	"github.com/StudioLauncher/StudioLauncher/internal/legal"
	"github.com/StudioLauncher/StudioLauncher/internal/logging"
	"github.com/StudioLauncher/StudioLauncher/internal/obsplugin"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/softgl"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// Documentation and issue tracker.
const (
	docsURL   = "https://studiolauncher.github.io/StudioLauncher/"
	issuesURL = buildinfo.RepoURL + "/issues"
)

// headerBar is the top row of the window: the product name on the left and
// secondary actions on the right. Primary actions (start, import/export,
// guest mode, exit) live in the bottom bar of the main view, so the most
// frequent task needs no menu navigation. full adds the actions that only
// make sense once OBS is installed.
func (a *App) headerBar(full bool) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(buildinfo.AppName, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	var actions []fyne.CanvasObject
	if full {
		update := widget.NewButtonWithIcon(T("update.check.title", "Check for updates"), theme.ViewRefreshIcon(), a.checkForUpdates)
		update.Importance = widget.LowImportance
		cleanup := widget.NewButtonWithIcon(T("header.cleanup", "Remove versions"), theme.DeleteIcon(), a.showCleanupDialog)
		cleanup.Importance = widget.LowImportance
		actions = append(actions, update, cleanup)
	}
	settings := widget.NewButtonWithIcon(T("settings.title", "Settings"), theme.SettingsIcon(), a.showSettings)
	settings.Importance = widget.LowImportance
	var help *widget.Button
	help = widget.NewButtonWithIcon(T("menu.help", "Help"), theme.HelpIcon(), func() {
		menu := a.helpMenu()
		widget.ShowPopUpMenuAtRelativePosition(menu, a.win.Canvas(), fyne.NewPos(0, help.Size().Height), help)
	})
	help.Importance = widget.LowImportance
	actions = append(actions, settings, help)

	return container.NewVBox(
		container.NewBorder(nil, nil, container.NewHBox(container.NewPadded(title), a.locationPill()), container.NewHBox(actions...)),
		widget.NewSeparator(),
	)
}

// helpMenu is the drop-down menu behind the help button.
func (a *App) helpMenu() *fyne.Menu {
	return fyne.NewMenu("",
		fyne.NewMenuItem(T("menu.docs", "Documentation"), func() { a.openURL(docsPage("")) }),
		fyne.NewMenuItem(T("menu.issue", "Report a problem"), func() { a.openURL(issuesURL) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(T("menu.integration", "Add to start menu / desktop..."), a.showIntegrationDialog),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(T("menu.datadir", "Open data folder"), func() { a.openPath(a.svc.Layout.Root) }),
		fyne.NewMenuItem(T("menu.log", "Open log file"), func() { a.openPath(logging.Path(a.svc.Layout.Logs())) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(T("about.title", "About StudioLauncher"), a.showAbout),
	)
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
	desk.SetSystemTrayIcon(trayIcon)
}

func (a *App) showSettings() {
	pre := widget.NewCheck(T("settings.prerelease", "Offer OBS pre-releases (beta, release candidate)"), nil)
	pre.SetChecked(a.st.IncludePrereleases)
	online := widget.NewCheck(T("settings.catalog.online", "Load newer plugin lists from the StudioLauncher project (GitHub)"), nil)
	online.SetChecked(!a.st.OfflineCatalog)
	catalogs := widget.NewMultiLineEntry()
	catalogs.SetPlaceHolder("https://example.org/plugins.json")
	catalogs.SetText(strings.Join(a.st.ExtraCatalogs, "\n"))
	catalogs.SetMinRowsVisible(3)
	dataDir := widget.NewLabel(a.svc.Layout.Root)
	dataDir.Truncation = fyne.TextTruncateEllipsis
	catHelp := widget.NewLabel(T("settings.catalogs.help", "Additional plugin catalogs, one URL per line. Catalogs must use HTTPS and list a SHA-256 checksum for every download."))
	catHelp.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(pre)
	obsModule := widget.NewCheck(T("settings.obsmodule", "Add \"StudioLauncher: Open assets folder\" to the Tools menu of OBS"), nil)
	obsModule.SetChecked(!a.st.NoOBSModule)
	if a.svc.Runtimes != nil && obsplugin.Available(a.svc.Runtimes.Backend.PluginPlatform()) {
		content.Add(obsModule)
	}
	obsAdmin := widget.NewCheck(T("settings.obsadmin", "Start OBS with administrator rights (recommended)"), nil)
	obsAdmin.SetChecked(!a.st.NoOBSAdmin)
	if elevate.Supported() {
		help := widget.NewLabel(T("settings.obsadmin.help",
			"OBS needs administrator rights to give its rendering priority on the graphics card; otherwise a game or another program using the GPU heavily makes OBS stutter. "+
				"Windows asks for confirmation at every start. With administrator rights, files cannot be dragged into OBS from Explorer, and network drives mapped to a letter are not visible to OBS (paths like \\\\server\\share work)."))
		help.Wrapping = fyne.TextWrapWord
		content.Add(obsAdmin)
		content.Add(help)
	}
	content.Add(widget.NewSeparator())
	vcam := a.virtualCamSettings()
	if vcam != nil {
		content.Add(vcam.box)
		content.Add(widget.NewSeparator())
	}
	rendering := a.renderingSetting()
	if rendering != nil {
		content.Add(rendering.box)
		content.Add(widget.NewSeparator())
	}
	// Custom OBS builds are for advanced users; the section starts
	// collapsed unless sources are configured.
	sources := widget.NewMultiLineEntry()
	sources.SetPlaceHolder("someone/obs-studio\nhttps://github.com/someone/obs-studio")
	sources.SetText(strings.Join(a.st.OBSSources, "\n"))
	sources.SetMinRowsVisible(3)
	sourcesHelp := widget.NewLabel(T("settings.obssources.help",
		"GitHub repositories that publish their own OBS builds, one per line (owner/name or address). Their versions appear in the version lists with the repository in parentheses. "+
			"Only add builds you trust: they run with the same rights as OBS. The format a repository needs is described in the documentation (Reference, Custom OBS builds)."))
	sourcesHelp.Wrapping = fyne.TextWrapWord
	var advanced *widget.Accordion
	if a.svc.Runtimes != nil {
		item := widget.NewAccordionItem(T("settings.obssources", "Advanced: further OBS sources"), container.NewVBox(sourcesHelp, sources))
		item.Open = len(a.st.OBSSources) > 0
		advanced = widget.NewAccordion(item)
	}
	content.Add(container.NewVBox(
		widget.NewLabelWithStyle(T("settings.catalogs", "Plugin catalogs"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		online, catHelp, catalogs,
		widget.NewSeparator(),
		widget.NewLabelWithStyle(T("settings.datadir", "Data folder"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewBorder(nil, nil, nil,
			widget.NewButtonWithIcon(T("main.assets.open", "Open folder"), theme.FolderOpenIcon(), func() { a.openPath(a.svc.Layout.Root) }),
			dataDir),
	))
	if advanced != nil {
		content.Add(widget.NewSeparator())
		content.Add(advanced)
	}
	d := dialog.NewCustomConfirm(T("settings.title", "Settings"), T("common.save", "Save"), T("common.cancel", "Cancel"), scrollable(content),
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
			repos, invalid := parseSources(sources.Text)
			changedSources := strings.Join(repos, "\n") != strings.Join(a.st.OBSSources, "\n")
			a.st.OBSSources = repos
			if a.svc.Runtimes != nil {
				a.svc.Runtimes.SetSources(repos)
			}
			if len(invalid) > 0 {
				a.showInfo(T("settings.title", "Settings"), Tf("settings.obssources.invalid",
					"These lines are not GitHub repositories and were not saved: {{.Lines}}", map[string]any{"Lines": strings.Join(invalid, ", ")}))
			}
			a.st.OfflineCatalog = !online.Checked
			a.st.NoOBSModule = !obsModule.Checked
			a.st.NoOBSAdmin = !obsAdmin.Checked
			if rendering != nil {
				rendering.apply(&a.st)
			}
			if vcam != nil {
				vcam.apply(&a.st)
			}
			a.applyOBSModuleSetting()
			a.saveState()
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				_ = a.svc.RefreshCatalog(ctx, urls, online.Checked)
				fyne.Do(func() { a.view.refreshPlugins() })
				if changedPre || changedSources {
					a.refreshAvailable(ctx)
				}
			}()
		}, a.win)
	a.fit(d, 560, 520)
	d.Show()
}

// parseSources splits the custom OBS sources entered in the settings into
// repositories ("owner/name") and lines that are none. Duplicates are
// dropped.
func parseSources(text string) (repos, invalid []string) {
	seen := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		r, err := obsruntime.NormalizeSource(l)
		if err != nil {
			invalid = append(invalid, l)
			continue
		}
		if !seen[strings.ToLower(r)] {
			seen[strings.ToLower(r)] = true
			repos = append(repos, r)
		}
	}
	return repos, invalid
}

// renderingChoice is the rendering section of the settings dialog.
type renderingChoice struct {
	box   fyne.CanvasObject
	apply func(*state.State)
}

// renderingSetting offers the choice between hardware OpenGL and the
// embedded software renderer. It is only shown on builds that contain the
// software renderer (Windows release builds).
func (a *App) renderingSetting() *renderingChoice {
	if !softgl.Supported() {
		return nil
	}
	modes := []string{state.RenderingAuto, state.RenderingSoftware, state.RenderingHardware}
	labels := []string{
		T("settings.rendering.auto", "Automatic"),
		T("settings.rendering.software", "Always software rendering"),
		T("settings.rendering.hardware", "Always graphics driver (OpenGL)"),
	}
	radio := widget.NewRadioGroup(labels, nil)
	radio.Required = true
	for i, m := range modes {
		if m == a.st.Rendering {
			radio.SetSelected(labels[i])
		}
	}
	status := T("settings.rendering.status.hardware", "Current window: graphics driver (OpenGL).")
	if softgl.Active() {
		status = T("settings.rendering.status.software", "Current window: software rendering (Mesa llvmpipe).")
	}
	help := widget.NewLabel(T("settings.rendering.help",
		"Virtual machines often offer no OpenGL. In automatic mode the launcher then switches to the built-in software renderer. OBS itself is not affected. Changes take effect at the next start.") +
		"\n" + status)
	help.Wrapping = fyne.TextWrapWord
	return &renderingChoice{
		box: container.NewVBox(
			widget.NewLabelWithStyle(T("settings.rendering", "Window rendering"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			help, radio,
		),
		apply: func(st *state.State) {
			for i, l := range labels {
				if l == radio.Selected && st.Rendering != modes[i] {
					st.Rendering = modes[i]
					// A new explicit choice restarts automatic detection.
					st.SoftwareFallback = false
				}
			}
		},
	}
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
		widget.NewButton(T("menu.docs", "Documentation"), func() { a.openURL(docsPage("")) }),
		widget.NewButton("GitHub", func() { a.openURL(buildinfo.RepoURL) }),
	)
	if legal.Notices() != "" {
		links.Add(widget.NewButton(T("about.notices", "Third-party licenses"), a.openNotices))
	}
	d := dialog.NewCustom(T("about.title", "About StudioLauncher"), T("common.close", "Close"), scrollable(container.NewVBox(text, links)), a.win)
	a.fit(d, 520, 320)
	d.Show()
}

// openNotices writes the license texts of the third-party components into
// the cache folder and opens the file with the system's default program
// for text files.
func (a *App) openNotices() {
	dir := a.svc.Layout.Cache()
	path := filepath.Join(dir, legal.FileName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.showError(err)
		return
	}
	if err := os.WriteFile(path, []byte(legal.Notices()), 0o644); err != nil {
		a.showError(err)
		return
	}
	a.openPath(path)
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

// docsPage is the address of a page of the documentation (for example
// "user-guide/plugins/"), in German when the user interface is German.
func docsPage(page string) string {
	if currentLanguage() == "de" {
		return docsURL + "de/" + page
	}
	return docsURL + page
}
