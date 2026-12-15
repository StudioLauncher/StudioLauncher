package launch

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// LatestVersion as SetupRequest.OBSVersion selects the newest official
// OBS release instead of a fixed version.
const LatestVersion = "latest"

// ErrNoProfile is returned when no launch profile is named and the space
// has none yet.
var ErrNoProfile = errors.New("there is no launch profile yet; name one to create it")

// PluginChoice is one plugin of a selection: a plugin id and optionally the
// release to load.
type PluginChoice struct {
	ID      string
	Version string
}

// ParsePluginList parses a comma separated list of plugin ids, each
// optionally followed by "@" and a release:
//
//	move-transition,advanced-scene-switcher@1.29.2,custom:my-plugin
//
// Blanks around the entries are ignored; an empty string is an empty
// selection.
func ParsePluginList(s string) ([]PluginChoice, error) {
	out := []PluginChoice{}
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, version, pinned := strings.Cut(part, "@")
		id, version = strings.TrimSpace(id), strings.TrimSpace(version)
		if id == "" || (pinned && version == "") || strings.ContainsAny(id, " \t") {
			return nil, fmt.Errorf("invalid plugin entry %q", part)
		}
		if seen[id] {
			return nil, fmt.Errorf("plugin %s is listed more than once", id)
		}
		seen[id] = true
		out = append(out, PluginChoice{ID: id, Version: version})
	}
	return out, nil
}

// SetupRequest describes the changes to a launch profile.
type SetupRequest struct {
	// Profile is the name or id of the launch profile. A profile of that
	// name is created when none exists; its OBS profile and scene
	// collection get the same name. Empty selects the last used profile
	// (see also SetupOptions.DefaultProfile).
	Profile string
	// OBSVersion is empty to keep the profile's version, LatestVersion to
	// follow the newest release, or an OBS version ("32.0.4",
	// "33.0.3+owner/name"), to which the profile is then set.
	OBSVersion string
	// Plugins replaces the plugin selection when ReplacePlugins is set:
	// exactly the listed plugins are loaded, including plugins installed
	// on the computer by other software ("local:" ids).
	Plugins        []PluginChoice
	ReplacePlugins bool
}

// SetupOptions carry the launcher settings that Setup depends on.
type SetupOptions struct {
	// LastProfile is the id of the launch profile used last.
	LastProfile string
	// DefaultProfile is the name of the profile created when no profile is
	// named and the space has none. Empty makes that an error
	// (ErrNoProfile).
	DefaultProfile string
	// SelectedVersion is the OBS version chosen in the main window; a
	// profile that was never started starts with it.
	SelectedVersion string
	// IncludePrereleases lets LatestVersion and the version of new
	// profiles be a pre-release.
	IncludePrereleases bool
	// InstallPlugins also downloads the plugins of the profile (on Linux:
	// installs their Flatpak extensions), so that a later start needs no
	// download.
	InstallPlugins bool
}

// SetupProgress reports downloads. stage is "download", "extract" or
// "flatpak" while OBS is installed (name is the version) and "plugin"
// while a plugin is downloaded (name is the plugin).
type SetupProgress func(stage, name string, done, total int64)

// Ready is a launch profile prepared by Setup.
type Ready struct {
	Profile space.Profile
	// Created is set when the profile was created.
	Created bool
	// OBS is the installed version the profile starts with.
	OBS obsruntime.Installed
	// Installed is set when Setup installed that version.
	Installed bool
	// Notices are hints for the user, e.g. plugins that are not available
	// on this system.
	Notices []Notice
}

// Setup applies req to a launch profile of sp and installs the OBS version
// it starts with: the version the profile is set to, otherwise the version
// of its last start, the version selected in the main window or the newest
// installed one; a missing version is downloaded. Nothing is changed when
// the request cannot be met (unknown plugin, version not offered); the
// profile is saved before the download starts.
func (s *Service) Setup(ctx context.Context, sp *space.Space, req SetupRequest, opt SetupOptions, p SetupProgress) (Ready, error) {
	if s.Runtimes == nil {
		return Ready{}, obsruntime.ErrUnsupported
	}
	ps, err := sp.LoadProfiles()
	if err != nil {
		return Ready{}, err
	}
	key := req.Profile
	if strings.TrimSpace(key) == "" && len(ps) == 0 {
		key = opt.DefaultProfile
	}
	i, created, err := selectProfile(&ps, key, opt.LastProfile)
	if err != nil {
		return Ready{}, err
	}
	r := Ready{Created: created}
	prof := &ps[i]
	switch req.OBSVersion {
	case "":
	case LatestVersion:
		prof.OBSVersion = ""
	default:
		v, err := obsver.Parse(req.OBSVersion)
		if err != nil {
			return Ready{}, fmt.Errorf("invalid OBS version %q", req.OBSVersion)
		}
		prof.OBSVersion = v.String()
	}
	if req.ReplacePlugins {
		notes, err := s.selectPlugins(prof, req.Plugins)
		if err != nil {
			return Ready{}, err
		}
		r.Notices = append(r.Notices, notes...)
	}
	inst, missing, notes, err := s.planVersion(ctx, *prof, req.OBSVersion == LatestVersion, opt)
	r.Notices = append(r.Notices, notes...)
	if err != nil {
		return r, err
	}
	if err := sp.SaveProfiles(ps); err != nil {
		return r, err
	}
	installed := missing != nil
	if installed {
		inst, err = s.Runtimes.Install(ctx, *missing, func(stage string, done, total int64) {
			if p != nil {
				p(stage, missing.Version.Display(), done, total)
			}
		})
		if err != nil {
			return r, fmt.Errorf("install OBS %s: %w", missing.Version.Display(), err)
		}
	}
	r.OBS, r.Installed = inst, installed
	changed := false
	if req.OBSVersion == LatestVersion && prof.StartOBSVersion != inst.Version.String() {
		prof.StartOBSVersion = inst.Version.String()
		changed = true
	}
	if installed {
		if newest, ok := s.Runtimes.Latest(true); ok && newest.Version.Equal(inst.Version) {
			changed = space.FollowUpdate(ps, inst.Version.String()) || changed
		}
	}
	if changed {
		if err := sp.SaveProfiles(ps); err != nil {
			return r, err
		}
	}
	r.Profile = *prof

	if opt.InstallPlugins {
		// Resolving downloads store plugins and installs Flatpak extensions
		// into the OBS installation.
		_, notes, err := s.resolvePlugins(ctx, r.Profile, inst, func(name string, done, total int64) {
			if p != nil {
				p("plugin", name, done, total)
			}
		})
		r.Notices = append(r.Notices, notes...)
		if err != nil {
			return r, err
		}
		// Resolving repeats notes of the plugin selection.
		r.Notices = uniqueNotices(r.Notices)
	}
	return r, nil
}

// uniqueNotices drops repeated notices, keeping the order.
func uniqueNotices(ns []Notice) []Notice {
	seen := map[string]bool{}
	out := ns[:0:0]
	for _, n := range ns {
		if k := n.String(); !seen[k] {
			seen[k] = true
			out = append(out, n)
		}
	}
	return out
}

// selectProfile returns the index of the launch profile named key (its id
// or name) in ps and appends a new one when there is none. Names are
// compared exactly first, then ignoring case. An empty key selects the
// profile last, or the first one.
func selectProfile(ps *[]space.Profile, key, last string) (int, bool, error) {
	list := *ps
	key = strings.TrimSpace(key)
	if key == "" {
		for i, p := range list {
			if p.ID == last {
				return i, false, nil
			}
		}
		if len(list) == 0 {
			return 0, false, ErrNoProfile
		}
		return 0, false, nil
	}
	for i, p := range list {
		if p.ID == key || p.Name == key {
			return i, false, nil
		}
	}
	found := -1
	for i, p := range list {
		if strings.EqualFold(p.Name, key) {
			if found >= 0 {
				return 0, false, fmt.Errorf("several launch profiles are called %q; use the exact name or the id", key)
			}
			found = i
		}
	}
	if found >= 0 {
		return found, false, nil
	}
	*ps = append(list, space.NewProfile(key, key, key))
	return len(*ps) - 1, true, nil
}

// selectPlugins replaces the plugin selection of prof with choices. Every
// plugin must be known: listed in the catalog, a custom plugin or a plugin
// installed on this computer by other software. Plugins of the catalog may
// name a release, which must exist. Plugins installed by other software
// that are not chosen are disabled.
func (s *Service) selectPlugins(prof *space.Profile, choices []PluginChoice) ([]Notice, error) {
	cat := s.Catalog()
	platform := s.Runtimes.Backend.PluginPlatform()
	local := map[string]bool{}
	for _, lp := range s.LocalPlugins() {
		local[lp.ID] = true
	}
	var (
		notes    []Notice
		unknown  []string
		plugins  = []string{}
		versions = map[string]string{}
		enabled  = map[string]bool{}
	)
	for _, c := range choices {
		isLocal := strings.HasPrefix(c.ID, plugin.LocalIDPrefix)
		isCustom := strings.HasPrefix(c.ID, plugin.CustomIDPrefix)
		if (isLocal || isCustom) && c.Version != "" {
			return nil, fmt.Errorf("%s: a release can only be chosen for plugins of the catalog", c.ID)
		}
		switch {
		case isLocal:
			if !local[c.ID] {
				unknown = append(unknown, c.ID)
				continue
			}
			enabled[c.ID] = true
		case isCustom:
			if _, err := s.Custom.Get(strings.TrimPrefix(c.ID, plugin.CustomIDPrefix)); err != nil {
				unknown = append(unknown, c.ID)
				continue
			}
			plugins = append(plugins, c.ID)
		default:
			e, ok := cat.Find(c.ID)
			if !ok {
				unknown = append(unknown, c.ID)
				continue
			}
			if !e.Supports(platform) {
				// The profile may also be used on another system.
				notes = append(notes, notice("notice.plugin.othersystem",
					"{{.Plugin}} is only available for {{.Systems}} and is not loaded on this system.",
					map[string]any{"Plugin": e.Name, "Systems": e.SystemNames()}))
			}
			if c.Version != "" {
				if !slices.ContainsFunc(e.Releases, func(r plugin.Release) bool { return r.Version == c.Version }) {
					return nil, fmt.Errorf("%s has no release %s in the catalog (releases: %s)", c.ID, c.Version, releaseList(e))
				}
				versions[c.ID] = c.Version
				if platform == plugin.PlatformFlatpak && len(e.FlatpakCommits(c.Version)) == 0 &&
					(s.Runtimes == nil || !slices.Contains(s.Runtimes.ExtensionVersions(e.FlatpakRef()), c.Version)) {
					notes = append(notes, notice("notice.setup.flatpakpin",
						"{{.Plugin}} {{.Version}}: no Flathub build of this version is known; the newest build from Flathub is loaded instead.",
						map[string]any{"Plugin": e.Name, "Version": c.Version}))
				}
			}
			plugins = append(plugins, c.ID)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("unknown plugins: %s", strings.Join(unknown, ", "))
	}
	prof.Plugins = plugins
	prof.PluginVersions = nil
	if len(versions) > 0 {
		prof.PluginVersions = versions
	}
	// Plugins of other software that are not installed here keep their
	// setting; the profile may come from another computer.
	var disabled []string
	for _, id := range prof.DisabledLocal {
		if !local[id] {
			disabled = append(disabled, id)
		}
	}
	for id := range local {
		if !enabled[id] {
			disabled = append(disabled, id)
		}
	}
	sort.Strings(disabled)
	prof.DisabledLocal = disabled
	return notes, nil
}

// releaseList names the newest releases of a catalog entry.
func releaseList(e plugin.Entry) string {
	var vs []string
	for _, r := range e.Releases {
		vs = append(vs, r.Version)
		if len(vs) == 5 {
			vs = append(vs, "...")
			break
		}
	}
	if len(vs) == 0 {
		return "none"
	}
	return strings.Join(vs, ", ")
}

// planVersion determines the OBS version prof starts with. It returns the
// installed version, or the version to install as missing.
func (s *Service) planVersion(ctx context.Context, prof space.Profile, latest bool, opt SetupOptions) (inst obsruntime.Installed, missing *obsruntime.Available, notes []Notice, err error) {
	var want string
	switch {
	case latest:
		av, err := s.Runtimes.Available(ctx, opt.IncludePrereleases)
		if a, ok := newestRelease(av, opt.IncludePrereleases); ok {
			want = a.Version.String()
			break
		}
		have, ok := s.newestInstalledRelease(opt.IncludePrereleases)
		if !ok {
			if err == nil {
				err = errors.New("no OBS version is offered for this system")
			}
			return inst, nil, nil, fmt.Errorf("determine the newest OBS version: %w", err)
		}
		notes = append(notes, notice("notice.setup.latestoffline",
			"The list of OBS versions could not be loaded; the newest installed version {{.Version}} is used.",
			map[string]any{"Version": have.Version.Display()}))
		want = have.Version.String()
	case prof.StartVersion() != "":
		want = prof.StartVersion()
	default:
		if have, ok := s.Runtimes.Get(opt.SelectedVersion); ok {
			return have, nil, nil, nil
		}
		if have, ok := s.Runtimes.Latest(opt.IncludePrereleases); ok {
			return have, nil, nil, nil
		}
		av, err := s.Runtimes.Available(ctx, opt.IncludePrereleases)
		a, ok := newestRelease(av, opt.IncludePrereleases)
		if !ok {
			if err == nil {
				err = errors.New("no OBS version is offered for this system")
			}
			return inst, nil, nil, fmt.Errorf("determine the newest OBS version: %w", err)
		}
		want = a.Version.String()
	}
	if have, ok := s.Runtimes.Get(want); ok {
		return have, nil, notes, nil
	}

	v, err := obsver.Parse(want)
	if err != nil {
		return inst, nil, notes, fmt.Errorf("invalid OBS version %q", want)
	}
	av, listErr := s.Runtimes.Available(ctx, opt.IncludePrereleases || v.Prerelease())
	for i := range av {
		if av[i].Version.String() != want {
			continue
		}
		if av[i].Unavailable {
			return inst, nil, notes, fmt.Errorf("OBS %s cannot be installed on this system", v.Display())
		}
		return inst, &av[i], notes, nil
	}
	switch {
	case listErr != nil:
		return inst, nil, notes, fmt.Errorf("OBS %s is not installed and the list of versions could not be loaded: %w", v.Display(), listErr)
	case v.Source() != "":
		return inst, nil, notes, fmt.Errorf("OBS %s is not offered: the repository %s must be added as OBS source and publish this version", v.Display(), v.Source())
	}
	return inst, nil, notes, fmt.Errorf("OBS %s is not offered for this system", v.Display())
}

// newestInstalledRelease returns the newest installed official release.
func (s *Service) newestInstalledRelease(includePrerelease bool) (obsruntime.Installed, bool) {
	list, _ := s.Runtimes.List()
	for _, i := range list {
		if i.Version.Source() == "" && (includePrerelease || !i.Version.Prerelease()) {
			return i, true
		}
	}
	return obsruntime.Installed{}, false
}

// newestRelease returns the newest installable official release of av,
// which is sorted newest first. Custom builds are only used when chosen
// explicitly.
func newestRelease(av []obsruntime.Available, includePrerelease bool) (obsruntime.Available, bool) {
	for _, a := range av {
		if a.Unavailable || a.Version.Source() != "" || (a.Prerelease && !includePrerelease) {
			continue
		}
		return a, true
	}
	return obsruntime.Available{}, false
}
