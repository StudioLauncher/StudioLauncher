package ui

import (
	"fmt"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// mainView is the main window layout:
//
//	+------------------------------------------------------------+
//	| banners (update available, guest mode)                     |
//	+------------------+-----------------------------------------+
//	| launch profiles  | name, OBS profile, scene collection,    |
//	| (list)           | plugins, assets                         |
//	+------------------+-----------------------------------------+
//	| [Exit]   [Import/Export] [Guest]     [version v] [Start]   |
//	+------------------------------------------------------------+
type mainView struct {
	a    *App
	root fyne.CanvasObject

	banners *fyne.Container
	list    *widget.List

	editor     *fyne.Container
	emptyHint  fyne.CanvasObject
	nameEntry  *widget.Entry
	obsProfile *dropDown
	collection *dropDown
	// pinSel pins the profile to an OBS version.
	pinSel *dropDown
	pinMap map[string]string
	// pending is the OBS version of the selected launch profile that is
	// not installed; Start OBS downloads it first.
	pending string
	// syncedFor is the profile whose OBS version was last applied to the
	// version selector at the bottom. The version is applied once when a
	// profile is selected, so that a version chosen at the bottom
	// afterwards is not reset by later refreshes.
	syncedFor  string
	plugins    *fyne.Container
	catalogBtn *widget.Button
	// expandBtn switches the plugin section between the compact list of
	// active plugins and the full list.
	expandBtn       *widget.Button
	pluginsExpanded bool
	// pluginRows maps plugin keys to their rows in the full list, used to
	// scroll to a plugin chosen in the compact list.
	pluginRows   map[string]fyne.CanvasObject
	editorScroll *container.Scroll
	assetsPath   *widget.Label

	versionSel *dropDown
	// releaseBtn opens the release page of the selected OBS version.
	releaseBtn *widget.Button
	// mediaWarning names registered media folders that are missing.
	mediaWarning *widget.Label
	versionMap   map[string]versionChoice
	startBtn     *widget.Button
	guestBtn     *widget.Button

	// updating suppresses change callbacks while widgets are refreshed
	// programmatically.
	updating bool
}

type versionChoice struct {
	installed *obsruntime.Installed
	available *obsruntime.Available
	pending   bool
}

func newMainView(a *App) *mainView {
	v := &mainView{a: a, versionMap: map[string]versionChoice{}}

	// Left column: launch profiles.
	v.list = widget.NewList(
		func() int { return len(a.profiles) },
		func() fyne.CanvasObject {
			return container.NewHBox(widget.NewIcon(theme.AccountIcon()), widget.NewLabel("profile name"))
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id < len(a.profiles) {
				o.(*fyne.Container).Objects[1].(*widget.Label).SetText(a.profiles[id].Name)
			}
		},
	)
	v.list.OnSelected = func(id widget.ListItemID) {
		if v.updating || id >= len(a.profiles) {
			return
		}
		a.selected = a.profiles[id].ID
		a.st.LastProfile[a.space.ID] = a.selected
		v.refreshEditor()
	}
	header := container.NewBorder(nil, nil,
		widget.NewLabelWithStyle(T("main.profiles", "Launch profiles"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewToolbar(
			widget.NewToolbarAction(theme.ContentAddIcon(), v.addProfile),
			widget.NewToolbarAction(theme.ContentCopyIcon(), v.duplicateProfile),
			widget.NewToolbarAction(theme.DeleteIcon(), v.deleteProfile),
		))
	left := container.NewBorder(header, nil, nil, nil, v.list)

	// Right column: editor for the selected launch profile.
	v.nameEntry = widget.NewEntry()
	v.nameEntry.OnChanged = func(s string) {
		if v.updating {
			return
		}
		v.updateProfile(func(p *space.Profile) { p.Name = strings.TrimSpace(s) })
		v.list.Refresh()
	}
	v.obsProfile = newDropDown(a.win, nil, func(s string) {
		if !v.updating {
			v.updateProfile(func(p *space.Profile) { p.OBSProfile = s })
		}
	})
	v.collection = newDropDown(a.win, nil, func(s string) {
		if !v.updating {
			v.updateProfile(func(p *space.Profile) { p.SceneCollection = s })
		}
	})
	v.pinSel = newDropDown(a.win, nil, func(label string) {
		if v.updating {
			return
		}
		ver := v.pinMap[label]
		v.updateProfile(func(p *space.Profile) { p.OBSVersion = ver })
		v.syncedFor = ""
		v.refreshEditor()
	})
	newProfileBtn := widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() { v.createOBSItem(false) })
	newCollectionBtn := widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() { v.createOBSItem(true) })

	form := widget.NewForm(
		widget.NewFormItem(T("main.name", "Name"), v.nameEntry),
		widget.NewFormItem(T("main.obsprofile", "OBS profile"), container.NewBorder(nil, nil, nil, newProfileBtn, v.obsProfile.Object())),
		widget.NewFormItem(T("main.collection", "Scene collection"), container.NewBorder(nil, nil, nil, newCollectionBtn, v.collection.Object())),
		widget.NewFormItem(T("main.obsversion", "OBS version"), v.pinSel.Object()),
	)

	v.plugins = container.NewVBox()
	v.catalogBtn = widget.NewButtonWithIcon(T("main.plugins.refresh", "Refresh catalog"), theme.ViewRefreshIcon(), v.refreshCatalog)
	v.catalogBtn.Importance = widget.LowImportance
	v.expandBtn = widget.NewButtonWithIcon("", theme.MenuExpandIcon(), func() {
		v.pluginsExpanded = !v.pluginsExpanded
		v.refreshPlugins()
	})
	v.expandBtn.Importance = widget.LowImportance
	pluginHeader := container.NewBorder(nil, nil,
		widget.NewLabelWithStyle(T("main.plugins", "Plugins"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(v.catalogBtn, v.expandBtn))

	v.assetsPath = widget.NewLabel("")
	v.assetsPath.Truncation = fyne.TextTruncateEllipsis
	v.mediaWarning = widget.NewLabel("")
	v.mediaWarning.Importance = widget.WarningImportance
	v.mediaWarning.Hide()
	assetsBox := container.NewVBox(
		widget.NewLabelWithStyle(T("main.assets", "Assets folder"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(T("main.assets.help", "Store images, videos and other media used in your scenes here. Paths are adjusted automatically when the profile is used on another computer.")),
		v.assetsPath,
		container.NewHBox(
			widget.NewButtonWithIcon(T("main.assets.open", "Open folder"), theme.FolderOpenIcon(), func() { a.openPath(a.space.AssetsDir()) }),
			widget.NewButtonWithIcon(T("main.assets.collect", "Collect media"), theme.DownloadIcon(), v.collectMedia),
			widget.NewButtonWithIcon(T("main.assets.folders", "Media folders..."), theme.FolderIcon(), a.showMediaFolders),
		),
		v.mediaWarning,
	)
	for _, o := range assetsBox.Objects {
		if l, ok := o.(*widget.Label); ok && l != v.assetsPath {
			l.Wrapping = fyne.TextWrapWord
		}
	}

	v.editor = container.NewVBox(form, widget.NewSeparator(), pluginHeader, v.plugins, widget.NewSeparator(), assetsBox)
	v.emptyHint = container.NewCenter(widget.NewLabel(T("main.noprofile", "Create a launch profile with the + button.")))
	v.editorScroll = container.NewVScroll(container.NewPadded(v.editor))
	right := container.NewStack(v.editorScroll, v.emptyHint)

	split := container.NewHSplit(left, right)
	split.Offset = 0.3

	// Bottom bar.
	exitBtn := widget.NewButtonWithIcon(T("main.exit", "Exit"), theme.LogoutIcon(), a.quit)
	transferBtn := widget.NewButtonWithIcon(T("main.transfer", "Import / Export"), theme.UploadIcon(), a.showTransferDialog)
	v.guestBtn = widget.NewButtonWithIcon(T("main.guest", "Guest"), theme.LoginIcon(), a.showGuestDialog)
	v.versionSel = newDropDown(a.win, nil, v.onVersionSelected)
	v.versionSel.PlaceHolder = T("main.version.none", "No OBS version")
	v.versionSel.Refresh()
	v.startBtn = widget.NewButtonWithIcon(T("main.start", "Start OBS"), theme.MediaPlayIcon(), a.startSelected)
	v.startBtn.Importance = widget.HighImportance
	// The release page of the selected version credits the OBS project and
	// holds the changelog.
	v.releaseBtn = a.linkButton("")
	v.releaseBtn.OnTapped = func() {
		if obs, ok := a.selectedOBS(); ok {
			a.openURL(a.releasePage(obs))
		}
	}
	v.releaseBtn.Disable()
	bottom := container.NewHBox(
		exitBtn,
		layout.NewSpacer(),
		transferBtn, v.guestBtn,
		layout.NewSpacer(),
		widget.NewLabel(T("main.version", "OBS version")),
		v.releaseBtn,
		container.NewGridWrap(fyne.NewSize(220, v.startBtn.MinSize().Height), v.versionSel.Object()),
		v.startBtn,
	)

	v.banners = container.NewVBox()
	v.root = container.NewBorder(v.banners, container.NewPadded(bottom), nil, nil, split)
	return v
}

func (v *mainView) refreshAll() {
	v.refreshBanners()
	v.refreshList()
	v.refreshEditor()
	v.refreshVersions()
}

func (v *mainView) refreshList() {
	v.updating = true
	defer func() { v.updating = false }()
	v.list.Refresh()
	if i := v.a.profileIndex(v.a.selected); i >= 0 {
		v.list.Select(i)
	} else {
		v.list.UnselectAll()
	}
}

func (v *mainView) refreshEditor() {
	a := v.a
	p, ok := a.currentProfile()
	if !ok {
		v.editor.Hide()
		v.emptyHint.Show()
		v.startBtn.Disable()
		return
	}
	v.emptyHint.Hide()
	v.editor.Show()
	v.startBtn.Enable()

	v.updating = true
	defer func() { v.updating = false }()
	v.nameEntry.SetText(p.Name)

	root := a.space.OBS()
	var profNames, colNames []string
	if ps, err := root.Profiles(); err == nil {
		for _, x := range ps {
			profNames = append(profNames, x.Name)
		}
	}
	if cs, err := root.SceneCollections(); err == nil {
		for _, x := range cs {
			colNames = append(colNames, x.Name)
		}
	}
	// Names that do not exist yet are created on start; keep them visible.
	profNames = withValue(profNames, p.OBSProfile)
	colNames = withValue(colNames, p.SceneCollection)
	v.obsProfile.Options = profNames
	v.obsProfile.SetSelected(p.OBSProfile)
	v.collection.Options = colNames
	v.collection.SetSelected(p.SceneCollection)
	v.assetsPath.SetText(a.space.AssetsDir())
	v.refreshMediaWarning()
	v.refreshPin(p)
	v.refreshPluginsLocked(p)
}

// refreshPin fills the OBS version selector of the profile editor. When
// the profile has just been selected, its version (pinned, or that of its
// last start) is selected at the bottom if it is installed.
func (v *mainView) refreshPin(p space.Profile) {
	a := v.a
	followLabel := T("main.obsversion.last.none", "Last start")
	last := p.StartOBSVersion
	if last == "" {
		last = p.LastOBSVersion
	}
	if last != "" {
		followLabel = Tf("main.obsversion.last", "Last start ({{.Version}})", map[string]any{"Version": displayVersion(last)})
	}
	v.pinMap = map[string]string{followLabel: ""}
	opts := []string{followLabel}
	selected := followLabel
	installed := false
	want := p.StartVersion()
	wantInstalled := false
	for _, inst := range a.installed {
		ver := inst.Version.String()
		label := inst.Version.Display()
		v.pinMap[label] = ver
		opts = append(opts, label)
		if ver == p.OBSVersion {
			selected = label
			installed = true
		}
		if ver == want {
			wantInstalled = true
		}
	}
	if p.OBSVersion != "" && !installed {
		label := Tf("main.obsversion.missing", "{{.Version}} (not installed)", map[string]any{"Version": displayVersion(p.OBSVersion)})
		v.pinMap[label] = p.OBSVersion
		opts = append(opts, label)
		selected = label
	}
	v.pinSel.Options = opts
	v.pinSel.SetSelected(selected)

	if v.syncedFor != p.ID {
		v.syncedFor = p.ID
		// A pinned version that is not installed is downloaded when OBS
		// is started; a remembered version of a profile that is not
		// pinned is not, because it may have been removed on purpose.
		pending := ""
		if p.OBSVersion != "" && !wantInstalled {
			pending = p.OBSVersion
		}
		if wantInstalled && a.st.SelectedVersion != want {
			a.st.SelectedVersion = want
			a.saveState()
		}
		v.pending = pending
		v.refreshVersions()
	}
}

func withValue(list []string, v string) []string {
	if v == "" {
		return list
	}
	for _, s := range list {
		if s == v {
			return list
		}
	}
	return append(list, v)
}

// refreshPlugins rebuilds the plugin check boxes from the catalog.
func (v *mainView) refreshPlugins() {
	p, ok := v.a.currentProfile()
	if !ok {
		return
	}
	v.updating = true
	defer func() { v.updating = false }()
	v.refreshPluginsLocked(p)
}

func (v *mainView) refreshPluginsLocked(p space.Profile) {
	a := v.a
	// Refreshing only makes sense for catalogs that are loaded from the
	// network.
	if len(a.st.ExtraCatalogs) > 0 || !a.st.OfflineCatalog {
		v.catalogBtn.Show()
	} else {
		v.catalogBtn.Hide()
	}
	platform := a.svc.Runtimes.Backend.PluginPlatform()
	obs, haveOBS := a.selectedOBS()
	selected := map[string]bool{}
	for _, id := range p.Plugins {
		selected[id] = true
	}
	if !v.pluginsExpanded {
		v.expandBtn.SetText(T("main.plugins.expand", "Show all plugins"))
		v.expandBtn.SetIcon(theme.MenuExpandIcon())
		v.plugins.Objects = v.compactPlugins(p, selected, platform, obs, haveOBS)
		v.plugins.Refresh()
		return
	}
	v.expandBtn.SetText(T("main.plugins.collapse", "Show active plugins only"))
	v.expandBtn.SetIcon(theme.MenuDropUpIcon())
	v.pluginRows = map[string]fyne.CanvasObject{}
	cat := a.svc.Catalog()
	var objs []fyne.CanvasObject
	known := map[string]bool{}
	for _, e := range cat.Plugins {
		if !e.Supports(platform) {
			if selected[e.ID] {
				// Selected on another system, for example in an imported
				// profile: it stays in the profile for use there.
				known[e.ID] = true
				note := widget.NewLabel(Tf("main.plugins.othersystem",
					"Only available for {{.Systems}}. The plugin stays in the launch profile and is loaded when the profile is started there.",
					map[string]any{"Systems": e.SystemNames()}))
				note.Wrapping = fyne.TextWrapWord
				note.Importance = widget.WarningImportance
				row := container.NewVBox(v.pluginRow(e, true), note)
				v.pluginRows[e.ID] = row
				objs = append(objs, row)
			}
			continue
		}
		known[e.ID] = true
		row := v.pluginRow(e, selected[e.ID])
		if selected[e.ID] && haveOBS {
			row = container.NewVBox(row, v.pluginVersionRow(e, p, platform, obs))
		}
		v.pluginRows[e.ID] = row
		objs = append(objs, row)
	}
	// Plugins selected earlier but no longer listed stay visible so that
	// they can be deselected.
	var orphans []string
	for id := range selected {
		if !known[id] && !strings.HasPrefix(id, plugin.LocalIDPrefix) && !strings.HasPrefix(id, plugin.CustomIDPrefix) {
			orphans = append(orphans, id)
		}
	}
	sort.Strings(orphans)
	for _, id := range orphans {
		e := plugin.Entry{ID: id, Name: id}
		row := v.pluginRow(e, true)
		v.pluginRows[id] = row
		objs = append(objs, row, widget.NewLabel(T("main.plugins.orphan", "This plugin is no longer listed in the catalog.")))
	}
	if len(objs) == 0 {
		hint := widget.NewLabel(T("main.plugins.empty", "No plugins are available for this platform. The plugin catalog is built into StudioLauncher and grows with new releases; further catalogs can be added in the settings."))
		hint.Wrapping = fyne.TextWrapWord
		objs = append(objs, hint)
	}
	if local := a.svc.LocalPlugins(); len(local) > 0 {
		help := widget.NewLabel(T("main.plugins.local.help", "Installed on this computer by other software, for example the Stream Deck software. They are loaded by default."))
		help.Wrapping = fyne.TextWrapWord
		objs = append(objs, widget.NewSeparator(),
			widget.NewLabelWithStyle(T("main.plugins.local", "Plugins on this computer"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			help)
		for _, lp := range local {
			row := v.localPluginRow(lp, p.LocalEnabled(lp.ID))
			v.pluginRows[lp.ID] = row
			objs = append(objs, row)
		}
	}
	objs = append(objs, v.customRows(p, selected)...)
	v.plugins.Objects = objs
	v.plugins.Refresh()
}

// compactPlugins lists the active plugins of p, one line each with the
// version that will be used. Choosing a line opens the full list at that
// plugin.
func (v *mainView) compactPlugins(p space.Profile, selected map[string]bool, platform string, obs obsver.Version, haveOBS bool) []fyne.CanvasObject {
	a := v.a
	type item struct{ key, label string }
	var items []item
	cat := a.svc.Catalog()
	for _, id := range p.Plugins {
		switch {
		case strings.HasPrefix(id, plugin.CustomIDPrefix):
			if c, err := a.svc.Custom.Get(strings.TrimPrefix(id, plugin.CustomIDPrefix)); err == nil {
				items = append(items, item{id, Tf("main.plugins.compact.custom", "{{.Name}} (custom plugin)", map[string]any{"Name": c.Name})})
			}
		case strings.HasPrefix(id, plugin.LocalIDPrefix):
		default:
			e, ok := cat.Find(id)
			if !ok {
				items = append(items, item{id, id})
				continue
			}
			label := e.Name
			if !e.Supports(platform) {
				items = append(items, item{id, Tf("main.plugins.compact.othersystem", "{{.Name}} (only {{.Systems}})",
					map[string]any{"Name": e.Name, "Systems": e.SystemNames()})})
				continue
			}
			if haveOBS {
				version := ""
				if pin := p.PluginVersions[id]; pin != "" {
					version = pin
				} else if c, ok := e.Best(platform, obs); ok {
					version = c.Release.Version
				}
				switch {
				case version != "":
					label += " " + version
				case platform == plugin.PlatformFlatpak:
					// The installed build is kept; its version is
					// known only to Flatpak.
				default:
					label = Tf("main.plugins.compact.none", "{{.Name}} (no version for OBS {{.OBS}})", map[string]any{"Name": e.Name, "OBS": obs.String()})
				}
			}
			items = append(items, item{id, label})
		}
	}
	for _, lp := range a.svc.LocalPlugins() {
		if p.LocalEnabled(lp.ID) {
			items = append(items, item{lp.ID, Tf("main.plugins.compact.local", "{{.Name}} (on this computer)", map[string]any{"Name": lp.Name})})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return strings.ToLower(items[i].label) < strings.ToLower(items[j].label) })
	if len(items) == 0 {
		l := widget.NewLabel(T("main.plugins.compact.empty", "No plugins are active. \"Show all plugins\" lists the available ones."))
		l.Wrapping = fyne.TextWrapWord
		return []fyne.CanvasObject{l}
	}
	objs := make([]fyne.CanvasObject, 0, len(items))
	for _, it := range items {
		key := it.key
		b := widget.NewButtonWithIcon(it.label, theme.ConfirmIcon(), func() { v.expandTo(key) })
		b.Alignment = widget.ButtonAlignLeading
		b.Importance = widget.LowImportance
		objs = append(objs, b)
	}
	return objs
}

// expandTo opens the full plugin list and scrolls to the plugin key.
func (v *mainView) expandTo(key string) {
	v.pluginsExpanded = true
	v.refreshPlugins()
	v.editorScroll.Refresh()
	fyne.Do(func() {
		row, ok := v.pluginRows[key]
		if !ok {
			return
		}
		d := fyne.CurrentApp().Driver()
		top := d.AbsolutePositionForObject(v.editorScroll.Content).Y
		y := d.AbsolutePositionForObject(row).Y - top - theme.Padding()
		v.editorScroll.ScrollToOffset(fyne.NewPos(0, max(0, y)))
	})
}

func (v *mainView) pluginRow(e plugin.Entry, checked bool) fyne.CanvasObject {
	label := e.Name
	if e.Author != "" {
		label = fmt.Sprintf("%s (%s)", e.Name, e.Author)
	}
	id := e.ID
	check := widget.NewCheck(label, func(on bool) {
		if v.updating {
			return
		}
		v.updateProfile(func(p *space.Profile) {
			out := p.Plugins[:0:0]
			for _, x := range p.Plugins {
				if x != id {
					out = append(out, x)
				}
			}
			if on {
				out = append(out, id)
			}
			p.Plugins = out
		})
		// The version selector is only shown for selected plugins.
		fyne.Do(v.refreshPlugins)
	})
	check.SetChecked(checked)
	// The link after the name credits the authors: it opens the project
	// page of the plugin (repository or forum thread) in the browser.
	var head fyne.CanvasObject = check
	if webLink(e.Homepage) {
		head = container.NewHBox(check, v.a.linkButton(e.Homepage))
	}
	desc := e.Text(currentLanguage())
	if desc == "" {
		return head
	}
	d := widget.NewLabel(desc)
	d.Wrapping = fyne.TextWrapWord
	d.TextStyle = fyne.TextStyle{Italic: true}
	return container.NewVBox(head, container.NewPadded(d))
}

// pluginVersionRow offers the releases of a selected plugin. The first
// option selects the newest release that the catalog lists as compatible
// with the OBS version chosen in the bottom bar; the other options pin a
// release in the profile, including releases not listed as compatible.
//
// Flatpak extensions: the options are the releases the catalog lists with
// a Flathub build, plus the versions that were deployed on this computer
// (see obsruntime.FlatpakBackend).
func (v *mainView) pluginVersionRow(e plugin.Entry, p space.Profile, platform string, obs obsver.Version) fyne.CanvasObject {
	flatpak := platform == plugin.PlatformFlatpak
	choices := e.Choices(platform, obs)
	if flatpak {
		listed := map[string]bool{}
		for _, c := range choices {
			listed[c.Release.Version] = true
		}
		for _, ver := range v.a.svc.Runtimes.ExtensionVersions(e.FlatpakRef()) {
			if !listed[ver] {
				choices = append(choices, plugin.Choice{Candidate: plugin.Candidate{Entry: e, Release: plugin.Release{Version: ver}}, Compatible: true})
			}
		}
		sort.SliceStable(choices, func(i, j int) bool { return pluginVersionAfter(choices[i].Release.Version, choices[j].Release.Version) })
	}
	values := map[string]string{}
	auto := T("main.plugins.version.auto.none", "Automatic (no compatible version)")
	if flatpak {
		auto = T("main.plugins.version.auto.keep", "Automatic (keep the installed version)")
	}
	best, hasBest := e.Best(platform, obs)
	if hasBest {
		auto = Tf("main.plugins.version.auto", "Automatic ({{.Version}})", map[string]any{"Version": best.Release.Version})
	}
	opts := []string{auto}
	values[auto] = ""
	selected := auto
	pinned := p.PluginVersions[e.ID]
	pinnedListed := pinned == ""
	for _, c := range choices {
		label := c.Release.Version
		if !c.Compatible {
			label = Tf("main.plugins.version.incompatible", "{{.Version}} - not listed for OBS {{.OBS}}",
				map[string]any{"Version": c.Release.Version, "OBS": obs.String()})
		}
		opts = append(opts, label)
		values[label] = c.Release.Version
		if c.Release.Version == pinned {
			selected, pinnedListed = label, true
		}
	}
	if !pinnedListed {
		// Pinned releases that dropped out of the catalog can still be
		// used when they are installed.
		label := Tf("main.plugins.version.installed", "{{.Version}} - no longer listed", map[string]any{"Version": pinned})
		if flatpak {
			label = Tf("main.plugins.version.nobuild", "{{.Version}} - no Flathub build known", map[string]any{"Version": pinned})
		}
		opts = append(opts, label)
		values[label] = pinned
		selected = label
	}

	id := e.ID
	sel := newDropDown(v.a.win, opts, func(label string) {
		if v.updating {
			return
		}
		version := values[label]
		v.updateProfile(func(p *space.Profile) {
			if version == "" {
				delete(p.PluginVersions, id)
				return
			}
			if p.PluginVersions == nil {
				p.PluginVersions = map[string]string{}
			}
			p.PluginVersions[id] = version
		})
		fyne.Do(v.refreshPlugins)
	})
	sel.SetSelected(selected)

	row := container.NewBorder(nil, nil, widget.NewLabel(T("main.plugins.version", "Version")), nil,
		container.NewGridWrap(fyne.NewSize(300, sel.Object().MinSize().Height), sel.Object()))
	var hint string
	switch {
	case pinned != "" && selected != auto:
		for _, c := range choices {
			if c.Release.Version == pinned && !c.Compatible {
				hint = T("main.plugins.version.warn", "This version is not listed as compatible with the selected OBS version. OBS may refuse to load it.")
			}
		}
	case !hasBest && selected == auto && !flatpak:
		hint = T("main.plugins.version.none", "No release is listed for the selected OBS version. The plugin is skipped unless a version is chosen.")
	}
	if hint == "" {
		return container.NewPadded(row)
	}
	l := widget.NewLabel(hint)
	l.Wrapping = fyne.TextWrapWord
	l.Importance = widget.WarningImportance
	return container.NewPadded(container.NewVBox(row, l))
}

// localPluginRow is a check box for a plugin installed system wide.
func (v *mainView) localPluginRow(lp plugin.Installed, enabled bool) fyne.CanvasObject {
	id := lp.ID
	check := widget.NewCheck(lp.Name, func(on bool) {
		if v.updating {
			return
		}
		v.updateProfile(func(p *space.Profile) {
			out := p.DisabledLocal[:0:0]
			for _, x := range p.DisabledLocal {
				if x != id {
					out = append(out, x)
				}
			}
			if !on {
				out = append(out, id)
			}
			p.DisabledLocal = out
		})
	})
	check.SetChecked(enabled)
	return check
}

// refreshVersions fills the version selector with installed versions and
// newer versions that can be downloaded.
func (v *mainView) refreshVersions() {
	a := v.a
	// May run inside refreshEditor, which also suppresses callbacks.
	prev := v.updating
	v.updating = true
	defer func() { v.updating = prev }()
	v.versionMap = map[string]versionChoice{}
	var opts []string
	installed := map[string]bool{}
	for i := range a.installed {
		inst := a.installed[i]
		label := inst.Version.Display()
		if inst.Version.Prerelease() {
			label += " (" + T("version.beta", "pre-release") + ")"
		}
		installed[inst.Version.String()] = true
		v.versionMap[label] = versionChoice{installed: &inst}
		opts = append(opts, label)
	}
	if v.pending != "" {
		label := Tf("version.pending", "{{.Version}} (will be downloaded)", map[string]any{"Version": displayVersion(v.pending)})
		v.versionMap[label] = versionChoice{pending: true}
		opts = append([]string{label}, opts...)
	}
	disabled := map[string]bool{}
	for i := range a.available {
		av := a.available[i]
		if installed[av.Version.String()] || av.Version.String() == v.pending {
			continue
		}
		label := Tf("version.download", "{{.Version}} - download", map[string]any{"Version": av.Version.Display()})
		if av.Unavailable {
			label = versionLabel(av)
			disabled[label] = true
		}
		v.versionMap[label] = versionChoice{available: &av}
		opts = append(opts, label)
	}
	v.versionSel.Options = opts
	v.versionSel.Disabled = disabled
	v.versionSel.ClearSelected()
	for label, c := range v.versionMap {
		if (v.pending != "" && c.pending) || (v.pending == "" && c.installed != nil && c.installed.Version.String() == a.st.SelectedVersion) {
			v.versionSel.SetSelected(label)
		}
	}
	v.versionSel.Refresh()
	v.refreshReleaseLink()
}

// refreshReleaseLink enables the link to the release page when an OBS
// version is selected.
func (v *mainView) refreshReleaseLink() {
	if v.releaseBtn == nil {
		return
	}
	if _, ok := v.a.selectedOBS(); ok {
		v.releaseBtn.Enable()
	} else {
		v.releaseBtn.Disable()
	}
}

func (v *mainView) onVersionSelected(label string) {
	if v.updating {
		return
	}
	a := v.a
	c, ok := v.versionMap[label]
	if !ok {
		return
	}
	if c.pending {
		return
	}
	v.pending = ""
	if c.installed != nil {
		a.st.SelectedVersion = c.installed.Version.String()
		a.saveState()
		v.refreshReleaseLink()
		// Plugin compatibility depends on the OBS version.
		v.refreshPlugins()
		return
	}
	av := *c.available
	v.refreshVersions() // revert the visible selection until installed
	a.showQuestion(T("version.install.title", "Download OBS Studio"),
		Tf("version.install.msg", "OBS Studio {{.Version}} is not installed yet. Download it now?", map[string]any{"Version": av.Version.Display()}),
		func(ok bool) {
			if ok {
				a.installVersion(av, nil)
			}
		}, a.win)
}

// refreshUpdateBanner is called when the list of available versions changes.
func (v *mainView) refreshUpdateBanner() { v.refreshBanners() }

func (v *mainView) refreshBanners() {
	a := v.a
	var objs []fyne.CanvasObject
	if a.space.IsGuest() {
		label := widget.NewLabel(T("guest.banner", "Guest mode: OBS uses the guest's profiles. Your own profiles are not affected."))
		label.Wrapping = fyne.TextWrapWord
		end := widget.NewButtonWithIcon(T("guest.end", "End guest mode"), theme.LogoutIcon(), func() { a.offerGuestCleanup(true) })
		objs = append(objs, bannerRow(theme.AccountIcon(), label, end))
		v.guestBtn.Disable()
	} else {
		v.guestBtn.Enable()
	}
	if up, ok := a.updateCandidate(); ok {
		label := widget.NewLabel(Tf("update.banner", "OBS Studio {{.Version}} is available.", map[string]any{"Version": up.Version.String()}))
		install := widget.NewButtonWithIcon(T("update.install", "Update now"), theme.DownloadIcon(), func() {
			a.installVersion(up, nil)
		})
		install.Importance = widget.HighImportance
		later := widget.NewButton(T("update.later", "Later"), func() {
			a.st.DismissedUpdate = up.Version.String()
			a.saveState()
			v.refreshBanners()
		})
		objs = append(objs, bannerRow(theme.InfoIcon(), label, container.NewHBox(install, later)))
	}
	v.banners.Objects = objs
	v.banners.Refresh()
}

func bannerRow(icon fyne.Resource, text fyne.CanvasObject, actions fyne.CanvasObject) fyne.CanvasObject {
	return container.NewPadded(container.NewBorder(nil, widget.NewSeparator(), widget.NewIcon(icon), actions, text))
}

// updateProfile applies fn to the selected profile and saves the list.
func (v *mainView) updateProfile(fn func(p *space.Profile)) {
	a := v.a
	i := a.profileIndex(a.selected)
	if i < 0 {
		return
	}
	fn(&a.profiles[i])
	a.saveProfiles()
}

func (v *mainView) addProfile() {
	a := v.a
	entry := widget.NewEntry()
	entry.SetPlaceHolder(T("profile.new.placeholder", "e.g. Twitch stream"))
	dialog.ShowForm(T("profile.new.title", "New launch profile"), T("common.create", "Create"), T("common.cancel", "Cancel"),
		[]*widget.FormItem{widget.NewFormItem(T("main.name", "Name"), entry)},
		func(ok bool) {
			name := strings.TrimSpace(entry.Text)
			if !ok || name == "" {
				return
			}
			p := space.NewProfile(name, name, name)
			a.profiles = append(a.profiles, p)
			a.selected = p.ID
			a.saveProfiles()
			v.refreshAll()
		}, a.win)
}

func (v *mainView) duplicateProfile() {
	a := v.a
	p, ok := a.currentProfile()
	if !ok {
		return
	}
	cp := space.NewProfile(Tf("profile.copy", "{{.Name}} (copy)", map[string]any{"Name": p.Name}), p.OBSProfile, p.SceneCollection)
	cp.Plugins = append([]string{}, p.Plugins...)
	if len(p.PluginVersions) > 0 {
		cp.PluginVersions = make(map[string]string, len(p.PluginVersions))
		for k, val := range p.PluginVersions {
			cp.PluginVersions[k] = val
		}
	}
	cp.DisabledLocal = append([]string(nil), p.DisabledLocal...)
	cp.OBSVersion = p.OBSVersion
	a.profiles = append(a.profiles, cp)
	a.selected = cp.ID
	a.saveProfiles()
	v.refreshAll()
}

func (v *mainView) deleteProfile() {
	a := v.a
	p, ok := a.currentProfile()
	if !ok {
		return
	}
	d := a.newQuestion(T("profile.delete.title", "Delete launch profile"),
		Tf("profile.delete.msg", "Delete the launch profile \"{{.Name}}\"? The OBS profile and scene collection it uses are kept.", map[string]any{"Name": p.Name}),
		func(ok bool) {
			if !ok {
				return
			}
			i := a.profileIndex(p.ID)
			a.profiles = append(a.profiles[:i], a.profiles[i+1:]...)
			a.selected = ""
			if len(a.profiles) > 0 {
				a.selected = a.profiles[0].ID
			}
			a.saveProfiles()
			v.refreshAll()
		}, a.win)
	d.SetConfirmImportance(widget.DangerImportance)
	d.Show()
}

// createOBSItem asks for a name and creates an OBS profile or scene
// collection in the current space.
func (v *mainView) createOBSItem(collection bool) {
	a := v.a
	title := T("obsprofile.new.title", "New OBS profile")
	if collection {
		title = T("collection.new.title", "New scene collection")
	}
	entry := widget.NewEntry()
	dialog.ShowForm(title, T("common.create", "Create"), T("common.cancel", "Cancel"),
		[]*widget.FormItem{widget.NewFormItem(T("main.name", "Name"), entry)},
		func(ok bool) {
			name := strings.TrimSpace(entry.Text)
			if !ok || name == "" {
				return
			}
			var err error
			if collection {
				_, err = a.space.OBS().EnsureSceneCollection(name)
				v.updateProfile(func(p *space.Profile) { p.SceneCollection = name })
			} else {
				_, err = a.space.OBS().EnsureProfile(name)
				v.updateProfile(func(p *space.Profile) { p.OBSProfile = name })
			}
			if err != nil {
				a.showError(err)
			}
			v.refreshEditor()
		}, a.win)
}

func (v *mainView) refreshCatalog() {
	a := v.a
	pd := newProgressDialog(a.win, T("catalog.title", "Plugin catalog"), T("catalog.loading", "Loading the plugin catalog..."))
	go func() {
		err := a.svc.RefreshCatalog(pd.Context(), a.st.ExtraCatalogs, !a.st.OfflineCatalog)
		pd.Close()
		fyne.Do(func() {
			v.refreshPlugins()
			if err != nil {
				a.showInfo(T("catalog.title", "Plugin catalog"),
					T("catalog.partial", "Not all catalog sources could be reached. Plugins from the remaining sources are shown."))
			}
		})
	}()
}

func (v *mainView) collectMedia() {
	a := v.a
	p, ok := a.currentProfile()
	if !ok {
		return
	}
	if a.running != nil {
		a.showInfo(T("collect.title", "Collect media"), T("backup.running", "Please close OBS first."))
		return
	}
	pd := newBlockingProgressDialog(a.win, T("collect.title", "Collect media"), T("collect.running", "Copying media into the assets folder..."))
	sp := a.space
	go func() {
		st, err := a.svc.CollectMedia(sp, p.SceneCollection)
		pd.Close()
		fyne.Do(func() {
			if err != nil {
				a.showError(fmt.Errorf("%s: %w", T("collect.failed", "Collecting media failed"), err))
				return
			}
			msg := T("collect.none", "All media of the scene collection are in the assets folder or in media folders already; nothing was copied.")
			if st.Items > 0 {
				msg = mediaStatsText(st) + "\n\n" + T("collect.done.paths", "The scene collection now refers to the copies; the originals are unchanged.")
			}
			a.showInfo(T("collect.title", "Collect media"), msg)
		})
	}()
}

// mediaStatsText describes copied media.
func mediaStatsText(st launch.MediaStats) string {
	return Tf("collect.done.stats", "{{.Files}} files ({{.Size}}) were copied into the assets folder.",
		map[string]any{"Files": st.Files, "Size": fsutil.HumanSize(st.Bytes)})
}

// pluginVersionAfter orders plugin versions newest first; versions that
// are no version numbers come last.
func pluginVersionAfter(a, b string) bool {
	va, errA := obsver.Parse(a)
	vb, errB := obsver.Parse(b)
	switch {
	case errA == nil && errB == nil:
		return vb.Less(va)
	case errA != nil && errB != nil:
		return a > b
	default:
		return errA == nil
	}
}
