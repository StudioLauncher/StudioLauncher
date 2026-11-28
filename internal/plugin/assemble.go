package plugin

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// ModernLayoutSince is the first OBS version that loads user plugins from
// OBS_PLUGINS_PATH in the per-module layout "<path>/<module>/<module>.dll"
// with "<path>/<module>/data". Older versions expect a flat binary
// directory in OBS_PLUGINS_PATH and the data root in OBS_PLUGINS_DATA_PATH.
const ModernLayoutSince = "33.0.0"

// Environment variables evaluated by OBS when loading plugins.
const (
	EnvPluginsPath     = "OBS_PLUGINS_PATH"
	EnvPluginsDataPath = "OBS_PLUGINS_DATA_PATH"
)

// Assemble creates the plugin tree for one launch below runDir and returns
// the environment variables that point OBS to it. Files are hard-linked
// where possible, so assembling is fast and needs no extra disk space.
//
// The function picks the layout by OBS version, which keeps the store
// independent of OBS' changing conventions:
//
//	OBS >= 33: <runDir>/plugins/<module>/{<module>.dll, data/}
//	           OBS_PLUGINS_PATH=<runDir>/plugins
//	OBS <  33: <runDir>/legacy/bin/<module>.dll
//	           <runDir>/legacy/data/<module>/
//	           OBS_PLUGINS_PATH=<runDir>/legacy/bin
//	           OBS_PLUGINS_DATA_PATH=<runDir>/legacy/data
func Assemble(runDir string, obs obsver.Version, plugins []Installed) ([]string, error) {
	if len(plugins) == 0 {
		return nil, nil
	}
	seen := map[string]string{}
	for _, p := range plugins {
		if other, dup := seen[p.Module]; dup {
			return nil, fmt.Errorf("plugins %s and %s provide the same module %q", other, p.ID, p.Module)
		}
		seen[p.Module] = p.ID
	}

	if obs.AtLeast(ModernLayoutSince) {
		root := filepath.Join(runDir, "plugins")
		for _, p := range plugins {
			target := filepath.Join(root, p.Module)
			if err := fsutil.LinkOrCopyTree(p.BinDir(), target); err != nil {
				return nil, fmt.Errorf("assemble %s: %w", p.ID, err)
			}
			if within(p.DataDir(), p.BinDir()) {
				// Plugins installed in the OBS 33 layout outside the store
				// already carry their data folder next to the binary.
				continue
			}
			if err := mirrorOptional(p.DataDir(), filepath.Join(target, "data")); err != nil {
				return nil, fmt.Errorf("assemble %s: %w", p.ID, err)
			}
		}
		return []string{EnvPluginsPath + "=" + root}, nil
	}

	bin := filepath.Join(runDir, "legacy", "bin")
	data := filepath.Join(runDir, "legacy", "data")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(data, 0o755); err != nil {
		return nil, err
	}
	for _, p := range plugins {
		if err := fsutil.LinkOrCopyTree(p.BinDir(), bin); err != nil {
			return nil, fmt.Errorf("assemble %s: %w", p.ID, err)
		}
		if err := mirrorOptional(p.DataDir(), filepath.Join(data, p.Module)); err != nil {
			return nil, fmt.Errorf("assemble %s: %w", p.ID, err)
		}
	}
	return []string{EnvPluginsPath + "=" + bin, EnvPluginsDataPath + "=" + data}, nil
}

func mirrorOptional(src, dst string) error {
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return os.MkdirAll(dst, 0o755)
	}
	return fsutil.LinkOrCopyTree(src, dst)
}

// within reports whether path lies below dir.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}
