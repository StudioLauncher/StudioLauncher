package plugin

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LocalIDPrefix marks plugins that were installed on the computer by other
// software instead of through the catalog.
const LocalIDPrefix = "local:"

// knownLocal gives display names to plugins that vendors install system
// wide. The Elgato Stream Deck software installs its OBS integration this
// way.
var knownLocal = map[string]string{
	"StreamDeckPlugin": "Stream Deck (Elgato)",
}

// LocalPlugins lists plugins installed system wide below root, the OBS
// plugin folder in ProgramData on Windows ("C:\ProgramData\obs-studio\plugins").
// OBS loads this folder only when it runs as a regular installation, not in
// portable mode, so the launcher links the plugins found there into its own
// plugin tree. Two layouts are recognised:
//
//	<root>/<module>/bin/64bit/<module>.dll + <root>/<module>/data/   (OBS 28-32)
//	<root>/<module>/<module>.dll           + <root>/<module>/data/   (OBS 33 and later)
//
// The compatibility of such plugins with a given OBS version is unknown;
// vendors usually ship loaders that handle several OBS generations.
func LocalPlugins(root, platform string) []Installed {
	if root == "" {
		return nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	ext := BinaryExtension(platform)
	var out []Installed
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		module := e.Name()
		dir := filepath.Join(root, module)
		var bin string
		for _, c := range []string{filepath.Join(dir, "bin", "64bit"), dir} {
			if fi, err := os.Stat(filepath.Join(c, module+ext)); err == nil && fi.Mode().IsRegular() {
				bin = c
				break
			}
		}
		if bin == "" {
			continue
		}
		name := knownLocal[module]
		if name == "" {
			name = module
		}
		out = append(out, Installed{
			ID: LocalIDPrefix + module, Name: name, Module: module, Platform: platform,
			Dir: dir, Bin: bin, Data: filepath.Join(dir, "data"),
		})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}
