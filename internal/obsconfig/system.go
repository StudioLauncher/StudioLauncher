package obsconfig

import (
	"os"
	"path/filepath"
	"runtime"
)

// SystemCandidates returns the configuration directories that an existing,
// regularly installed OBS Studio uses on this machine. The launcher offers
// to copy one of them on first start so that users keep their profiles and
// scene collections.
func SystemCandidates() []Root {
	var out []Root
	add := func(p string) {
		if p == "" {
			return
		}
		r := Root(p)
		if r.Exists() {
			out = append(out, r)
		}
	}
	switch runtime.GOOS {
	case "windows":
		add(filepath.Join(os.Getenv("APPDATA"), "obs-studio"))
	default:
		if home, err := os.UserHomeDir(); err == nil {
			// Flatpak installation from Flathub.
			add(filepath.Join(home, ".var", "app", "com.obsproject.Studio", "config", "obs-studio"))
		}
		cfg := os.Getenv("XDG_CONFIG_HOME")
		if cfg == "" {
			if home, err := os.UserHomeDir(); err == nil {
				cfg = filepath.Join(home, ".config")
			}
		}
		if cfg != "" {
			// Distribution packages and the Ubuntu PPA.
			add(filepath.Join(cfg, "obs-studio"))
		}
	}
	return out
}

// Current returns the profile and scene collection that OBS had active when
// it was last closed. OBS 31 moved these settings from global.ini to
// user.ini; both files are consulted.
func (r Root) Current() (profile, collection string) {
	for _, f := range []string{"user.ini", "global.ini"} {
		p := filepath.Join(string(r), f)
		if profile == "" {
			profile = readIniValue(p, "Basic", "Profile")
		}
		if collection == "" {
			collection = readIniValue(p, "Basic", "SceneCollection")
		}
	}
	return profile, collection
}

// importDirs are the parts of an OBS configuration copied by CopyFrom.
// Logs, crash dumps, caches and machine specific global settings are left
// out on purpose.
var importDirs = []string{
	filepath.Join("basic", "profiles"),
	filepath.Join("basic", "scenes"),
	"plugin_config",
}

// CopyFrom copies profiles, scene collections and plugin settings from src
// into r. Existing entries in r with the same file names are overwritten,
// so this is meant for empty targets (first run).
func (r Root) CopyFrom(src Root) error {
	for _, d := range importDirs {
		from := filepath.Join(string(src), d)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if err := copyTree(from, filepath.Join(string(r), d)); err != nil {
			return err
		}
	}
	return nil
}
