package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/sysobs"
)

// found is an installed OBS together with the analysis of its plugins.
type found struct {
	inst    sysobs.Installation
	plugins []sysobs.Plugin
}

func installationLabel(i sysobs.Installation) string {
	version := i.Version
	if version == "" {
		version = T("sysimport.version.unknown", "unknown version")
	}
	switch i.Kind {
	case sysobs.KindFlatpak:
		return Tf("sysimport.kind.flatpak", "OBS Studio {{.Version}} from Flathub", map[string]any{"Version": version})
	case sysobs.KindNative:
		return Tf("sysimport.kind.native", "OBS Studio {{.Version}} from the package manager", map[string]any{"Version": version})
	}
	return Tf("sysimport.kind.windows", "Installed OBS Studio {{.Version}}", map[string]any{"Version": version})
}

func pluginLine(p sysobs.Plugin) string {
	switch p.Group {
	case sysobs.GroupCatalog:
		return Tf("sysimport.plugin.catalog", "{{.Name}} – from the plugin catalog (verified download)", map[string]any{"Name": p.Name()})
	case sysobs.GroupCustom:
		return Tf("sysimport.plugin.custom", "{{.Name}} – taken over as custom plugin", map[string]any{"Name": p.Name()})
	case sysobs.GroupSystemWide:
		return Tf("sysimport.plugin.systemwide", "{{.Name}} – installed on this computer, loaded automatically", map[string]any{"Name": p.Name()})
	}
	return Tf("sysimport.plugin.unavailable", "{{.Name}} – cannot be taken over (installed by the package manager or not in the catalog)", map[string]any{"Name": p.Name()})
}

// showSystemImport takes over a regularly installed OBS: its profiles,
// scene collections, plugin settings, plugins and optionally its media.
func (a *App) showSystemImport() {
	if a.running != nil {
		a.showInfo(T("sysimport.title", "Take over installed OBS"), T("backup.running", "Please close OBS first."))
		return
	}
	pd := newProgressDialog(a.win, T("sysimport.title", "Take over installed OBS"), T("sysimport.searching", "Looking for an installed OBS Studio..."))
	go func() {
		var all []found
		for _, i := range sysobs.Detect() {
			all = append(all, found{inst: i, plugins: a.svc.SystemPlugins(i)})
		}
		pd.Close()
		fyne.Do(func() {
			if len(all) == 0 {
				a.showInfo(T("sysimport.title", "Take over installed OBS"),
					T("sysimport.none", "No installed OBS Studio with settings was found on this computer."))
				return
			}
			a.systemImportDialog(all)
		})
	}()
}

func (a *App) systemImportDialog(all []found) {
	cur := 0
	details := widget.NewLabel("")
	details.Wrapping = fyne.TextWrapWord
	pluginBox := container.NewVBox()
	withPlugins := widget.NewCheck(T("sysimport.plugins", "Take over plugins"), nil)
	withPlugins.SetChecked(true)
	withMedia, withMediaRow := wrappedCheck(T("sysimport.media", "Copy media used by the scenes into the assets folder and adjust the paths"), nil)
	mediaHelp := widget.NewLabel(T("sysimport.media.help",
		"Not needed on this computer: the media stay where they are and keep working. Exports and full backups include them anyway. Large media collections can be registered as media folders instead."))
	mediaHelp.Wrapping = fyne.TextWrapWord
	download := widget.NewCheck("", nil)
	versionNote := widget.NewLabel("")
	versionNote.Wrapping = fyne.TextWrapWord

	var downloadAv *obsruntime.Available
	show := func() {
		f := all[cur]
		profiles, collections, prof, col := f.inst.Summary()
		text := Tf("sysimport.details", "Settings: {{.Path}}\n{{.Profiles}} OBS profiles, {{.Collections}} scene collections; last used: profile \"{{.Profile}}\" with \"{{.Collection}}\".",
			map[string]any{"Path": string(f.inst.Config), "Profiles": profiles, "Collections": collections, "Profile": prof, "Collection": col})
		details.SetText(text)

		pluginBox.Objects = nil
		if len(f.plugins) == 0 {
			pluginBox.Add(widget.NewLabel(T("sysimport.noplugins", "No additional plugins found.")))
		}
		for _, p := range f.plugins {
			l := widget.NewLabel("• " + pluginLine(p))
			l.Wrapping = fyne.TextWrapWord
			pluginBox.Add(l)
		}
		pluginBox.Refresh()

		downloadAv = nil
		download.Hide()
		versionNote.SetText("")
		v := f.inst.Version
		switch {
		case v == "":
		case a.isInstalled(v):
			versionNote.SetText(Tf("sysimport.version.installed", "OBS {{.Version}} is installed in StudioLauncher and is selected.", map[string]any{"Version": v}))
		default:
			for i := range a.available {
				if a.available[i].Version.String() == v && !a.available[i].Unavailable {
					downloadAv = &a.available[i]
				}
			}
			if downloadAv != nil {
				download.SetText(Tf("sysimport.version.download", "Download OBS {{.Version}} and select it", map[string]any{"Version": v}))
				download.SetChecked(true)
				download.Show()
			} else {
				versionNote.SetText(Tf("sysimport.version.unavailable", "OBS {{.Version}} cannot be downloaded in StudioLauncher; choose another version at the bottom of the main window.", map[string]any{"Version": v}))
			}
		}
	}

	items := []fyne.CanvasObject{}
	if len(all) > 1 {
		var labels []string
		for _, f := range all {
			labels = append(labels, installationLabel(f.inst))
		}
		sel := newDropDown(a.win, labels, func(s string) {
			for i, l := range labels {
				if l == s {
					cur = i
				}
			}
			show()
		})
		sel.SetSelected(labels[0])
		items = append(items, sel.Object())
	} else {
		items = append(items, widget.NewLabelWithStyle(installationLabel(all[0].inst), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	}
	keep := widget.NewLabel(T("sysimport.keep", "Profiles and scene collections that already exist in StudioLauncher are kept; the installed OBS itself is not changed."))
	keep.Wrapping = fyne.TextWrapWord
	items = append(items, details,
		widget.NewLabelWithStyle(T("main.plugins", "Plugins"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), pluginBox,
		widget.NewSeparator(), withPlugins, withMediaRow, mediaHelp, download, versionNote, keep)
	show()

	d := dialog.NewCustomConfirm(T("sysimport.title", "Take over installed OBS"), T("sysimport.start", "Take over"), T("common.cancel", "Cancel"),
		container.NewVScroll(container.NewVBox(items...)), func(ok bool) {
			if !ok {
				return
			}
			var av *obsruntime.Available
			if download.Visible() && download.Checked {
				av = downloadAv
			}
			a.runSystemImport(all[cur].inst, launch.SystemImportOptions{
				Installation: all[cur].inst, Plugins: withPlugins.Checked, CollectMedia: withMedia.Checked,
			}, av)
		}, a.win)
	a.fit(d, 680, 600)
	d.Show()
}

func (a *App) isInstalled(v string) bool {
	_, ok := a.svc.Runtimes.Get(v)
	return ok
}

func (a *App) runSystemImport(inst sysobs.Installation, o launch.SystemImportOptions, av *obsruntime.Available) {
	pd := newBlockingProgressDialog(a.win, T("sysimport.title", "Take over installed OBS"), T("sysimport.running", "Copying profiles, scene collections and plugins..."))
	sp := a.space
	go func() {
		res, err := a.svc.ImportSystem(sp, o)
		pd.Close()
		fyne.Do(func() {
			if err != nil {
				a.showError(fmt.Errorf("%s: %w", T("sysimport.failed", "Taking over OBS failed"), err))
				return
			}
			a.selected = res.Profile.ID
			a.reloadProfiles()
			if a.isInstalled(inst.Version) {
				a.st.SelectedVersion = inst.Version
			}
			a.saveState()
			if a.view != nil {
				a.view.refreshAll()
			}
			lines := []string{Tf("sysimport.done", "The launch profile \"{{.Name}}\" was created.", map[string]any{"Name": res.Profile.Name})}
			if len(res.CatalogPlugins) > 0 {
				lines = append(lines, Tf("sysimport.done.catalog", "Plugins from the catalog: {{.List}}", map[string]any{"List": strings.Join(res.CatalogPlugins, ", ")}))
			}
			if len(res.CustomPlugins) > 0 {
				lines = append(lines, Tf("sysimport.done.custom", "Custom plugins: {{.List}}", map[string]any{"List": strings.Join(res.CustomPlugins, ", ")}))
			}
			if res.Media.Items > 0 {
				lines = append(lines, mediaStatsText(res.Media))
			}
			if len(res.Merge.Skipped) > 0 {
				lines = append(lines, Tf("sysimport.done.skipped", "Already present and kept: {{.List}}", map[string]any{"List": strings.Join(res.Merge.Skipped, ", ")}))
			}
			info := a.newText(T("sysimport.title", "Take over installed OBS"), strings.Join(lines, "\n\n"), a.win)
			info.SetOnClosed(func() {
				if av != nil {
					a.installVersion(*av, func(obsruntime.Installed) { a.showAppropriateView() })
				}
			})
			info.Show()
		})
	}()
}
