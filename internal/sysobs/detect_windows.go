//go:build windows

package sysobs

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"

	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// detect looks for the OBS installer's registry entries and falls back to
// the default program folder.
func detect() []Installation {
	dir, version := "", ""
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\OBS Studio`, registry.QUERY_VALUE|registry.WOW64_64KEY); err == nil {
		version, _, _ = k.GetStringValue("DisplayVersion")
		if loc, _, err := k.GetStringValue("InstallLocation"); err == nil {
			dir = loc
		}
		_ = k.Close()
	}
	if dir == "" {
		if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\OBS Studio`, registry.QUERY_VALUE|registry.WOW64_64KEY); err == nil {
			dir, _, _ = k.GetStringValue("")
			_ = k.Close()
		}
	}
	if dir == "" {
		dir = filepath.Join(os.Getenv("ProgramFiles"), "obs-studio")
	}
	dir = strings.Trim(dir, `"`)
	if _, err := os.Stat(filepath.Join(dir, "bin", "64bit", "obs64.exe")); err != nil { //nolint:gosec // G703: program folder from the OBS installer's registry entry
		dir = ""
	}
	cfg := obsconfig.Root(filepath.Join(os.Getenv("APPDATA"), "obs-studio"))
	if dir == "" && !cfg.Exists() {
		return nil
	}
	return []Installation{{Kind: KindWindows, Dir: dir, Config: cfg, Version: version}}
}

// platformPlugins finds plugins in the program folder (archives extracted
// into the OBS folder or installers of older plugins) and in ProgramData.
func (i Installation) platformPlugins(platform string, _ map[string]plugin.Entry) []Plugin {
	var out []Plugin
	if i.Dir != "" {
		bin := filepath.Join(i.Dir, "obs-plugins", "64bit")
		for _, m := range flatModules(bin, platform) {
			files := map[string]string{filepath.Join(bin, m+".dll"): filepath.Join(m, m+".dll")}
			// Helper DLLs that the module imports from the same folder
			// belong to the plugin.
			if libs, err := plugin.ImportedLibraries(filepath.Join(bin, m+".dll")); err == nil {
				for _, l := range libs {
					p := filepath.Join(bin, l)
					if _, err := os.Stat(p); err == nil && !plugin.IsModule(p) {
						files[p] = filepath.Join(m, filepath.Base(p))
					}
				}
			}
			data := filepath.Join(i.Dir, "data", "obs-plugins", m)
			if _, err := os.Stat(data); err == nil {
				files[data] = filepath.Join(m, "data")
			}
			out = append(out, Plugin{Module: m, Group: GroupCustom, Source: bin, Files: files})
		}
	}
	if pd := os.Getenv("ProgramData"); pd != "" {
		out = append(out, moduleDirPlugins(filepath.Join(pd, "obs-studio", "plugins"), platform, GroupSystemWide)...)
	}
	return out
}
