package ui

import (
	"fmt"
	"runtime"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/archive"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// customStatus describes what is known about a custom plugin for the OBS
// version selected in the bottom bar. warn marks texts that need attention.
func (a *App) customStatus(c plugin.Custom, obs obsver.Version, haveOBS bool) (text string, warn bool) {
	mods, _ := c.Modules(a.svc.Runtimes.Backend.PluginPlatform())
	switch {
	case len(mods) == 0:
		return T("custom.status.empty", "No plugin file found yet. Place the plugin files in its folder (Manage custom plugins)."), true
	case !haveOBS:
		return "", false
	}
	known, loaded := c.Result(obs)
	switch {
	case known && loaded:
		return Tf("custom.status.loaded", "Loaded by OBS {{.OBS}}.", map[string]any{"OBS": obs.String()}), false
	case known:
		return Tf("custom.status.failed", "OBS {{.OBS}} did not load this plugin last time.", map[string]any{"OBS": obs.String()}), true
	case c.LastLoaded() != "":
		return Tf("custom.status.untested", "Not used with OBS {{.OBS}} yet; last loaded by OBS {{.Last}}.",
			map[string]any{"OBS": obs.String(), "Last": c.LastLoaded()}), false
	}
	return T("custom.status.new", "Not used yet. The first start shows whether OBS loads it."), false
}

// customRows returns the custom plugin section of the plugin list.
func (v *mainView) customRows(p space.Profile, selected map[string]bool) []fyne.CanvasObject {
	a := v.a
	obs, haveOBS := a.selectedOBS()
	list, err := a.svc.Custom.List()
	if err != nil {
		a.showError(err)
	}
	objs := []fyne.CanvasObject{
		widget.NewSeparator(),
		widget.NewLabelWithStyle(T("custom.title", "Custom plugins"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	}
	for _, c := range list {
		key := c.Key()
		check := widget.NewCheck(c.Name, func(on bool) {
			if v.updating {
				return
			}
			v.updateProfile(func(p *space.Profile) {
				out := p.Plugins[:0:0]
				for _, x := range p.Plugins {
					if x != key {
						out = append(out, x)
					}
				}
				if on {
					out = append(out, key)
				}
				p.Plugins = out
			})
		})
		check.SetChecked(selected[key])
		row := []fyne.CanvasObject{check}
		if text, warn := a.customStatus(c, obs, haveOBS); text != "" {
			l := widget.NewLabel(text)
			l.Wrapping = fyne.TextWrapWord
			l.TextStyle = fyne.TextStyle{Italic: true}
			if warn {
				l.Importance = widget.WarningImportance
			}
			row = append(row, container.NewPadded(l))
		}
		rowObj := container.NewVBox(row...)
		v.pluginRows[key] = rowObj
		objs = append(objs, rowObj)
	}
	if len(list) == 0 {
		hint := widget.NewLabel(T("custom.none", "Plugins that are not in the catalog can be added as custom plugins."))
		hint.Wrapping = fyne.TextWrapWord
		objs = append(objs, hint)
	}
	manage := widget.NewButtonWithIcon(T("custom.manage", "Manage custom plugins..."), theme.SettingsIcon(), v.a.showCustomPlugins)
	return append(objs, container.NewHBox(manage))
}

// showCustomPlugins lists the custom plugins with their folders and load
// results and lets the user add, rename and remove them.
func (a *App) showCustomPlugins() {
	help := widget.NewLabel(T("custom.help",
		"Custom plugins are plugins that are not in the catalog. Place the plugin files in the plugin's folder, for example the content of the ZIP archive "+
			"from the plugin's website; StudioLauncher finds the plugin file itself. Custom plugins are not checked: StudioLauncher loads them with every "+
			"OBS version and remembers whether OBS loaded them."))
	help.Wrapping = fyne.TextWrapWord
	if runtime.GOOS == "linux" {
		help.SetText(help.Text + " " + T("custom.help.linux", "On Linux, plugins must be built for OBS from Flathub."))
	}
	rows := container.NewVBox()
	var refresh func()
	refresh = func() {
		list, err := a.svc.Custom.List()
		if err != nil {
			a.showError(err)
		}
		rows.Objects = nil
		for _, c := range list {
			rows.Add(a.customCard(c, refresh))
		}
		if len(list) == 0 {
			rows.Add(widget.NewLabel(T("custom.empty", "No custom plugins yet.")))
		}
		rows.Refresh()
		if a.view != nil {
			a.view.refreshPlugins()
		}
	}
	refresh()
	add := widget.NewButtonWithIcon(T("custom.add", "New custom plugin..."), theme.ContentAddIcon(), func() { a.addCustomPlugin(refresh) })
	add.Importance = widget.HighImportance
	content := container.NewBorder(container.NewVBox(help, widget.NewSeparator()), container.NewHBox(add), nil, nil, container.NewVScroll(rows))
	d := dialog.NewCustom(T("custom.title", "Custom plugins"), T("common.close", "Close"), scrollable(content), a.win)
	a.fit(d, 720, 560)
	d.Show()
}

func (a *App) customCard(c plugin.Custom, refresh func()) fyne.CanvasObject {
	platform := a.svc.Runtimes.Backend.PluginPlatform()
	title := widget.NewLabelWithStyle(c.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	path := widget.NewLabelWithStyle(c.FilesDir(), fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	path.Wrapping = fyne.TextWrapBreak

	var lines []string
	mods, _ := c.Modules(platform)
	if len(mods) == 0 {
		lines = append(lines, T("custom.nofile", "No plugin file found in the folder yet."))
	} else {
		var names []string
		for _, m := range mods {
			names = append(names, m.Module+plugin.BinaryExtension(platform))
		}
		lines = append(lines, Tf("custom.files", "Plugin files: {{.Files}}", map[string]any{"Files": strings.Join(names, ", ")}))
	}
	var ok, failed []string
	for v, loaded := range c.Results {
		if loaded {
			ok = append(ok, v)
		} else {
			failed = append(failed, v)
		}
	}
	sortVersions(ok)
	sortVersions(failed)
	if len(ok) > 0 {
		lines = append(lines, Tf("custom.results.ok", "Loaded by OBS {{.Versions}}", map[string]any{"Versions": strings.Join(ok, ", ")}))
	}
	if len(failed) > 0 {
		lines = append(lines, Tf("custom.results.failed", "Not loaded by OBS {{.Versions}}", map[string]any{"Versions": strings.Join(failed, ", ")}))
	}
	if c.Origin != "" {
		lines = append(lines, Tf("custom.origin", "Taken over from {{.Origin}}", map[string]any{"Origin": c.Origin}))
	}
	info := widget.NewLabel(strings.Join(lines, "\n"))
	info.Wrapping = fyne.TextWrapWord

	open := widget.NewButtonWithIcon(T("main.assets.open", "Open folder"), theme.FolderOpenIcon(), func() { a.openPath(c.FilesDir()) })
	unzip := widget.NewButtonWithIcon(T("custom.unzip", "Extract ZIP..."), theme.DownloadIcon(), func() { a.extractIntoCustom(c, refresh) })
	rename := widget.NewButtonWithIcon(T("custom.rename", "Rename"), theme.DocumentCreateIcon(), func() {
		e := widget.NewEntry()
		e.SetText(c.Name)
		dialog.ShowForm(T("custom.rename", "Rename"), T("common.save", "Save"), T("common.cancel", "Cancel"),
			[]*widget.FormItem{widget.NewFormItem(T("main.name", "Name"), e)}, func(okd bool) {
				if !okd {
					return
				}
				if err := a.svc.Custom.Rename(c.ID, e.Text); err != nil {
					a.showError(err)
				}
				refresh()
			}, a.win)
	})
	remove := widget.NewButtonWithIcon(T("custom.remove", "Remove"), theme.DeleteIcon(), func() {
		a.showQuestion(T("custom.remove", "Remove"),
			Tf("custom.remove.confirm", "Remove the custom plugin \"{{.Name}}\" and delete its folder? Launch profiles no longer load it.", map[string]any{"Name": c.Name}),
			func(yes bool) {
				if !yes {
					return
				}
				if err := a.svc.Custom.Remove(c.ID); err != nil {
					a.showError(err)
					return
				}
				a.dropFromProfiles(c.Key())
				refresh()
			}, a.win)
	})
	remove.Importance = widget.DangerImportance
	buttons := container.NewHBox(open, unzip, rename, remove)
	return widget.NewCard("", "", container.NewVBox(title, path, info, buttons))
}

func sortVersions(vs []string) {
	sort.Slice(vs, func(i, j int) bool {
		a, errA := obsver.Parse(vs[i])
		b, errB := obsver.Parse(vs[j])
		if errA != nil || errB != nil {
			return vs[i] < vs[j]
		}
		return a.Less(b)
	})
}

// addCustomPlugin asks for a name, creates the plugin folder, selects the
// plugin in the current launch profile and opens the folder.
func (a *App) addCustomPlugin(refresh func()) {
	e := widget.NewEntry()
	e.SetPlaceHolder(T("custom.add.placeholder", "e.g. name of the plugin"))
	dialog.ShowForm(T("custom.add", "New custom plugin..."), T("common.create", "Create"), T("common.cancel", "Cancel"),
		[]*widget.FormItem{widget.NewFormItem(T("main.name", "Name"), e)}, func(ok bool) {
			if !ok || strings.TrimSpace(e.Text) == "" {
				return
			}
			c, err := a.svc.Custom.Create(e.Text, "")
			if err != nil {
				a.showError(err)
				return
			}
			if a.view != nil {
				key := c.Key()
				a.view.updateProfile(func(p *space.Profile) { p.Plugins = append(p.Plugins, key) })
			}
			refresh()
			a.showInfo(T("custom.add", "New custom plugin..."), Tf("custom.add.done",
				"The folder for \"{{.Name}}\" is\n{{.Path}}\n\nPlace the plugin files there, for example the content of the plugin's ZIP archive, or use \"Extract ZIP...\". "+
					"Install any further software the plugin needs yourself, as described by its author. The plugin is selected in the current launch profile.",
				map[string]any{"Name": c.Name, "Path": c.FilesDir()}))
			a.openPath(c.FilesDir())
		}, a.win)
}

// extractIntoCustom extracts a ZIP archive chosen by the user into the
// folder of a custom plugin.
func (a *App) extractIntoCustom(c plugin.Custom, refresh func()) {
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
		if err := archive.ExtractZip(path, c.FilesDir()); err != nil {
			a.showError(fmt.Errorf("%s: %w", T("custom.unzip.failed", "The archive could not be extracted"), err))
			return
		}
		refresh()
	}, a.win)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".zip"}))
	a.fit(fd, 760, 520)
	fd.Show()
}

// dropFromProfiles removes a plugin key from all launch profiles of the
// current space.
func (a *App) dropFromProfiles(key string) {
	changed := false
	for i := range a.profiles {
		out := a.profiles[i].Plugins[:0:0]
		for _, x := range a.profiles[i].Plugins {
			if x != key {
				out = append(out, x)
			}
		}
		if len(out) != len(a.profiles[i].Plugins) {
			a.profiles[i].Plugins = out
			changed = true
		}
	}
	if changed {
		a.saveProfiles()
	}
}
