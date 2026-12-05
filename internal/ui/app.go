// Package ui implements the graphical user interface with Fyne
// (https://fyne.io), a pure Go toolkit that produces a single native
// executable per platform.
//
// The package only arranges widgets and translates user actions into calls
// to launch.Service; all file system and process logic lives in the core
// packages. Long running work runs in goroutines and reports back through
// fyne.Do, as required by Fyne's threading model.
package ui

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/softgl"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// Default window size. Fyne offers no portable way to query the screen
// size before a window is shown, so a size that fits on a 1366x768 laptop
// screen is used and the user's last size is restored afterwards.
const (
	defaultWidth  = 1000
	defaultHeight = 620
)

// App is the GUI controller.
type App struct {
	fa  fyne.App
	win fyne.Window
	svc *launch.Service
	st  state.State

	space    space.Space
	profiles []space.Profile
	selected string // id of the selected launch profile

	installed []obsruntime.Installed
	available []obsruntime.Available

	running *launch.Session

	view    *mainView
	welcome *welcomeState

	// fitted are dialogs that follow the window size (see fit).
	fitted []fittedDialog

	// noSave suppresses writing the settings, after a restore replaced
	// them on disk.
	noSave bool
	// runtimeSkipped is set when the user chose to start OBS without the
	// Visual C++ runtime in this session.
	runtimeSkipped bool
	// restoreOnly marks the restore wizard of a self-extracting backup.
	restoreOnly bool
	// startup is what the command line asks for (see Startup).
	startup Startup
	// looping is set when the event loop runs before start is called: on
	// the first start, start follows the choice of the data folder.
	looping bool
}

// Startup is what the command line asks the launcher to do besides opening
// its window (see package cli).
type Startup struct {
	// Settings changes the saved settings before they take effect.
	Settings func(*state.State)
	// Setup prepares a launch profile once the window is open; nil leaves
	// the profiles as they are.
	Setup *launch.SetupRequest
	// Start starts OBS with the prepared launch profile.
	Start bool
}

// Run starts the event loop and returns when the application quits. fresh
// is set when the data directory was created by this start.
func Run(svc *launch.Service, backendErr error, fresh bool, startup Startup) {
	a := newApp()
	a.startup = startup
	a.start(svc, backendErr, fresh)
	a.win.Show()
	a.fa.Run()
}

// Opener prepares the data directory l for use: it creates it, moves
// logging there, takes the instance lock and returns the service. A
// non-nil backendErr means OBS cannot be managed on this system; err means
// the directory cannot be used at all.
type Opener func(l appdir.Layout) (svc *launch.Service, backendErr, err error)

// RunFirstStart asks where StudioLauncher keeps its data when no data
// directory exists yet, opens the chosen one with open and continues with
// the regular start in the same window.
func RunFirstStart(open Opener, startup Startup) {
	a := newApp()
	a.startup = startup
	a.looping = true
	a.win.SetContent(a.firstStartView(open))
	a.win.Show()
	a.fa.Run()
}

// newApp creates the application and its main window.
func newApp() *App {
	initI18n()
	fa := app.NewWithID(buildinfo.AppID)
	fa.Settings().SetTheme(launcherTheme{})
	fa.SetIcon(appIcon)
	a := &App{fa: fa, st: state.State{LastProfile: map[string]string{}}}
	a.win = fa.NewWindow(buildinfo.AppName)
	a.win.SetMaster()
	a.win.Resize(fyne.NewSize(defaultWidth, defaultHeight))
	a.win.CenterOnScreen()
	a.win.SetCloseIntercept(a.onCloseRequested)
	return a
}

// start shows the launcher for svc. fresh is set right after the data
// directory was created on the first start.
func (a *App) start(svc *launch.Service, backendErr error, fresh bool) {
	a.svc = svc
	st, err := state.Load(svc.Layout.StateFile())
	if err != nil {
		slog.Warn("state file unreadable, starting with defaults", "err", err)
		st = state.State{}
	}
	if st.LastProfile == nil {
		st.LastProfile = map[string]string{}
	}
	if fresh && softgl.Active() && st.Rendering == state.RenderingAuto {
		// The first start already needed software rendering; later starts
		// use it right away instead of failing first.
		st.SoftwareFallback = true
	}
	if a.startup.Settings != nil {
		a.startup.Settings(&st)
		a.startup.Settings = nil
		if err := state.Save(svc.Layout.StateFile(), st); err != nil {
			slog.Warn("saving settings of the command line failed", "err", err)
		}
	}
	a.st = st
	a.applyOBSModuleSetting()
	if !fresh && st.WindowWidth > 400 && st.WindowHeight > 300 {
		a.win.Resize(fyne.NewSize(st.WindowWidth, st.WindowHeight))
		a.win.CenterOnScreen()
	}
	if !svc.Layout.HasData() {
		// The settings file marks the directory as used, so that the next
		// start finds it even if this session ends abnormally.
		a.saveState()
	}

	if backendErr != nil || svc.Runtimes == nil {
		a.win.SetContent(unsupportedView(backendErr))
		return
	}

	sp, err := svc.Spaces.Default()
	if err != nil {
		a.win.SetContent(unsupportedView(err))
		return
	}
	a.space = sp
	svc.CleanupStale()

	a.setupTray()
	a.view = newMainView(a)
	a.reloadInstalled()
	a.reloadProfiles()
	a.showAppropriateView()

	go a.backgroundRefresh()
	if !svc.Layout.Portable {
		// A launcher started from a USB stick does not offer to change
		// the start menu entries of this computer.
		go a.checkIntegration()
	}
	// The launch profile of the command line is prepared once the window
	// is open, so that its progress is visible. A new data folder has no
	// guest spaces to clean up.
	if a.looping {
		a.runStartup()
		return
	}
	fyne.CurrentApp().Lifecycle().SetOnStarted(func() {
		if a.startup.Setup != nil {
			a.runStartup()
			return
		}
		if !fresh {
			a.offerStaleGuestCleanup()
		}
	})
}

// showAppropriateView shows the welcome screen until OBS is installed.
func (a *App) showAppropriateView() {
	if len(a.installed) == 0 {
		a.win.SetContent(container.NewBorder(a.headerBar(false), nil, nil, nil, a.welcomeView()))
		return
	}
	a.win.SetContent(container.NewBorder(a.headerBar(true), nil, nil, nil, a.view.root))
	a.view.refreshAll()
}

func (a *App) saveState() {
	if a.noSave || a.svc == nil {
		return
	}
	if a.win != nil {
		sz := a.win.Canvas().Size()
		a.st.WindowWidth, a.st.WindowHeight = sz.Width, sz.Height
	}
	if err := state.Save(a.svc.Layout.StateFile(), a.st); err != nil {
		slog.Warn("saving state failed", "err", err)
	}
}

func (a *App) onCloseRequested() {
	if a.running != nil {
		// OBS is still running; keep the launcher in the background so it
		// can clean up when OBS exits.
		a.win.Hide()
		return
	}
	a.quit()
}

func (a *App) quit() {
	a.saveState()
	a.fa.Quit()
}

// reloadInstalled refreshes the list of installed versions and repairs the
// selection if the selected version no longer exists.
func (a *App) reloadInstalled() {
	list, err := a.svc.Runtimes.List()
	if err != nil {
		slog.Warn("reading versions failed", "err", err)
	}
	a.installed = list
	if _, ok := a.svc.Runtimes.Get(a.st.SelectedVersion); !ok {
		if latest, ok := a.svc.Runtimes.Latest(a.st.IncludePrereleases); ok {
			a.st.SelectedVersion = latest.Version.String()
		} else {
			a.st.SelectedVersion = ""
		}
	}
}

func (a *App) reloadProfiles() {
	ps, err := a.space.LoadProfiles()
	if err != nil {
		a.showError(err)
	}
	a.profiles = ps
	if a.selected == "" || a.profileIndex(a.selected) < 0 {
		a.selected = a.st.LastProfile[a.space.ID]
	}
	if a.profileIndex(a.selected) < 0 && len(ps) > 0 {
		a.selected = ps[0].ID
	}
}

func (a *App) profileIndex(id string) int {
	for i, p := range a.profiles {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// selectedOBS returns the OBS version chosen in the bottom bar.
func (a *App) selectedOBS() (obsver.Version, bool) {
	if a.view != nil && a.view.pending != "" {
		if v, err := obsver.Parse(a.view.pending); err == nil {
			return v, true
		}
	}
	if inst, ok := a.svc.Runtimes.Get(a.st.SelectedVersion); ok {
		return inst.Version, true
	}
	return obsver.Version{}, false
}

func (a *App) currentProfile() (space.Profile, bool) {
	if i := a.profileIndex(a.selected); i >= 0 {
		return a.profiles[i], true
	}
	return space.Profile{}, false
}

func (a *App) saveProfiles() {
	if err := a.space.SaveProfiles(a.profiles); err != nil {
		a.showError(err)
	}
}

// backgroundRefresh loads the plugin catalog and the list of OBS versions.
func (a *App) backgroundRefresh() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// The OBS version list comes first: it is what the welcome screen waits
	// for. The project catalog is only used when it is newer than the
	// embedded one; extra catalogs are configured by the user.
	a.refreshAvailable(ctx)
	fyne.Do(a.processPendingDownloads)
	if len(a.st.ExtraCatalogs) > 0 || !a.st.OfflineCatalog {
		if err := a.svc.RefreshCatalog(ctx, a.st.ExtraCatalogs, !a.st.OfflineCatalog); err != nil {
			slog.Info("catalog refresh incomplete", "err", err)
		}
		fyne.Do(func() {
			if a.view != nil {
				a.view.refreshPlugins()
			}
		})
	}
}

func (a *App) refreshAvailable(ctx context.Context) {
	av, err := a.svc.Runtimes.Available(ctx, a.st.IncludePrereleases)
	if err != nil {
		slog.Info("version list incomplete", "err", err)
	}
	fyne.Do(func() {
		if len(av) > 0 {
			a.available = av
			a.st.LastReleaseCheck = time.Now()
		}
		if a.view != nil {
			a.view.refreshVersions()
			a.view.refreshUpdateBanner()
		}
		if a.welcome != nil {
			a.welcome.setAvailable(av, err)
		}
	})
}

func (a *App) showError(err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	slog.Error("operation failed", "err", err)
	a.messageDialog(T("common.error", "Error"), err.Error()).Show()
}

func (a *App) showInfo(title, message string) {
	a.messageDialog(title, message).Show()
}

// openPath opens a directory or file with the system's default handler.
func (a *App) openPath(p string) {
	u, err := url.Parse(storage.NewFileURI(p).String())
	if err != nil {
		a.showError(err)
		return
	}
	if err := a.fa.OpenURL(u); err != nil {
		a.showError(err)
	}
}

// releasePage is the release page of OBS version v on GitHub; for OBS it
// carries the changelog. The address comes from the list of available
// versions; without it, the page is derived from the version: the tag of
// an official release, the release list of a custom build's repository.
func (a *App) releasePage(v obsver.Version) string {
	for _, av := range a.available {
		if av.Version.String() == v.String() && webLink(av.ReleaseURL) {
			return av.ReleaseURL
		}
	}
	if v.Source() != "" {
		return "https://github.com/" + v.Source() + "/releases"
	}
	return "https://github.com/" + launch.OBSRepo + "/releases/tag/" + url.PathEscape(v.String())
}

// openURL opens a web address in the default browser of the system.
func (a *App) openURL(raw string) {
	if u, err := url.Parse(raw); err == nil {
		_ = a.fa.OpenURL(u)
	}
}

// applyOBSModuleSetting passes the OBS start settings to the service.
func (a *App) applyOBSModuleSetting() { ApplySettings(a.svc, a.st) }

// ApplySettings passes the OBS start settings of st to svc: administrator
// rights (Windows), virtual camera, the StudioLauncher module with its
// translated menu text and the repositories of custom OBS builds. The
// command line uses it when it works without window.
func ApplySettings(svc *launch.Service, st state.State) {
	initI18n()
	svc.OBSElevated = !st.NoOBSAdmin
	svc.VirtualCam = !st.NoVirtualCam
	svc.OBSMenuText = ""
	if !st.NoOBSModule {
		svc.OBSMenuText = T("obs.menu", "StudioLauncher: Open assets folder")
	}
	if svc.Runtimes != nil {
		svc.Runtimes.SetSources(st.OBSSources)
	}
}

// DefaultProfileName is the translated name of the first launch profile.
func DefaultProfileName() string {
	initI18n()
	return T("profile.default", "Default")
}
