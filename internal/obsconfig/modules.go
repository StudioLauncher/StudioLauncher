package obsconfig

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
)

// ModulesFile returns the path of the plugin manager state introduced in
// OBS Studio 32 ("obs-studio/plugin_manager/modules.json").
func (r Root) ModulesFile() string {
	return filepath.Join(string(r), "plugin_manager", "modules.json")
}

// moduleEntry mirrors one element of modules.json. OBS skips entries that
// lack any of these keys, therefore all of them are always written.
type moduleEntry struct {
	DisplayName string   `json:"display_name"`
	ModuleName  string   `json:"module_name"`
	ID          string   `json:"id"`
	Version     string   `json:"version"`
	Enabled     bool     `json:"enabled"`
	Sources     []string `json:"sources"`
	Outputs     []string `json:"outputs"`
	Encoders    []string `json:"encoders"`
	Services    []string `json:"services"`
}

// SetModulesEnabled updates the enabled flag of the given modules in the
// plugin manager state and adds entries for modules that OBS has not
// recorded yet. Entries of other modules are preserved unchanged.
//
// This is used where the launcher cannot control which plugin files OBS
// sees, namely Flatpak installations in which plugins are Flatpak
// extensions. OBS versions before 32 ignore the file.
func (r Root) SetModulesEnabled(modules map[string]bool) error {
	path := r.ModulesFile()
	var raw []json.RawMessage
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &raw); err != nil {
			// A corrupt file would be discarded by OBS as well.
			raw = nil
		}
	}

	seen := map[string]bool{}
	out := make([]any, 0, len(raw)+len(modules))
	for _, msg := range raw {
		var generic map[string]any
		if err := json.Unmarshal(msg, &generic); err != nil {
			continue
		}
		name, _ := generic["module_name"].(string)
		if want, ok := modules[name]; ok {
			generic["enabled"] = want
			seen[name] = true
		}
		out = append(out, generic)
	}
	for name, enabled := range modules {
		if seen[name] {
			continue
		}
		out = append(out, moduleEntry{
			DisplayName: name,
			ModuleName:  name,
			ID:          name,
			Version:     "",
			Enabled:     enabled,
			Sources:     []string{},
			Outputs:     []string{},
			Encoders:    []string{},
			Services:    []string{},
		})
	}
	return jsonfile.Write(path, out)
}
