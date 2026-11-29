// Command catalog-gen builds the plugin catalog (catalog/plugins.json) from
// the curated source list (catalog/sources.json).
//
// For every source it reads the newest GitHub releases of the plugin,
// selects the release assets that match the configured patterns, downloads
// them, computes their SHA-256 digests and checks that the archive actually
// contains the plugin module in a layout the launcher understands. Only
// verified artifacts end up in the catalog. Flatpak extensions are verified
// with `flatpak remote-info` when the flatpak command is available.
//
// Artifacts whose URL is already listed in the previous catalog are taken
// over without downloading them again; release assets on GitHub are
// immutable once published.
//
// The minimum OBS version of a release is taken from the source list when
// given there, otherwise from the plugin's buildspec.json at the release tag
// (the OBS version the plugin was built against, as used by the official
// plugin template). Builds published per OBS generation are recognised by a
// capture group in the asset pattern (see AssetRule.OBSFromName).
//
// When the content changes, the catalog revision is incremented. The
// launcher uses a downloaded catalog only if its revision is higher than
// the one embedded at build time.
//
//	GITHUB_TOKEN=... go run ./tools/catalog-gen -sources catalog/sources.json -out catalog/plugins.json
//
// Problems with individual plugins are reported as warnings (and in the
// GitHub Actions step summary) without failing the run, so one broken
// upstream release cannot block catalog updates for all other plugins.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// Sources is the curated list in catalog/sources.json.
type Sources struct {
	Plugins []Source `json:"plugins"`
}

// Source describes where releases of one plugin come from.
type Source struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Module is required for ZIP artifacts and optional for plugins that
	// are only offered as Flatpak extensions.
	Module      string            `json:"module,omitempty"`
	Author      string            `json:"author,omitempty"`
	Homepage    string            `json:"homepage,omitempty"`
	License     string            `json:"license,omitempty"`
	Description map[string]string `json:"description,omitempty"`
	// OBSMin/OBSMax apply to every release unless overridden.
	OBSMin    string              `json:"obs_min,omitempty"`
	OBSMax    string              `json:"obs_max,omitempty"`
	Overrides map[string]Override `json:"overrides,omitempty"` // by plugin version
	GitHub    *GitHubSource       `json:"github,omitempty"`
	Flatpak   *FlatpakSource      `json:"flatpak,omitempty"`
}

// Override adjusts the OBS range of a single plugin release.
type Override struct {
	OBSMin string `json:"obs_min,omitempty"`
	OBSMax string `json:"obs_max,omitempty"`
	Skip   bool   `json:"skip,omitempty"`
}

// GitHubSource reads releases of a GitHub repository.
type GitHubSource struct {
	Repo     string `json:"repo"`
	Releases int    `json:"releases,omitempty"` // default 5
	// Assets select the release assets; without rules the Windows archive
	// is detected automatically (see autoWindowsAssets).
	Assets []AssetRule `json:"assets,omitempty"`
	// NoBuildspec disables reading obs_min from buildspec.json.
	NoBuildspec bool `json:"no_buildspec,omitempty"`
}

// AssetRule maps a release asset to a catalog platform.
type AssetRule struct {
	Platform string         `json:"platform"`
	Pattern  string         `json:"pattern"`
	Layout   *plugin.Layout `json:"layout,omitempty"`
	// OBSMin/OBSMax restrict the artifact to an OBS range.
	OBSMin string `json:"obs_min,omitempty"`
	OBSMax string `json:"obs_max,omitempty"`
	// OBSFromName marks patterns whose first capture group is the OBS
	// major version the asset was built for (for example "-obs32-"). Every
	// matching asset becomes an artifact; see obsChain for the ranges.
	OBSFromName bool `json:"obs_from_name,omitempty"`
}

// FlatpakSource names a Flathub extension.
type FlatpakSource struct {
	Ref string `json:"ref"`
}

type warnings []string

func (w *warnings) add(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	slog.Warn(msg)
	*w = append(*w, msg)
}

func main() {
	sourcesPath := flag.String("sources", "catalog/sources.json", "curated source list")
	outPath := flag.String("out", "catalog/plugins.json", "catalog to write")
	workDir := flag.String("work", "", "scratch directory for downloads (default: temporary)")
	flag.Parse()

	if err := run(*sourcesPath, *outPath, *workDir); err != nil {
		slog.Error("catalog generation failed", "err", err)
		os.Exit(1)
	}
}

func run(sourcesPath, outPath, workDir string) error {
	var src Sources
	if err := jsonfile.Read(sourcesPath, &src); err != nil {
		return err
	}
	var previous plugin.Catalog
	_ = jsonfile.ReadOptional(outPath, &previous)
	known := map[string]plugin.Artifact{}
	previousByID := map[string]plugin.Entry{}
	for _, e := range previous.Plugins {
		previousByID[e.ID] = e
		for _, r := range e.Releases {
			for _, a := range r.Artifacts {
				if a.URL != "" {
					known[a.URL] = a
				}
			}
		}
	}

	if workDir == "" {
		d, err := os.MkdirTemp("", "catalog-gen-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(d)
		workDir = d
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()
	hc := &http.Client{Timeout: 10 * time.Minute}
	var warn warnings
	out := plugin.Catalog{Schema: plugin.SchemaVersion, Generated: time.Now().UTC().Truncate(time.Second)}

	for _, s := range src.Plugins {
		e := plugin.Entry{
			ID: s.ID, Name: s.Name, Module: s.Module, Author: s.Author,
			Homepage: s.Homepage, License: s.License, Description: s.Description,
		}
		// ZIP artifacts are verified by looking for the module binary, so
		// sources without a module name only contribute Flatpak releases.
		if s.GitHub != nil && s.Module != "" {
			e.Releases = githubReleases(ctx, hc, s, known, workDir, &warn)
		}
		if s.Flatpak != nil && s.Flatpak.Ref != "" {
			addFlatpak(ctx, &e, s, &warn)
		}

		if len(e.Releases) == 0 {
			// Keep the last known good entry when upstream is temporarily
			// unavailable, instead of removing the plugin for all users.
			if old, ok := previousByID[s.ID]; ok {
				warn.add("%s: no usable release found; keeping the previous catalog entry", s.ID)
				out.Plugins = append(out.Plugins, old)
				continue
			}
			warn.add("%s: no usable release found; plugin omitted", s.ID)
			continue
		}
		out.Plugins = append(out.Plugins, e)
	}

	sort.Slice(out.Plugins, func(i, j int) bool { return out.Plugins[i].ID < out.Plugins[j].ID })
	out.Revision = previous.Revision
	if errs := out.Validate(); len(errs) > 0 {
		for _, err := range errs {
			slog.Error("validation", "err", err)
		}
		return fmt.Errorf("generated catalog is invalid (%d errors)", len(errs))
	}
	if sameContent(previous, out) {
		slog.Info("catalog unchanged", "revision", out.Revision)
		writeSummary(out, warn)
		return nil
	}
	out.Revision++
	if err := jsonfile.Write(outPath, out); err != nil {
		return err
	}
	slog.Info("catalog written", "plugins", len(out.Plugins), "revision", out.Revision, "path", outPath)
	writeSummary(out, warn)
	return nil
}

func githubReleases(ctx context.Context, hc *http.Client, s Source, known map[string]plugin.Artifact, workDir string, warn *warnings) []plugin.Release {
	client := &ghrelease.Client{HTTP: hc, Repo: s.GitHub.Repo, UserAgent: "StudioLauncher-catalog-gen", Token: os.Getenv("GITHUB_TOKEN")}
	rels, err := client.List(ctx, 0)
	if err != nil {
		warn.add("%s: listing releases of %s failed: %v", s.ID, s.GitHub.Repo, err)
		return nil
	}
	limit := s.GitHub.Releases
	if limit <= 0 {
		limit = 5
	}
	var out []plugin.Release
	for _, r := range rels {
		if len(out) >= limit {
			break
		}
		if r.Prerelease {
			continue
		}
		v, err := obsver.Parse(r.TagName)
		if err != nil {
			// Tags such as "release-1.2" are not supported.
			continue
		}
		version := v.String()
		ov := s.Overrides[version]
		if ov.Skip {
			continue
		}
		obsMin := first(ov.OBSMin, s.OBSMin)
		if obsMin == "" && !s.GitHub.NoBuildspec {
			obsMin = buildspecOBS(ctx, hc, s.GitHub.Repo, r.TagName)
		}
		rel := plugin.Release{
			Version: version, Published: r.PublishedAt,
			OBSMin: obsMin, OBSMax: first(ov.OBSMax, s.OBSMax),
		}
		for _, sel := range selectAssets(s, r, warn) {
			if a, ok := known[sel.asset.URL]; ok && a.Platform == sel.rule.Platform {
				a.OBSMin, a.OBSMax = sel.obsMin, sel.obsMax
				rel.Artifacts = append(rel.Artifacts, a)
				continue
			}
			a, err := verifyAsset(ctx, hc, s, sel.rule, sel.asset, workDir)
			if err != nil {
				warn.add("%s %s (%s): %v", s.ID, version, sel.asset.Name, err)
				continue
			}
			a.OBSMin, a.OBSMax = sel.obsMin, sel.obsMax
			rel.Artifacts = append(rel.Artifacts, a)
		}
		if len(rel.Artifacts) > 0 {
			out = append(out, rel)
		}
	}
	return out
}

// selected is a release asset chosen for the catalog together with the
// OBS range of the resulting artifact.
type selected struct {
	asset          ghrelease.Asset
	rule           AssetRule
	obsMin, obsMax string
}

// selectAssets applies the asset rules of s to a release, or the automatic
// detection when s has no rules.
func selectAssets(s Source, r ghrelease.Release, warn *warnings) []selected {
	if len(s.GitHub.Assets) == 0 {
		return autoWindowsAssets(r.Assets)
	}
	var out []selected
	for _, rule := range s.GitHub.Assets {
		re, err := regexp.Compile(rule.Pattern)
		if err != nil {
			warn.add("%s: invalid pattern %q: %v", s.ID, rule.Pattern, err)
			continue
		}
		var majors []majorAsset
		for _, a := range r.Assets {
			if ignoredAsset(a.Name) {
				continue
			}
			m := re.FindStringSubmatch(a.Name)
			if m == nil {
				continue
			}
			if !rule.OBSFromName {
				out = append(out, selected{asset: a, rule: rule, obsMin: rule.OBSMin, obsMax: rule.OBSMax})
				break
			}
			if len(m) < 2 {
				continue
			}
			if major, err := strconv.Atoi(m[1]); err == nil && major >= 20 && major <= 99 {
				majors = append(majors, majorAsset{asset: a, major: major})
			}
		}
		out = append(out, obsChain(rule, majors, nil)...)
	}
	return out
}

type majorAsset struct {
	asset ghrelease.Asset
	major int
}

// obsChain turns builds for individual OBS major versions into artifacts
// with consecutive ranges: each build covers its major version up to the
// next one that has a build, the newest build is open-ended. A build
// without OBS version in its name (plain) covers everything below the
// oldest major version. The open upper end follows the "best candidate"
// rule: a build for OBS 33 is the best guess for OBS 34 until the author
// publishes one; the per-profile version selection allows a different
// choice.
func obsChain(rule AssetRule, majors []majorAsset, plain *ghrelease.Asset) []selected {
	sort.SliceStable(majors, func(i, j int) bool { return majors[i].major < majors[j].major })
	var out []selected
	for i, m := range majors {
		if i > 0 && majors[i-1].major == m.major {
			continue
		}
		sel := selected{asset: m.asset, rule: rule, obsMin: fmt.Sprintf("%d.0.0", m.major)}
		for _, n := range majors[i+1:] {
			if n.major > m.major {
				sel.obsMax = fmt.Sprintf("%d.0.0", n.major)
				break
			}
		}
		out = append(out, sel)
	}
	if plain != nil {
		sel := selected{asset: *plain, rule: rule}
		if len(majors) > 0 {
			sel.obsMax = fmt.Sprintf("%d.0.0", majors[0].major)
		}
		out = append(out, sel)
	}
	return out
}

var (
	obsMajorInName = regexp.MustCompile(`(?i)(?:^|[-_.])obs[-_]?(\d{2})(?:[-_.]|$)`)
	nameTokens     = regexp.MustCompile(`[-_. ]+`)
)

// ignoredAsset reports assets that never contain a usable Windows x64
// plugin archive.
func ignoredAsset(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "pdb") || strings.Contains(n, "debug") || strings.Contains(n, "dbgsym")
}

// autoWindowsAssets selects the Windows x64 ZIP archives of a release.
// Plugin authors name their archives in many ways, for example
//
//	move-transition-3.2.2-windows-OBS33.zip
//	advanced-scene-switcher-1.37.2-windows-x64-obs32.zip
//	color-monitor-0.10.0-obs32-Windows-x64.zip
//	distroav-6.2.2-windows-x64-portable.zip
//	audio-monitor-0.10.1-windows.zip, ...-windows-programdata.zip
//	Waveform_v1.9.1_Windows_x86_64.zip
//
// Archives for 32 bit or ARM, installers, sources, debug symbols and the
// "legacy" duplicates are skipped. When the name carries an OBS major
// version, one archive per major version is used (see obsChain). Among
// archives of the same kind, the plain one is preferred over "portable"
// and "programdata" variants; the launcher normalises all layouts anyway.
func autoWindowsAssets(assets []ghrelease.Asset) []selected {
	rule := AssetRule{Platform: plugin.PlatformWindowsX64}
	best := map[int]ghrelease.Asset{} // major (0 = none) -> asset
	score := map[int]int{}
	for _, a := range assets {
		n := strings.ToLower(a.Name)
		if !strings.HasSuffix(n, ".zip") || ignoredAsset(n) {
			continue
		}
		n = strings.NewReplacer("x86_64", "x64", "x86-64", "x64", "amd64", "x64").Replace(strings.TrimSuffix(n, ".zip"))
		tokens := map[string]bool{}
		for _, t := range nameTokens.Split(n, -1) {
			tokens[t] = true
		}
		if !tokens["windows"] && !tokens["win64"] && !tokens["win"] {
			continue
		}
		skip := false
		for _, t := range []string{"x86", "win32", "32bit", "arm64", "aarch64", "installer", "setup", "legacy", "source", "src", "macos", "linux"} {
			if tokens[t] {
				skip = true
			}
		}
		if skip {
			continue
		}
		major := 0
		if m := obsMajorInName.FindStringSubmatch(n); m != nil {
			major, _ = strconv.Atoi(m[1])
		}
		sc := 0
		switch {
		case tokens["programdata"]:
			sc = 2
		case tokens["portable"]:
			sc = 1
		}
		if prev, ok := score[major]; !ok || sc < prev {
			best[major], score[major] = a, sc
		}
	}
	var majors []majorAsset
	for m, a := range best {
		if m > 0 {
			majors = append(majors, majorAsset{asset: a, major: m})
		}
	}
	var plain *ghrelease.Asset
	if a, ok := best[0]; ok {
		plain = &a
	}
	return obsChain(rule, majors, plain)
}

// buildspecOBS reads the OBS version a release was built against from
// buildspec.json at tag and returns it as "<major>.<minor>.0". Plugins
// built against a newer libobs usually fail to load in older OBS versions
// because of missing symbols, so this is a sound lower bound. An empty
// string is returned when the file does not exist or has no such entry.
func buildspecOBS(ctx context.Context, hc *http.Client, repo, tag string) string {
	url := "https://raw.githubusercontent.com/" + repo + "/" + tag + "/buildspec.json"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "StudioLauncher-catalog-gen")
	resp, err := hc.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var spec struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&spec); err != nil {
		return ""
	}
	return obsFloor(spec.Dependencies["obs-studio"].Version)
}

// obsFloor turns a buildspec version such as "31.1.1" or "30.0.0-fixmac"
// into "31.1.0" or "30.0.0".
func obsFloor(v string) string {
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return ""
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(strings.TrimRightFunc(parts[1], func(r rune) bool { return r < '0' || r > '9' }))
	if err1 != nil || err2 != nil {
		return ""
	}
	return fmt.Sprintf("%d.%d.0", major, minor)
}

func verifyAsset(ctx context.Context, hc *http.Client, s Source, rule AssetRule, asset ghrelease.Asset, workDir string) (plugin.Artifact, error) {
	format, err := assetFormat(asset.Name)
	if err != nil {
		return plugin.Artifact{}, err
	}
	file := filepath.Join(workDir, s.ID+"-"+asset.Name)
	sum, err := download.File(ctx, asset.URL, file, download.Options{Client: hc, UserAgent: "StudioLauncher-catalog-gen", SHA256: asset.SHA256()})
	if err != nil {
		return plugin.Artifact{}, err
	}
	defer os.Remove(file)
	dir := file + ".d"
	defer os.RemoveAll(dir)
	if err := plugin.Unpack(format, file, dir); err != nil {
		return plugin.Artifact{}, err
	}
	ext := plugin.BinaryExtension(rule.Platform)
	if rule.Layout != nil {
		_, _, err = plugin.ExplicitLayout(dir, *rule.Layout, s.Module, ext)
	} else {
		_, _, err = plugin.DetectLayout(dir, s.Module, ext)
	}
	if err != nil {
		return plugin.Artifact{}, err
	}
	return plugin.Artifact{
		Platform: rule.Platform, Format: format, URL: asset.URL,
		SHA256: sum, Size: asset.Size, Layout: rule.Layout,
	}, nil
}

// assetFormat derives the artifact format from the file name: ZIP archives,
// and Windows installers (.exe), which must be NSIS installers.
func assetFormat(name string) (string, error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".zip":
		return plugin.FormatZip, nil
	case ".exe":
		return plugin.FormatNSIS, nil
	}
	return "", fmt.Errorf("only ZIP archives and NSIS installers are supported")
}

// addFlatpak attaches the Flatpak extension to the newest release, or
// creates a release from the extension's own version when the plugin has no
// GitHub releases in the catalog.
func addFlatpak(ctx context.Context, e *plugin.Entry, s Source, warn *warnings) {
	art := plugin.Artifact{Platform: plugin.PlatformFlatpak, Format: plugin.FormatFlatpak, FlatpakRef: s.Flatpak.Ref}
	version := ""
	if _, err := exec.LookPath("flatpak"); err == nil {
		cmd := exec.CommandContext(ctx, "flatpak", "remote-info", "--user", "flathub", s.Flatpak.Ref+"//stable")
		// Field names in the output are translated; parse the C locale.
		cmd.Env = append(os.Environ(), "LC_ALL=C", "LANGUAGE=")
		out, err := cmd.CombinedOutput()
		if err != nil {
			warn.add("%s: Flatpak extension %s not found on Flathub: %s", s.ID, s.Flatpak.Ref, strings.TrimSpace(string(out)))
			return
		}
		version = remoteInfoVersion(string(out))
	} else {
		slog.Info("flatpak not available; extension reference not verified", "ref", s.Flatpak.Ref)
	}
	if len(e.Releases) > 0 {
		e.Releases[0].Artifacts = append(e.Releases[0].Artifacts, art)
		return
	}
	if _, err := obsver.Parse(version); err != nil {
		warn.add("%s: Flatpak extension has no usable version (%q)", s.ID, version)
		return
	}
	e.Releases = append(e.Releases, plugin.Release{Version: version, OBSMin: s.OBSMin, OBSMax: s.OBSMax, Artifacts: []plugin.Artifact{art}})
}

var versionInText = regexp.MustCompile(`\b(\d+\.\d+(?:\.\d+)?)\b`)

// remoteInfoVersion picks a version from the output of "flatpak
// remote-info". The Version field comes from the extension's AppStream
// data, which some extensions do not have. Then the version in the commit
// subject ("Update to 0.4.0") is used, and as last resort the commit date
// as YYYY.M.D, so that Flatpak-only plugins are still listed.
func remoteInfoVersion(out string) string {
	fields := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), ":"); ok {
			fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	if v := fields["Version"]; v != "" {
		if _, err := obsver.Parse(v); err == nil {
			return v
		}
	}
	if m := versionInText.FindStringSubmatch(fields["Subject"]); m != nil {
		if _, err := obsver.Parse(m[1]); err == nil {
			return m[1]
		}
	}
	if d, err := time.Parse("2006-01-02", strings.Fields(fields["Date"] + " ")[0]); err == nil {
		return fmt.Sprintf("%d.%d.%d", d.Year(), int(d.Month()), d.Day())
	}
	return fields["Version"]
}

// sameContent compares catalogs while ignoring the generation timestamp, so
// that unchanged catalogs do not produce pull requests.
func sameContent(a, b plugin.Catalog) bool {
	a.Generated, b.Generated = time.Time{}, time.Time{}
	a.Revision, b.Revision = 0, 0
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}

func writeSummary(c plugin.Catalog, warn warnings) {
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return
	}
	// The path is provided by the GitHub Actions runner for exactly this
	// purpose.
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600) //nolint:gosec // G703: runner-provided summary file
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "## Plugin catalog\n\n| Plugin | Releases | Platforms |\n|---|---|---|\n")
	for _, e := range c.Plugins {
		platforms := map[string]bool{}
		for _, r := range e.Releases {
			for _, a := range r.Artifacts {
				platforms[a.Platform] = true
			}
		}
		var ps []string
		for p := range platforms {
			ps = append(ps, p)
		}
		sort.Strings(ps)
		fmt.Fprintf(f, "| %s | %d | %s |\n", e.Name, len(e.Releases), strings.Join(ps, ", "))
	}
	if len(warn) > 0 {
		fmt.Fprintf(f, "\n### Warnings\n\n")
		for _, w := range warn {
			fmt.Fprintf(f, "- %s\n", w)
		}
	}
}

func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
