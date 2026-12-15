package obsruntime

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// Plugin extension builds
//
// Flathub offers the newest build of a plugin extension and keeps the
// history of earlier builds: `flatpak update --commit=<commit> <ref>`
// deploys any of them again. Which build contains which plugin version
// comes from two sources:
//
//   - the plugin catalog, which lists the Flathub commit of every release
//     it knows a build of (see tools/catalog-gen);
//   - extensions.json in the backend folder, in which the launcher records
//     every build it deploys, with the version `flatpak info` reports.
//
// A start deploys, per selected extension, the build of the requested
// version: the version pinned in the profile, otherwise the newest release
// the catalog lists for the OBS version. Without a known build of that
// version the newest build on Flathub is installed. If the catalog lists
// no compatible release, the installed build stays unchanged. The build
// that was deployed before is recorded first, so switching never removes
// the way back. Extensions are deployed per OBS installation; each OBS
// version keeps its own builds.

// ExtensionRequest selects the build of a plugin extension for a start.
type ExtensionRequest struct {
	// Ref is the extension id, for example
	// com.obsproject.Studio.Plugin.MoveTransition.
	Ref string
	// Version is the plugin version to deploy. Empty selects the newest
	// build on Flathub.
	Version string
	// Commits are the Flathub builds the catalog lists for Version.
	Commits []string
	// Pinned marks a Version chosen in the launch profile.
	Pinned bool
	// Keep leaves an installed build unchanged; the catalog lists no
	// release that is compatible with the OBS version.
	Keep bool
}

// Extension is a deployed build of a plugin extension.
type Extension struct {
	Ref     string
	Version string
	Commit  string
}

// Label returns the version of e, or the beginning of its commit when the
// version is unknown.
func (e Extension) Label() string {
	if e.Version != "" || len(e.Commit) < 12 {
		return e.Version
	}
	return e.Commit[:12]
}

// Errors of DeployExtension. With ErrExtensionNotUpdated and
// ErrExtensionVersionUnknown the returned Extension is the build that is
// installed and can be used.
var (
	// ErrExtensionNotUpdated: switching to the requested build failed
	// (for example without network access); the previous build is kept.
	ErrExtensionNotUpdated = errors.New("the plugin extension could not be switched to the requested build")
	// ErrExtensionVersionUnknown: no Flathub build of the pinned version
	// is known; the newest build is used.
	ErrExtensionVersionUnknown = errors.New("no Flathub build of this plugin version is known")
	// ErrExtensionMissing: the extension is not installed, and the catalog
	// lists no compatible build to install.
	ErrExtensionMissing = errors.New("the plugin extension is not installed")
)

// extensionRecord is one deployed build in extensions.json.
type extensionRecord struct {
	Version string    `json:"version"`
	Commit  string    `json:"commit"`
	Seen    time.Time `json:"seen"`
}

// extensionLog is the content of extensions.json, keyed by extension ref.
type extensionLog struct {
	Extensions map[string][]extensionRecord `json:"extensions"`
}

func (b *FlatpakBackend) extensionLogPath() string { return filepath.Join(b.Dir, "extensions.json") }

func (b *FlatpakBackend) readExtensionLog() extensionLog {
	var l extensionLog
	if err := jsonfile.ReadOptional(b.extensionLogPath(), &l); err != nil {
		slog.Warn("reading plugin extension log failed", "err", err)
	}
	if l.Extensions == nil {
		l.Extensions = map[string][]extensionRecord{}
	}
	return l
}

// recordExtension adds a deployed build to extensions.json. Builds without
// a version are not recorded: they could not be chosen.
func (b *FlatpakBackend) recordExtension(e Extension) {
	if e.Ref == "" || e.Commit == "" || e.Version == "" {
		return
	}
	b.extMu.Lock()
	defer b.extMu.Unlock()
	l := b.readExtensionLog()
	recs := l.Extensions[e.Ref]
	now := time.Now().UTC()
	found := false
	for i := range recs {
		if recs[i].Commit == e.Commit {
			recs[i].Version, recs[i].Seen, found = e.Version, now, true
		}
	}
	if !found {
		recs = append(recs, extensionRecord{Version: e.Version, Commit: e.Commit, Seen: now})
	}
	l.Extensions[e.Ref] = recs
	if err := jsonfile.Write(b.extensionLogPath(), l); err != nil {
		slog.Warn("writing plugin extension log failed", "err", err)
	}
}

// recordedVersion returns the recorded version of a commit.
func (b *FlatpakBackend) recordedVersion(ref, commit string) string {
	b.extMu.Lock()
	defer b.extMu.Unlock()
	for _, r := range b.readExtensionLog().Extensions[ref] {
		if r.Commit == commit {
			return r.Version
		}
	}
	return ""
}

// recordedCommits returns the commits recorded for version, most recently
// used first.
func (b *FlatpakBackend) recordedCommits(ref, version string) []string {
	b.extMu.Lock()
	defer b.extMu.Unlock()
	var recs []extensionRecord
	for _, r := range b.readExtensionLog().Extensions[ref] {
		if r.Version == version {
			recs = append(recs, r)
		}
	}
	sort.SliceStable(recs, func(i, j int) bool { return recs[i].Seen.After(recs[j].Seen) })
	out := make([]string, len(recs))
	for i, r := range recs {
		out[i] = r.Commit
	}
	return out
}

// extensionVersions returns the recorded versions of ref, newest first.
func (b *FlatpakBackend) extensionVersions(ref string) []string {
	b.extMu.Lock()
	defer b.extMu.Unlock()
	seen := map[string]bool{}
	var out []string
	for _, r := range b.readExtensionLog().Extensions[ref] {
		if !seen[r.Version] {
			seen[r.Version] = true
			out = append(out, r.Version)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return versionLess(out[j], out[i]) })
	return out
}

// versionLess orders plugin versions; versions that are no version numbers
// sort before all others, by text.
func versionLess(a, b string) bool {
	va, errA := obsver.Parse(a)
	vb, errB := obsver.Parse(b)
	switch {
	case errA == nil && errB == nil:
		return va.Less(vb)
	case errA != nil && errB != nil:
		return a < b
	default:
		return errA != nil
	}
}

// deployedExtension returns the build of ref deployed in the installation
// dir. Builds whose metadata carries no version get the recorded one.
func (b *FlatpakBackend) deployedExtension(ctx context.Context, dir, ref string) (Extension, bool) {
	commit := b.installedCommit(ctx, dir, ref)
	if commit == "" {
		return Extension{}, false
	}
	v, _ := b.installedVersion(ctx, dir, ref)
	if v == "" {
		v = b.recordedVersion(ref, commit)
	}
	return Extension{Ref: ref, Version: v, Commit: commit}, true
}

// deployExtension deploys the build of an extension that r selects into the
// installation of inst; see "Plugin extension builds" above.
func (b *FlatpakBackend) deployExtension(ctx context.Context, inst Installed, r ExtensionRequest) (Extension, error) {
	cur, have := b.deployedExtension(ctx, inst.Path, r.Ref)
	if have {
		// Keeps the way back to the build used so far.
		b.recordExtension(cur)
	}
	if r.Keep {
		if have {
			return cur, nil
		}
		return Extension{}, fmt.Errorf("%s: %w", r.Ref, ErrExtensionMissing)
	}
	if r.Version == "" {
		return b.deployNewest(ctx, inst, r, cur, have)
	}
	if have && cur.Version == r.Version {
		return cur, nil
	}

	candidates := b.recordedCommits(r.Ref, r.Version)
	for _, c := range r.Commits {
		if !slices.Contains(candidates, c) {
			candidates = append(candidates, c)
		}
	}
	if len(candidates) == 0 {
		// No build of the version is known: the newest one is used. A
		// pinned version that it does not match is reported.
		got, err := b.deployNewest(ctx, inst, r, cur, have)
		if err == nil && r.Pinned && got.Version != r.Version {
			err = fmt.Errorf("%s %s: %w", r.Ref, r.Version, ErrExtensionVersionUnknown)
		}
		return got, err
	}

	if !have {
		if err := b.installExtension(ctx, inst, r.Ref); err != nil {
			return Extension{}, err
		}
	}
	for _, c := range candidates {
		got, ok := b.deployedExtension(ctx, inst.Path, r.Ref)
		if !ok || got.Commit != c {
			if _, err := b.run(ctx, inst.Path, "--user", "update", "--noninteractive", "-y", "--commit="+c, r.Ref); err != nil {
				slog.Warn("deploying a plugin build failed", "ref", r.Ref, "version", r.Version, "commit", c, "err", err)
				continue
			}
			got, ok = b.deployedExtension(ctx, inst.Path, r.Ref)
		}
		if ok && got.Commit == c {
			if got.Version == "" {
				got.Version = r.Version
			}
			b.recordExtension(got)
			return got, nil
		}
	}
	got, ok := b.deployedExtension(ctx, inst.Path, r.Ref)
	if !ok {
		return Extension{}, fmt.Errorf("plugin extension %s is not installed", r.Ref)
	}
	b.recordExtension(got)
	return got, fmt.Errorf("%s %s: %w", r.Ref, r.Version, ErrExtensionNotUpdated)
}

// deployNewest installs the extension or updates it to the newest build on
// Flathub. A build whose metadata carries no version is named r.Version.
// If the update fails, the installed build stays.
func (b *FlatpakBackend) deployNewest(ctx context.Context, inst Installed, r ExtensionRequest, cur Extension, have bool) (Extension, error) {
	if !have {
		if err := b.installExtension(ctx, inst, r.Ref); err != nil {
			return Extension{}, err
		}
	} else if _, err := b.run(ctx, inst.Path, "--user", "update", "--noninteractive", "-y", r.Ref); err != nil {
		return cur, fmt.Errorf("update %s: %w: %w", r.Ref, ErrExtensionNotUpdated, err)
	}
	got, ok := b.deployedExtension(ctx, inst.Path, r.Ref)
	if !ok {
		return Extension{}, fmt.Errorf("plugin extension %s is missing after its installation", r.Ref)
	}
	if got.Version == "" && !r.Pinned {
		got.Version = r.Version
	}
	b.recordExtension(got)
	return got, nil
}
