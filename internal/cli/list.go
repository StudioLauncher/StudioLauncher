package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// ProfileInfo is a launch profile in the output of --list profiles.
type ProfileInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	OBSProfile      string `json:"obs_profile"`
	SceneCollection string `json:"scene_collection"`
	// OBSVersion is the version the profile is set to; empty when it
	// follows updates.
	OBSVersion string `json:"obs_version,omitempty"`
	// StartVersion is the version the profile starts with; empty for a
	// profile that was never started.
	StartVersion string `json:"start_version,omitempty"`
	// Plugins are plugin ids, with "@" and the release for chosen releases.
	Plugins       []string  `json:"plugins"`
	DisabledLocal []string  `json:"disabled_local_plugins,omitempty"`
	LastUsed      time.Time `json:"last_used,omitzero"`
	Selected      bool      `json:"selected"`
}

// VersionInfo is an OBS version in the output of --list versions.
type VersionInfo struct {
	Version    string `json:"version"`
	Source     string `json:"source,omitempty"`
	Prerelease bool   `json:"prerelease"`
	Installed  bool   `json:"installed"`
	// Available reports that the version can be downloaded.
	Available bool `json:"available"`
	Selected  bool `json:"selected"`
}

// PluginInfo is a plugin in the output of --list plugins.
type PluginInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Origin string `json:"origin"` // catalog, custom or local
	// Systems names the operating systems of a catalog plugin.
	Systems string `json:"systems,omitempty"`
	// Here reports that the plugin can be loaded on this system.
	Here     bool     `json:"available_here"`
	Releases []string `json:"releases,omitempty"`
}

// List prints the profiles, versions or plugins (o.List) of the data
// folder of svc. It only reads; downloaded version lists and catalogs are
// cached in the data folder as usual.
func List(ctx context.Context, w io.Writer, svc *launch.Service, backendErr error, o Options) error {
	st, err := state.Load(svc.Layout.StateFile())
	if err != nil {
		st = state.State{}
	}
	switch o.List {
	case ListProfiles:
		ps, err := listProfiles(svc, st)
		if err != nil {
			return err
		}
		if o.JSON {
			return writeJSON(w, ps)
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "NAME\tOBS\tPLUGINS\tID")
		for _, p := range ps {
			name := p.Name
			if p.Selected {
				name += " *"
			}
			obs := p.StartVersion
			if p.OBSVersion != "" {
				obs = p.OBSVersion + " (fixed)"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", name, orDash(displayVersion(obs)), orDash(strings.Join(p.Plugins, ", ")), p.ID)
		}
		return tw.Flush()

	case ListVersions:
		if backendErr != nil || svc.Runtimes == nil {
			if backendErr == nil {
				backendErr = obsruntime.ErrUnsupported
			}
			return backendErr
		}
		vs, err := listVersions(ctx, svc, st)
		if o.JSON {
			if jerr := writeJSON(w, vs); jerr != nil {
				return jerr
			}
			return err
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "VERSION\tSTATUS\tTYPE\tSOURCE")
		for _, v := range vs {
			version := v.Version
			if v.Source != "" {
				version = strings.TrimSuffix(version, "+"+v.Source)
			}
			if v.Selected {
				version += " *"
			}
			status := "available"
			switch {
			case v.Installed:
				status = "installed"
			case !v.Available:
				status = "not installable"
			}
			typ := "release"
			if v.Prerelease {
				typ = "pre-release"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", version, status, typ, orText(v.Source, "official"))
		}
		if ferr := tw.Flush(); ferr != nil {
			return ferr
		}
		return err

	case ListPlugins:
		ps := listPlugins(ctx, svc, st)
		if o.JSON {
			return writeJSON(w, ps)
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNAME\tSYSTEMS\tNEWEST")
		for _, p := range ps {
			systems := p.Systems
			if p.Origin != "catalog" {
				systems = p.Origin
			}
			if !p.Here {
				systems += " (not here)"
			}
			newest := ""
			if len(p.Releases) > 0 {
				newest = p.Releases[0]
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", p.ID, p.Name, systems, orDash(newest))
		}
		return tw.Flush()
	}
	return fmt.Errorf("unknown list %q", o.List)
}

// listProfiles reads the launch profiles of the user space without
// creating it.
func listProfiles(svc *launch.Service, st state.State) ([]ProfileInfo, error) {
	out := []ProfileInfo{}
	sp, err := svc.Spaces.Open(space.DefaultID)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	ps, err := sp.LoadProfiles()
	if err != nil {
		return nil, err
	}
	last := st.LastProfile[sp.ID]
	for _, p := range ps {
		info := ProfileInfo{
			ID: p.ID, Name: p.Name, OBSProfile: p.OBSProfile, SceneCollection: p.SceneCollection,
			OBSVersion: p.OBSVersion, StartVersion: p.StartVersion(), Plugins: []string{},
			DisabledLocal: p.DisabledLocal, LastUsed: p.LastUsed, Selected: p.ID == last,
		}
		for _, id := range p.Plugins {
			if v := p.PluginVersions[id]; v != "" {
				id += "@" + v
			}
			info.Plugins = append(info.Plugins, id)
		}
		out = append(out, info)
	}
	return out, nil
}

// listVersions merges the installed and the downloadable OBS versions,
// newest first. Pre-releases are always listed. The error reports that
// the downloadable versions could not be loaded completely.
func listVersions(ctx context.Context, svc *launch.Service, st state.State) ([]VersionInfo, error) {
	svc.Runtimes.SetSources(st.OBSSources)
	byID := map[string]*VersionInfo{}
	var versions []obsver.Version
	add := func(v obsver.Version) *VersionInfo {
		if info, ok := byID[v.String()]; ok {
			return info
		}
		info := &VersionInfo{Version: v.String(), Source: v.Source(), Prerelease: v.Prerelease()}
		byID[v.String()] = info
		versions = append(versions, v)
		return info
	}
	installed, _ := svc.Runtimes.List()
	for _, i := range installed {
		add(i.Version).Installed = true
	}
	av, err := svc.Runtimes.Available(ctx, true)
	for _, a := range av {
		info := add(a.Version)
		info.Available = !a.Unavailable
		info.Prerelease = info.Prerelease || a.Prerelease
	}
	sort.SliceStable(versions, func(i, j int) bool { return versions[j].Less(versions[i]) })
	out := make([]VersionInfo, 0, len(versions))
	for _, v := range versions {
		info := *byID[v.String()]
		info.Selected = info.Installed && info.Version == st.SelectedVersion
		out = append(out, info)
	}
	if err != nil {
		err = fmt.Errorf("the list of downloadable versions is incomplete: %w", err)
	}
	return out, err
}

// listPlugins lists the plugins of the catalog, the custom plugins and the
// plugins installed on this computer by other software. The catalog is
// refreshed as configured in the settings; an unreachable source leaves
// the cached or embedded catalog.
func listPlugins(ctx context.Context, svc *launch.Service, st state.State) []PluginInfo {
	_ = svc.RefreshCatalog(ctx, st.ExtraCatalogs, !st.OfflineCatalog)
	platform := ""
	if svc.Runtimes != nil {
		platform = svc.Runtimes.Backend.PluginPlatform()
	}
	out := []PluginInfo{}
	entries := append([]plugin.Entry(nil), svc.Catalog().Plugins...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	for _, e := range entries {
		info := PluginInfo{ID: e.ID, Name: e.Name, Origin: "catalog", Systems: e.SystemNames(), Here: platform != "" && e.Supports(platform)}
		for _, r := range e.Releases {
			info.Releases = append(info.Releases, r.Version)
		}
		out = append(out, info)
	}
	if custom, err := svc.Custom.List(); err == nil {
		for _, c := range custom {
			out = append(out, PluginInfo{ID: c.Key(), Name: c.Name, Origin: "custom", Here: true})
		}
	}
	for _, lp := range svc.LocalPlugins() {
		out = append(out, PluginInfo{ID: lp.ID, Name: lp.Name, Origin: "local", Here: true})
	}
	return out
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func orDash(s string) string { return orText(s, "-") }

func orText(s, alt string) string {
	if s == "" {
		return alt
	}
	return s
}

// displayVersion shows "33.0.3+owner/name" as "33.0.3 (owner/name)" and
// leaves other text as it is.
func displayVersion(s string) string {
	v, rest, _ := strings.Cut(s, " ")
	if pv, err := obsver.Parse(v); err == nil {
		v = pv.Display()
	}
	if rest != "" {
		return v + " " + rest
	}
	return v
}
