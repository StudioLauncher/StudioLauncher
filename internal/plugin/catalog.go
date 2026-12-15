// Package plugin manages third-party OBS plugins: the catalog of known
// plugins, the local store of downloaded plugins and the per-launch plugin
// tree that is handed to OBS.
//
// # Catalog
//
// The catalog is a JSON document (schema documented in docs/reference/catalog.md)
// listing plugins, their releases, the OBS versions each release supports
// and one artifact per platform with a mandatory SHA-256 digest. Together
// these ranges form the compatibility list between plugin and OBS versions.
// A copy is embedded into the binary, so the launcher works without network
// access. The catalog carries a revision number that the generator
// increments with every change; the launcher replaces the embedded copy
// with a downloaded one only if that has a higher revision. Users can add
// further catalog URLs.
//
// # Store
//
// Downloaded plugins are normalised into a uniform layout regardless of how
// the author packaged them:
//
//	<plugins>/<id>/<version>/<platform>/bin/    module binary and its DLLs
//	<plugins>/<id>/<version>/<platform>/data/   locale files and resources
//	<plugins>/<id>/<version>/<platform>/plugin.json
//
// # Launch tree
//
// At launch the selected plugins are linked into a temporary directory in
// the layout the started OBS version expects (see Assemble). Plugins that are
// not selected are therefore invisible to OBS, which is how per-profile
// plugin activation works without touching the OBS installation.
package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// SchemaVersion is the catalog schema understood by this build.
const SchemaVersion = 1

// Platform identifiers used in catalogs.
const (
	PlatformWindowsX64   = "windows-x64"
	PlatformWindowsARM64 = "windows-arm64"
	PlatformFlatpak      = "flatpak"
)

// Artifact formats.
const (
	FormatZip     = "zip"
	FormatFlatpak = "flatpak"
	// FormatNSIS is a Windows installer built with NSIS. The launcher
	// never runs it; it takes the files the installer would put into the
	// OBS folder out of it (see package nsis).
	FormatNSIS = "nsis"
)

// Catalog is the root document.
type Catalog struct {
	Schema int `json:"schema"`
	// Revision increases with every content change of the project catalog.
	Revision  int       `json:"revision,omitempty"`
	Generated time.Time `json:"generated,omitzero"`
	Plugins   []Entry   `json:"plugins"`
}

// Entry describes one plugin.
type Entry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Module is the binary base name without extension. It may be empty
	// for plugins that are only offered as Flatpak extensions; the
	// launcher then reads the module names from the installed extension.
	Module      string            `json:"module,omitempty"`
	Author      string            `json:"author,omitempty"`
	Homepage    string            `json:"homepage,omitempty"`
	License     string            `json:"license,omitempty"`
	Description map[string]string `json:"description,omitempty"` // language tag -> text
	Releases    []Release         `json:"releases"`
}

// Release is one published version of a plugin.
type Release struct {
	Version   string     `json:"version"`
	Published time.Time  `json:"published,omitzero"`
	OBSMin    string     `json:"obs_min,omitempty"` // inclusive
	OBSMax    string     `json:"obs_max,omitempty"` // exclusive
	Artifacts []Artifact `json:"artifacts"`
}

// Artifact is the download for one platform.
type Artifact struct {
	Platform string `json:"platform"`
	Format   string `json:"format"`
	URL      string `json:"url,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Size     int64  `json:"size,omitempty"`
	// OBSMin/OBSMax narrow the release range for this artifact, which
	// allows different packages for different OBS generations.
	OBSMin string `json:"obs_min,omitempty"`
	OBSMax string `json:"obs_max,omitempty"`
	// Layout optionally names the directories inside the archive. When
	// omitted the layout is detected (see DetectLayout).
	Layout *Layout `json:"layout,omitempty"`
	// FlatpakRef is the Flatpak extension id, e.g.
	// "com.obsproject.Studio.Plugin.MoveTransition".
	FlatpakRef string `json:"flatpak_ref,omitempty"`
	// FlatpakCommit is the Flathub commit of the extension build that
	// contains this release. The launcher deploys it with
	// `flatpak update --commit`; without it, only the newest build on
	// Flathub can be installed.
	FlatpakCommit string `json:"flatpak_commit,omitempty"`
}

// Layout names the binary and data directories inside an archive, relative
// to the archive root and using forward slashes.
type Layout struct {
	Bin  string `json:"bin"`
	Data string `json:"data,omitempty"`
}

// Text returns the description in the preferred language, falling back to
// English and then to any available text.
func (e Entry) Text(lang string) string {
	if t, ok := e.Description[lang]; ok {
		return t
	}
	if t, ok := e.Description["en"]; ok {
		return t
	}
	for _, t := range e.Description {
		return t
	}
	return ""
}

// Find returns the entry with the given id.
func (c Catalog) Find(id string) (Entry, bool) {
	for _, e := range c.Plugins {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// Candidate is a release/artifact pair selected for a platform and OBS
// version.
type Candidate struct {
	Entry    Entry
	Release  Release
	Artifact Artifact
}

// Compatible reports whether the catalog lists the candidate as working
// with OBS version obs.
func (c Candidate) Compatible(obs obsver.Version) bool {
	return obs.InRange(c.Release.OBSMin, c.Release.OBSMax) && obs.InRange(c.Artifact.OBSMin, c.Artifact.OBSMax)
}

// Range returns the effective OBS range of the candidate as inclusive
// minimum and exclusive maximum; empty strings mean unbounded.
func (c Candidate) Range() (minVersion, maxVersion string) {
	minVersion, maxVersion = c.Release.OBSMin, c.Release.OBSMax
	if c.Artifact.OBSMin != "" && (minVersion == "" || versionLess(minVersion, c.Artifact.OBSMin)) {
		minVersion = c.Artifact.OBSMin
	}
	if c.Artifact.OBSMax != "" && (maxVersion == "" || versionLess(c.Artifact.OBSMax, maxVersion)) {
		maxVersion = c.Artifact.OBSMax
	}
	return minVersion, maxVersion
}

// versionLess compares two version strings; unparsable values sort first.
func versionLess(a, b string) bool {
	va, _ := obsver.Parse(a)
	vb, _ := obsver.Parse(b)
	return va.Less(vb)
}

// Choice is one selectable release of a plugin for a platform.
type Choice struct {
	Candidate
	// Compatible is true when the catalog lists the release as working
	// with the OBS version the choices were computed for.
	Compatible bool
}

// Choices returns one entry per release of e that offers an artifact for
// platform, newest release first. When a release has several artifacts for
// the platform (builds for different OBS generations), the compatible one
// is used, otherwise the one built for the newest OBS below obs, otherwise
// the first.
func (e Entry) Choices(platform string, obs obsver.Version) []Choice {
	var out []Choice
	for _, r := range e.Releases {
		if _, err := obsver.Parse(r.Version); err != nil {
			continue
		}
		var pick *Choice
		for _, a := range r.Artifacts {
			if a.Platform != platform {
				continue
			}
			c := Choice{Candidate: Candidate{Entry: e, Release: r, Artifact: a}}
			c.Compatible = c.Candidate.Compatible(obs)
			switch {
			case pick == nil:
				pick = &c
			case c.Compatible && !pick.Compatible:
				pick = &c
			case !c.Compatible && !pick.Compatible && closerBelow(c.Candidate, pick.Candidate, obs):
				pick = &c
			}
		}
		if pick != nil {
			out = append(out, *pick)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return versionLess(out[j].Release.Version, out[i].Release.Version)
	})
	return out
}

// closerBelow reports whether a was built for a newer OBS than b while
// still starting at or below obs.
func closerBelow(a, b Candidate, obs obsver.Version) bool {
	amin, _ := a.Range()
	bmin, _ := b.Range()
	if amin == "" || !obs.AtLeast(amin) {
		return false
	}
	return bmin == "" || !obs.AtLeast(bmin) || versionLess(bmin, amin)
}

// Best returns the newest release of e that offers an artifact for platform
// and supports obs.
func (e Entry) Best(platform string, obs obsver.Version) (Candidate, bool) {
	for _, c := range e.Choices(platform, obs) {
		if c.Compatible {
			return c.Candidate, true
		}
	}
	return Candidate{}, false
}

// Select returns the release to use: the pinned version if the catalog
// lists it for platform (whether compatible or not), otherwise the best
// compatible release. pinned may be empty for automatic selection.
func (e Entry) Select(platform string, obs obsver.Version, pinned string) (Choice, bool) {
	choices := e.Choices(platform, obs)
	if pinned != "" {
		for _, c := range choices {
			if c.Release.Version == pinned {
				return c, true
			}
		}
	}
	for _, c := range choices {
		if c.Compatible {
			return c, true
		}
	}
	return Choice{}, false
}

// FlatpakRef returns the Flatpak extension id of e, taken from the first
// (newest) release with a Flatpak artifact, or "" when there is none.
func (e Entry) FlatpakRef() string {
	for _, r := range e.Releases {
		for _, a := range r.Artifacts {
			if a.Platform == PlatformFlatpak && a.FlatpakRef != "" {
				return a.FlatpakRef
			}
		}
	}
	return ""
}

// FlatpakCommits returns the Flathub commits the catalog lists for release
// version of e.
func (e Entry) FlatpakCommits(version string) []string {
	var out []string
	for _, r := range e.Releases {
		if r.Version != version {
			continue
		}
		for _, a := range r.Artifacts {
			if a.Platform == PlatformFlatpak && a.FlatpakCommit != "" {
				out = append(out, a.FlatpakCommit)
			}
		}
	}
	return out
}

// Supports reports whether any release of e targets platform.
func (e Entry) Supports(platform string) bool {
	for _, r := range e.Releases {
		for _, a := range r.Artifacts {
			if a.Platform == platform {
				return true
			}
		}
	}
	return false
}

// SystemNames returns the operating systems e is available for, as shown
// to users: "Windows", "Windows (ARM)" and "Linux" (Flatpak), joined with
// ", ".
func (e Entry) SystemNames() string {
	order := []string{PlatformWindowsX64, PlatformWindowsARM64, PlatformFlatpak}
	names := map[string]string{
		PlatformWindowsX64:   "Windows",
		PlatformWindowsARM64: "Windows (ARM)",
		PlatformFlatpak:      "Linux",
	}
	var out []string
	for _, p := range order {
		if e.Supports(p) {
			out = append(out, names[p])
		}
	}
	return strings.Join(out, ", ")
}

// Validate checks structural rules that the launcher relies on. It is used
// by the catalog generator and by tests; at runtime invalid entries are
// skipped instead of rejecting the whole catalog.
func (c Catalog) Validate() []error {
	var errs []error
	ids := map[string]bool{}
	for _, e := range c.Plugins {
		if err := e.validate(); err != nil {
			errs = append(errs, fmt.Errorf("plugin %q: %w", e.ID, err))
		}
		if ids[e.ID] {
			errs = append(errs, fmt.Errorf("plugin %q: duplicate id", e.ID))
		}
		ids[e.ID] = true
	}
	return errs
}

func (e Entry) validate() error {
	switch {
	case e.ID == "" || strings.ContainsAny(e.ID, `/\ .`):
		return fmt.Errorf("invalid id")
	case strings.ContainsAny(e.Module, `/\`):
		return fmt.Errorf("invalid module name")
	case e.Module == "" && (e.hasFormat(FormatZip) || e.hasFormat(FormatNSIS)):
		return fmt.Errorf("module name is required for ZIP and NSIS artifacts")
	case e.Name == "":
		return fmt.Errorf("missing name")
	}
	for _, r := range e.Releases {
		if _, err := obsver.Parse(r.Version); err != nil {
			return fmt.Errorf("release %q: %w", r.Version, err)
		}
		if strings.ContainsAny(r.Version, `/\`) {
			return fmt.Errorf("release %q: invalid characters", r.Version)
		}
		for _, v := range []string{r.OBSMin, r.OBSMax} {
			if _, err := obsver.Parse(v); v != "" && err != nil {
				return fmt.Errorf("release %s: OBS version %q: %w", r.Version, v, err)
			}
		}
		for _, a := range r.Artifacts {
			switch a.Format {
			case FormatZip, FormatNSIS:
				if !strings.HasPrefix(a.URL, "https://") {
					return fmt.Errorf("release %s/%s: artifact URL must use https", r.Version, a.Platform)
				}
				if len(a.SHA256) != 64 {
					return fmt.Errorf("release %s/%s: sha256 missing or malformed", r.Version, a.Platform)
				}
			case FormatFlatpak:
				if a.FlatpakRef == "" {
					return fmt.Errorf("release %s: flatpak_ref missing", r.Version)
				}
				if a.FlatpakCommit != "" && !isCommit(a.FlatpakCommit) {
					return fmt.Errorf("release %s: malformed flatpak_commit", r.Version)
				}
			default:
				return fmt.Errorf("release %s/%s: unknown format %q", r.Version, a.Platform, a.Format)
			}
			for _, v := range []string{a.OBSMin, a.OBSMax} {
				if _, err := obsver.Parse(v); v != "" && err != nil {
					return fmt.Errorf("release %s/%s: OBS version %q: %w", r.Version, a.Platform, v, err)
				}
			}
		}
	}
	return nil
}

// isCommit reports whether s is an OSTree commit checksum (64 lower-case
// hexadecimal digits).
func isCommit(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func (e Entry) hasFormat(format string) bool {
	for _, r := range e.Releases {
		for _, a := range r.Artifacts {
			if a.Format == format {
				return true
			}
		}
	}
	return false
}

// Parse decodes a catalog and drops entries that fail validation or use a
// newer schema.
func Parse(data []byte) (Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return Catalog{}, fmt.Errorf("decode catalog: %w", err)
	}
	if c.Schema > SchemaVersion {
		return Catalog{}, fmt.Errorf("catalog schema %d is newer than supported schema %d", c.Schema, SchemaVersion)
	}
	valid := c.Plugins[:0]
	for _, e := range c.Plugins {
		if e.validate() == nil {
			valid = append(valid, e)
		}
	}
	c.Plugins = valid
	return c, nil
}

// Merge combines catalogs. Entries of later catalogs replace entries with
// the same id from earlier ones. The result is sorted by name.
func Merge(cs ...Catalog) Catalog {
	byID := map[string]Entry{}
	var gen time.Time
	rev := 0
	for _, c := range cs {
		if c.Generated.After(gen) {
			gen = c.Generated
		}
		rev = max(rev, c.Revision)
		for _, e := range c.Plugins {
			byID[e.ID] = e
		}
	}
	out := Catalog{Schema: SchemaVersion, Revision: rev, Generated: gen}
	for _, e := range byID {
		out.Plugins = append(out.Plugins, e)
	}
	sort.Slice(out.Plugins, func(i, j int) bool {
		return strings.ToLower(out.Plugins[i].Name) < strings.ToLower(out.Plugins[j].Name)
	})
	return out
}

// Fetch downloads a catalog from url and stores a copy in cacheFile. On
// failure the cached copy is returned together with the error.
func Fetch(ctx context.Context, hc *http.Client, url, userAgent, cacheFile string) (Catalog, error) {
	cached := func() (Catalog, bool) {
		var c Catalog
		if cacheFile == "" || jsonfile.Read(cacheFile, &c) != nil {
			return Catalog{}, false
		}
		return c, true
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Catalog{}, err
	}
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		if c, ok := cached(); ok {
			return c, fmt.Errorf("fetch catalog %s (using cache): %w", url, err)
		}
		return Catalog{}, fmt.Errorf("fetch catalog %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if c, ok := cached(); ok {
			return c, fmt.Errorf("fetch catalog %s: HTTP %d (using cache)", url, resp.StatusCode)
		}
		return Catalog{}, fmt.Errorf("fetch catalog %s: HTTP %d", url, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return Catalog{}, err
	}
	c, err := Parse(data)
	if err != nil {
		return Catalog{}, err
	}
	if cacheFile != "" {
		_ = jsonfile.Write(cacheFile, c)
	}
	return c, nil
}
