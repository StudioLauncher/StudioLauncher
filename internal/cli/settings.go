package cli

import (
	"fmt"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// Setting is a change of a launcher setting given with --set NAME=VALUE.
// The settings are those of the settings dialog; they are saved in the
// data folder and stay in effect for later starts.
type Setting struct {
	Name, Value string
	apply       func(*state.State)
}

// settingDef describes a setting name of --set.
type settingDef struct {
	name, values, help string
	parse              func(value string) (func(*state.State), error)
}

var settingDefs = []settingDef{
	{"obs-admin", "on|off", "start OBS with administrator rights (Windows)", boolSetting(func(st *state.State, on bool) { st.NoOBSAdmin = !on })},
	{"virtual-camera", "on|off", "set up or check the virtual camera of OBS", boolSetting(func(st *state.State, on bool) { st.NoVirtualCam = !on })},
	{"obs-module", "on|off", "StudioLauncher entry in the Tools menu of OBS", boolSetting(func(st *state.State, on bool) { st.NoOBSModule = !on })},
	{"prereleases", "on|off", "offer OBS pre-releases", boolSetting(func(st *state.State, on bool) { st.IncludePrereleases = on })},
	{"online-catalog", "on|off", "load newer plugin catalogs of the project", boolSetting(func(st *state.State, on bool) { st.OfflineCatalog = !on })},
	{"catalogs", "URL,...", "additional plugin catalogs (HTTPS); empty: none", parseCatalogs},
	{"obs-sources", "OWNER/NAME,...", "repositories of custom OBS builds; empty: none", parseSources},
	{"rendering", "auto|software|hardware", "graphics of the launcher window (Windows)", parseRendering},
}

// ParseSetting parses NAME=VALUE.
func ParseSetting(arg string) (Setting, error) {
	name, value, ok := strings.Cut(arg, "=")
	name, value = strings.TrimSpace(name), strings.TrimSpace(value)
	if !ok || name == "" {
		return Setting{}, fmt.Errorf("%q is not NAME=VALUE", arg)
	}
	for _, d := range settingDefs {
		if d.name != name {
			continue
		}
		apply, err := d.parse(value)
		if err != nil {
			return Setting{}, fmt.Errorf("%s: %w", name, err)
		}
		return Setting{Name: name, Value: value, apply: apply}, nil
	}
	return Setting{}, fmt.Errorf("unknown setting %q (known: %s)", name, settingNames())
}

func settingNames() string {
	names := make([]string, len(settingDefs))
	for i, d := range settingDefs {
		names[i] = d.name
	}
	return strings.Join(names, ", ")
}

// ApplySettings applies the settings of the command line to st. An OBS
// version of a custom build (--obs-version 33.0.3+owner/name) adds its
// repository to the OBS sources, as the version can only be found there.
// The result names repositories that were added.
func (o Options) ApplySettings(st *state.State) []string {
	for _, s := range o.Settings {
		s.apply(st)
	}
	var added []string
	if v, err := obsver.Parse(o.OBSVersion); err == nil && v.Source() != "" {
		known := false
		for _, r := range st.OBSSources {
			if n, err := obsruntime.NormalizeSource(r); err == nil && strings.EqualFold(n, v.Source()) {
				known = true
			}
		}
		if !known {
			st.OBSSources = append(st.OBSSources, v.Source())
			added = append(added, v.Source())
		}
	}
	return added
}

func boolSetting(set func(*state.State, bool)) func(string) (func(*state.State), error) {
	return func(v string) (func(*state.State), error) {
		var on bool
		switch strings.ToLower(v) {
		case "on", "true", "yes", "1":
			on = true
		case "off", "false", "no", "0":
		default:
			return nil, fmt.Errorf("%q is neither on nor off", v)
		}
		return func(st *state.State) { set(st, on) }, nil
	}
}

// splitList splits a comma separated value; an empty value is an empty
// list.
func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseCatalogs(v string) (func(*state.State), error) {
	urls := splitList(v)
	for _, u := range urls {
		if !strings.HasPrefix(u, "https://") {
			return nil, fmt.Errorf("%q is not an HTTPS address", u)
		}
	}
	return func(st *state.State) { st.ExtraCatalogs = urls }, nil
}

func parseSources(v string) (func(*state.State), error) {
	var repos []string
	seen := map[string]bool{}
	for _, s := range splitList(v) {
		r, err := obsruntime.NormalizeSource(s)
		if err != nil {
			return nil, err
		}
		if !seen[strings.ToLower(r)] {
			seen[strings.ToLower(r)] = true
			repos = append(repos, r)
		}
	}
	return func(st *state.State) { st.OBSSources = repos }, nil
}

func parseRendering(v string) (func(*state.State), error) {
	modes := map[string]string{"auto": state.RenderingAuto, "software": state.RenderingSoftware, "hardware": state.RenderingHardware}
	mode, ok := modes[strings.ToLower(v)]
	if !ok {
		return nil, fmt.Errorf("%q is not auto, software or hardware", v)
	}
	return func(st *state.State) {
		if st.Rendering != mode {
			st.Rendering = mode
			// A new explicit choice restarts the automatic detection, as
			// in the settings dialog.
			st.SoftwareFallback = false
		}
	}, nil
}
