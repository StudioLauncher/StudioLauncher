package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/flatpakinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// Flathub builds of plugin extensions
//
// Flathub serves the newest build of an extension and keeps the history of
// earlier builds, which `flatpak update --commit=<commit>` deploys again.
// Which plugin version a build contains is reliably known only after
// installing it (`flatpak info`); the AppStream data of the remote may lag
// behind the newest build. The generator therefore records the version of every build as a
// Flatpak artifact of the matching release (flatpak_commit) and carries
// these artifacts over from the previous catalog. The catalog thus becomes
// a record of the builds a launcher can install and return to.
//
// Per extension and run:
//
//  1. `flatpak remote-info --log` lists the newest build and the history;
//  2. up to maxVerifyBuilds builds without known version are installed into
//     a scratch installation, newest first, and their version is read with
//     `flatpak info` (see builds for the fallbacks);
//  3. every known build is attached to the release of its version. Builds
//     of versions that have no GitHub release in the catalog get a release
//     of their own. A version is represented by its newest build.
//
// Without the flatpak command the Flatpak artifacts of the previous catalog
// are kept unchanged.

const (
	flathubRepoURL = "https://dl.flathub.org/repo/flathub.flatpakrepo"
	flatpakBranch  = "stable"
	// maxVerifyBuilds bounds the builds installed per extension and run;
	// later runs continue with the rest of the history.
	maxVerifyBuilds = 10
	// maxFlatpakBuilds bounds the builds listed per plugin.
	maxFlatpakBuilds = 30
)

// flatpakBuild is a Flathub build of an extension and the plugin version it
// contains.
type flatpakBuild struct {
	Commit  string
	Version string
	Date    time.Time
}

// flatpakRunner runs the flatpak command with FLATPAK_USER_DIR set to
// userDir (the default user installation when empty).
type flatpakRunner func(ctx context.Context, userDir string, args ...string) ([]byte, error)

func execFlatpak(ctx context.Context, userDir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "flatpak", args...)
	// Field names in the output are translated; parse the C locale.
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANGUAGE=")
	if userDir != "" {
		cmd.Env = append(cmd.Env, "FLATPAK_USER_DIR="+userDir)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("flatpak %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// flathub reads extension builds from Flathub.
type flathub struct {
	run flatpakRunner
	// scratch is the installation used to read the version of older
	// builds.
	scratch   string
	prepared  bool
	installed map[string]bool
	failed    map[string]bool // extensions that could not be installed
}

func newFlathub(run flatpakRunner, workDir string) *flathub {
	return &flathub{run: run, scratch: filepath.Join(workDir, "flatpak"), installed: map[string]bool{}, failed: map[string]bool{}}
}

// errNoVersion is returned by versionOf for builds whose metadata carries
// no version.
var errNoVersion = errors.New("the build carries no version")

// builds returns the builds of ref with known version, newest first.
// known maps commits to versions recorded earlier. The version of a build
// comes from known, otherwise from its metadata after installing it, and
// for builds without version in their metadata from the build date
// (YYYY.M.D). The AppStream version of the remote is used only for the
// newest build and only when it cannot be installed, because it may lag
// behind the build.
func (f *flathub) builds(ctx context.Context, ref string, known map[string]string, warn func(string, ...any)) ([]flatpakBuild, error) {
	out, err := f.run(ctx, "", "--user", "remote-info", "--log", "flathub", ref+"//"+flatpakBranch)
	if err != nil {
		return nil, err
	}
	head, history := flatpakinfo.Parse(out)
	if head["Commit"] == "" {
		return nil, fmt.Errorf("no commit in the remote-info output of %s", ref)
	}
	var builds []flatpakBuild
	seen := map[string]bool{}
	verified := 0
	for i, h := range append([]flatpakinfo.Block{head}, history...) {
		c := h["Commit"]
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		b := flatpakBuild{Commit: c, Date: flatpakinfo.ParseDate(h["Date"])}
		if v, ok := known[c]; ok {
			b.Version = v
			builds = append(builds, b)
			continue
		}
		if f.failed[ref] || verified >= maxVerifyBuilds {
			if i == 0 {
				if b.Version = appstreamVersion(head); b.Version != "" {
					builds = append(builds, b)
				}
			}
			continue
		}
		verified++
		v, err := f.versionOf(ctx, ref, c)
		switch {
		case err == nil:
			b.Version = v
		case errors.Is(err, errNoVersion) && !b.Date.IsZero():
			b.Version = dateVersion(b.Date)
		default:
			warn("%s: version of build %.12s unknown: %v", ref, c, err)
			if i == 0 {
				b.Version = appstreamVersion(head)
			}
		}
		if b.Version != "" {
			builds = append(builds, b)
		}
	}
	return builds, nil
}

// versionOf installs build commit of ref into the scratch installation and
// returns the plugin version its metadata carries. If the extension cannot
// be installed at all, later builds of it are not tried in this run.
func (f *flathub) versionOf(ctx context.Context, ref, commit string) (string, error) {
	full := ref + "//" + flatpakBranch
	if !f.prepared {
		if _, err := f.run(ctx, f.scratch, "--user", "remote-add", "--if-not-exists", "flathub", flathubRepoURL); err != nil {
			return "", err
		}
		f.prepared = true
	}
	if !f.installed[ref] {
		if _, err := f.run(ctx, f.scratch, "--user", "install", "--noninteractive", "-y", "--no-deps", "--no-related", "flathub", full); err != nil {
			f.failed[ref] = true
			return "", err
		}
		f.installed[ref] = true
	}
	if _, err := f.run(ctx, f.scratch, "--user", "update", "--noninteractive", "-y", "--no-deps", "--no-related", "--commit="+commit, full); err != nil {
		return "", err
	}
	got, err := f.run(ctx, f.scratch, "--user", "info", "--show-commit", full)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(got)) != commit {
		return "", fmt.Errorf("flatpak deployed %s instead", strings.TrimSpace(string(got)))
	}
	out, err := f.run(ctx, f.scratch, "--user", "info", full)
	if err != nil {
		return "", err
	}
	head, _ := flatpakinfo.Parse(out)
	v, err := obsver.Parse(head["Version"])
	if err != nil {
		return "", fmt.Errorf("%w (%q)", errNoVersion, head["Version"])
	}
	return v.String(), nil
}

// appstreamVersion returns the version in the AppStream data of the
// remote, as printed by `flatpak remote-info`, normalised like the versions
// of GitHub releases.
func appstreamVersion(b flatpakinfo.Block) string {
	if v, err := obsver.Parse(b["Version"]); b["Version"] != "" && err == nil {
		return v.String()
	}
	return ""
}

// dateVersion names a build without version by its date.
func dateVersion(t time.Time) string {
	return fmt.Sprintf("%d.%d.%d", t.Year(), int(t.Month()), t.Day())
}

// knownBuilds returns the Flatpak builds of ref that the entry prev lists,
// as commit -> version.
func knownBuilds(prev plugin.Entry, ref string) map[string]string {
	out := map[string]string{}
	for _, r := range prev.Releases {
		for _, a := range r.Artifacts {
			if a.Platform == plugin.PlatformFlatpak && a.FlatpakRef == ref && a.FlatpakCommit != "" {
				out[a.FlatpakCommit] = r.Version
			}
		}
	}
	return out
}

// attachFlatpak adds the builds to e: each version's newest build becomes
// the Flatpak artifact of the release of that version, or of a new release
// when e has none (with the OBS range and date of that release in prev, if
// listed there). Builds from history and known builds are merged; at most
// maxFlatpakBuilds versions are kept, the newest ones. Releases are sorted
// newest version first.
func attachFlatpak(e *plugin.Entry, s Source, builds []flatpakBuild, known map[string]string, prev plugin.Entry) {
	best := map[string]flatpakBuild{}
	add := func(b flatpakBuild) {
		if ov := s.Overrides[b.Version]; ov.Skip {
			return
		}
		cur, ok := best[b.Version]
		if !ok || (cur.Date.IsZero() && !b.Date.IsZero()) || b.Date.After(cur.Date) {
			best[b.Version] = b
		}
	}
	for _, b := range builds {
		add(b)
	}
	commits := make([]string, 0, len(known))
	for c := range known {
		commits = append(commits, c)
	}
	sort.Strings(commits)
	for _, c := range commits {
		if _, ok := best[known[c]]; !ok {
			add(flatpakBuild{Commit: c, Version: known[c]})
		}
	}

	versions := make([]string, 0, len(best))
	for v := range best {
		versions = append(versions, v)
	}
	sort.Slice(versions, func(i, j int) bool { return versionAfter(versions[i], versions[j]) })
	if len(versions) > maxFlatpakBuilds {
		versions = versions[:maxFlatpakBuilds]
	}
	for _, v := range versions {
		b := best[v]
		art := plugin.Artifact{Platform: plugin.PlatformFlatpak, Format: plugin.FormatFlatpak, FlatpakRef: s.Flatpak.Ref, FlatpakCommit: b.Commit}
		i := slicesIndex(e.Releases, v)
		if i < 0 {
			ov := s.Overrides[v]
			rel := plugin.Release{
				Version: v, Published: b.Date,
				OBSMin: first(ov.OBSMin, s.OBSMin), OBSMax: first(ov.OBSMax, s.OBSMax),
			}
			if j := slicesIndex(prev.Releases, v); j >= 0 {
				old := prev.Releases[j]
				rel.OBSMin, rel.OBSMax = old.OBSMin, old.OBSMax
				if !old.Published.IsZero() {
					rel.Published = old.Published
				}
			}
			e.Releases = append(e.Releases, rel)
			i = len(e.Releases) - 1
		}
		e.Releases[i].Artifacts = append(e.Releases[i].Artifacts, art)
	}
	sort.SliceStable(e.Releases, func(i, j int) bool { return versionAfter(e.Releases[i].Version, e.Releases[j].Version) })
}

// slicesIndex returns the index of the release with version v, or -1.
func slicesIndex(rels []plugin.Release, v string) int {
	for i, r := range rels {
		if r.Version == v {
			return i
		}
	}
	return -1
}

// versionAfter orders versions newest first.
func versionAfter(a, b string) bool {
	va, errA := obsver.Parse(a)
	vb, errB := obsver.Parse(b)
	if errA != nil || errB != nil {
		return a > b
	}
	return vb.Less(va)
}

// carryOverFlatpak copies the Flatpak artifacts of prev into e, attaching
// them to releases of the same version or adding those releases. It is
// used when Flathub cannot be read.
func carryOverFlatpak(e *plugin.Entry, prev plugin.Entry) bool {
	found := false
	for _, r := range prev.Releases {
		for _, a := range r.Artifacts {
			if a.Platform != plugin.PlatformFlatpak {
				continue
			}
			found = true
			i := slicesIndex(e.Releases, r.Version)
			if i < 0 {
				e.Releases = append(e.Releases, plugin.Release{Version: r.Version, Published: r.Published, OBSMin: r.OBSMin, OBSMax: r.OBSMax})
				i = len(e.Releases) - 1
			}
			e.Releases[i].Artifacts = append(e.Releases[i].Artifacts, a)
		}
	}
	sort.SliceStable(e.Releases, func(i, j int) bool { return versionAfter(e.Releases[i].Version, e.Releases[j].Version) })
	return found
}

// addFlatpak adds the Flathub builds of the extension of s to e.
func addFlatpak(ctx context.Context, fh *flathub, e *plugin.Entry, s Source, prev plugin.Entry, warn *warnings) {
	ref := s.Flatpak.Ref
	if fh == nil {
		if !carryOverFlatpak(e, prev) {
			warn.add("%s: flatpak is not available; the extension %s is not listed", s.ID, ref)
		}
		return
	}
	known := knownBuilds(prev, ref)
	builds, err := fh.builds(ctx, ref, known, func(format string, args ...any) { warn.add(s.ID+": "+format, args...) })
	if err != nil {
		warn.add("%s: Flatpak extension %s not readable on Flathub: %v", s.ID, ref, err)
		carryOverFlatpak(e, prev)
		return
	}
	attachFlatpak(e, s, builds, known, prev)
}
