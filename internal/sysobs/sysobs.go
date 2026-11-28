// Package sysobs finds OBS Studio installations that were installed the
// regular way (installer on Windows, distribution package or Flathub on
// Linux) and works out which of their plugins StudioLauncher can take over.
//
// Plugins are sorted into four groups:
//
//   - catalog: the plugin is in the StudioLauncher catalog and is selected
//     in the new launch profile; the launcher downloads a verified release;
//   - custom: the files are copied into a custom plugin;
//   - system wide: plugins in ProgramData (Windows), which the launcher
//     loads anyway;
//   - unavailable: plugins that cannot be moved, for example plugins from
//     distribution packages, which are built against the system libraries
//     and would not work with OBS from Flathub.
//
// Modules that OBS itself ships are recognised by a list of the core
// module names of all OBS versions since 28, extended by the modules of the
// OBS versions installed in the launcher.
package sysobs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// Kind is the way an installation was installed.
type Kind string

// Installation kinds.
const (
	KindWindows Kind = "windows"
	KindNative  Kind = "native"
	KindFlatpak Kind = "flatpak"
)

// Installation is a regularly installed OBS Studio.
type Installation struct {
	Kind Kind
	// Dir is the program folder (Windows) or "" when unknown.
	Dir string
	// Config is the OBS configuration folder ("obs-studio").
	Config obsconfig.Root
	// Version is the OBS version, from the installation or from the
	// newest log file; "" when unknown.
	Version string
	// Loaded are the modules the newest log lists as loaded.
	Loaded map[string]bool
}

// Group sorts the plugins of an installation.
type Group int

// Plugin groups, see the package documentation.
const (
	GroupCatalog Group = iota
	GroupCustom
	GroupSystemWide
	GroupUnavailable
)

// Plugin is a third-party plugin found in an installation.
type Plugin struct {
	Module string
	Group  Group
	// CatalogID is set for GroupCatalog.
	CatalogID   string
	CatalogName string
	// Files maps source paths to paths relative to the new custom plugin
	// folder (GroupCustom).
	Files map[string]string
	// Source is the folder the plugin was found in.
	Source string
	// Loaded reports whether the newest OBS log lists the module as loaded.
	Loaded bool
}

// Name is the display name.
func (p Plugin) Name() string {
	if p.CatalogName != "" {
		return p.CatalogName
	}
	return p.Module
}

// coreModules are the modules OBS Studio ships itself (all platforms, OBS
// 28 and later, including names that were renamed or removed since).
var coreModules = []string{
	"aja", "aja-output-ui", "asio-output-ui", "coreaudio-encoder", "decklink", "decklink-captions",
	"decklink-output-ui", "decklink-ouput-ui", "enc-amf", "frontend-tools", "image-source", //nolint:misspell // historic module name
	"linux-alsa", "linux-capture", "linux-jack", "linux-pipewire", "linux-pulseaudio", "linux-v4l2",
	"mac-avcapture", "mac-capture", "mac-syphon", "mac-videotoolbox", "mac-virtualcam",
	"nv-filters", "obs-browser", "obs-ffmpeg", "obs-filters", "obs-libfdk", "obs-nvenc", "obs-outputs",
	"obs-qsv11", "obs-text", "obs-transitions", "obs-vst", "obs-vst3", "obs-webrtc", "obs-websocket",
	"obs-x264", "oss-audio", "rtmp-services", "sndio", "text-freetype2", "vlc-video", "win-asio",
	"win-capture", "win-decklink", "win-dshow", "win-ivcam", "win-mf", "win-wasapi",
	"studiolauncher",
}

// CoreModules returns the built-in list of OBS core modules together with
// extra, typically the modules of OBS versions installed in the launcher.
func CoreModules(extra ...string) map[string]bool {
	out := map[string]bool{}
	for _, m := range coreModules {
		out[m] = true
	}
	for _, m := range extra {
		out[strings.ToLower(m)] = true
	}
	return out
}

// Detect returns the OBS installations of this computer that have a
// configuration folder.
func Detect() []Installation {
	var out []Installation
	for _, i := range detect() {
		if !i.Config.Exists() {
			continue
		}
		i.Loaded = map[string]bool{}
		if log := plugin.NewestLog(filepath.Join(string(i.Config), "logs"), time.Time{}); log != "" {
			if info, err := plugin.ReadLog(log); err == nil {
				if i.Version == "" {
					i.Version = info.Version
				}
				i.Loaded = info.Loaded
			}
		}
		out = append(out, i)
	}
	return out
}

// Summary counts the OBS profiles and scene collections of an installation
// and returns the ones that were active last.
func (i Installation) Summary() (profiles, collections int, profile, collection string) {
	if ps, err := i.Config.Profiles(); err == nil {
		profiles = len(ps)
	}
	if cs, err := i.Config.SceneCollections(); err == nil {
		collections = len(cs)
	}
	profile, collection = i.Config.Current()
	return profiles, collections, profile, collection
}

// Plugins lists the third-party plugins of the installation for a launcher
// whose plugins run on platform. core are module names to ignore.
func (i Installation) Plugins(cat plugin.Catalog, platform string, core map[string]bool) []Plugin {
	byModule := map[string]plugin.Entry{}
	byRef := map[string]plugin.Entry{}
	for _, e := range cat.Plugins {
		if !e.Supports(platform) {
			continue
		}
		if e.Module != "" {
			byModule[strings.ToLower(e.Module)] = e
		}
		for _, r := range e.Releases {
			for _, a := range r.Artifacts {
				if a.FlatpakRef != "" {
					byRef[a.FlatpakRef] = e
				}
			}
		}
	}
	found := map[string]Plugin{}
	add := func(p Plugin) {
		key := strings.ToLower(p.Module)
		if core[key] {
			return
		}
		if prev, ok := found[key]; ok && prev.Group <= p.Group {
			return
		}
		if e, ok := byModule[key]; ok && p.Group != GroupSystemWide {
			p.Group, p.CatalogID, p.CatalogName, p.Files = GroupCatalog, e.ID, e.Name, nil
		}
		p.Loaded = i.Loaded[p.Module]
		found[key] = p
	}
	for _, p := range i.platformPlugins(platform, byRef) {
		add(p)
	}
	out := make([]Plugin, 0, len(found))
	for _, p := range found {
		out = append(out, p)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Group != out[b].Group {
			return out[a].Group < out[b].Group
		}
		return strings.ToLower(out[a].Name()) < strings.ToLower(out[b].Name())
	})
	return out
}

// moduleDirPlugins reports every module in a per-module plugin folder
// (<dir>/<module>/...), as used by ProgramData and by user plugin folders
// on Linux. The whole module folder is copied for GroupCustom.
func moduleDirPlugins(dir, platform string, group Group) []Plugin {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Plugin
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		src := filepath.Join(dir, e.Name())
		mods, err := plugin.FindModules(src, platform)
		if err != nil {
			continue
		}
		for _, m := range plugin.SortedModules(mods) {
			p := Plugin{Module: m, Group: group, Source: src}
			if group == GroupCustom {
				p.Files = map[string]string{src: e.Name()}
			}
			out = append(out, p)
		}
	}
	return out
}

// flatModules lists modules in a flat binary folder (obs-plugins/64bit or
// /usr/lib/obs-plugins).
func flatModules(dir, platform string) []string {
	mods, err := plugin.FindModules(dir, platform)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range plugin.SortedModules(mods) {
		// Only modules directly in the folder; deeper ones belong to
		// other layouts.
		if filepath.Dir(mods[m]) == filepath.Clean(dir) {
			out = append(out, m)
		}
	}
	return out
}
