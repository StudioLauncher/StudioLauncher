package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

func commit(c byte) string { return strings.Repeat(string(c), 64) }

// fakeFlathub simulates `flatpak remote-info --log` for one extension and
// a scratch installation into which builds can be deployed.
type fakeFlathub struct {
	log      string
	versions map[string]string // commit -> version reported by flatpak info
	deployed string
	installs int
}

func (f *fakeFlathub) run(_ context.Context, userDir string, args ...string) ([]byte, error) {
	cmd := strings.Join(args, " ")
	switch {
	case strings.Contains(cmd, "remote-info --log"):
		if userDir != "" {
			return nil, errors.New("remote-info must use the default installation")
		}
		return []byte(f.log), nil
	case strings.Contains(cmd, "remote-add"):
	case strings.Contains(cmd, " install "):
		f.installs++
	case strings.Contains(cmd, " update "):
		for _, a := range args {
			if c, ok := strings.CutPrefix(a, "--commit="); ok {
				f.deployed = c
			}
		}
	case strings.Contains(cmd, "info --show-commit"):
		return []byte(f.deployed + "\n"), nil
	case strings.Contains(cmd, " info "):
		return []byte("        ID: x\n   Version: " + f.versions[f.deployed] + "\n"), nil
	}
	return nil, nil
}

const extLog = `        ID: com.obsproject.Studio.Plugin.Test
       Ref: runtime/com.obsproject.Studio.Plugin.Test/x86_64/stable
   Version: 1.0.10
    Commit: ` + "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd" + `
   Subject: Update to 1.0.10
      Date: 2026-11-28 10:00:00 +0000
   History:

    Commit: dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd
   Subject: Update to 1.0.10
      Date: 2026-11-28 10:00:00 +0000

    Commit: cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc
   Subject: Rebuild for runtime update
      Date: 2026-11-01 10:00:00 +0000

    Commit: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
   Subject: Update to 1.0.9
      Date: 2026-10-20 10:00:00 +0000

    Commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
   Subject: Update to 0.9.0
      Date: 2025-01-10 10:00:00 +0000
`

func TestFlatpakBuildsAndAttach(t *testing.T) {
	f := &fakeFlathub{log: extLog, versions: map[string]string{
		commit('c'): "1.0.9", commit('b'): "1.0.9", commit('a'): "v0.9.0",
	}}
	fh := newFlathub(f.run, t.TempDir())
	src := Source{ID: "test", OBSMin: "30.0.0", Flatpak: &FlatpakSource{Ref: "com.obsproject.Studio.Plugin.Test"}}
	// a was recorded by an earlier run; it is not installed again.
	known := map[string]string{commit('a'): "0.9.0"}

	var warns []string
	builds, err := fh.builds(context.Background(), src.Flatpak.Ref, known, func(format string, args ...any) { warns = append(warns, format) })
	if err != nil || len(warns) != 0 {
		t.Fatalf("builds: %v %v", err, warns)
	}
	if len(builds) != 4 || builds[0].Version != "1.0.10" || builds[0].Commit != commit('d') {
		t.Fatalf("builds = %+v", builds)
	}
	if f.installs != 1 {
		t.Errorf("scratch installation set up %d times", f.installs)
	}

	// The catalog has GitHub releases 1.0.11 (not on Flathub yet), 1.0.10
	// and 1.0.9.
	e := plugin.Entry{ID: "test", Releases: []plugin.Release{
		{Version: "1.0.11", OBSMin: "31.0.0"}, {Version: "1.0.10", OBSMin: "31.0.0"}, {Version: "1.0.9", OBSMin: "31.0.0"},
	}}
	attachFlatpak(&e, src, builds, known, plugin.Entry{})
	got := map[string]string{}
	for _, r := range e.Releases {
		for _, a := range r.Artifacts {
			got[r.Version] = a.FlatpakCommit
		}
	}
	want := map[string]string{"1.0.10": commit('d'), "1.0.9": commit('c'), "0.9.0": commit('a')}
	if len(got) != len(want) {
		t.Fatalf("flatpak artifacts = %v", got)
	}
	for v, c := range want {
		if got[v] != c {
			t.Errorf("%s: commit %.8s, want %.8s", v, got[v], c)
		}
	}
	if e.Releases[0].Version != "1.0.11" || e.Releases[len(e.Releases)-1].Version != "0.9.0" {
		t.Errorf("release order: %+v", e.Releases)
	}
	if last := e.Releases[len(e.Releases)-1]; last.OBSMin != "30.0.0" {
		t.Errorf("Flatpak-only release range: %+v", last)
	}
	// The newest compatible Flatpak release is the one on Flathub, not the
	// newest GitHub release.
	if c, ok := e.Best(plugin.PlatformFlatpak, mustVersion("32.0.0")); !ok || c.Release.Version != "1.0.10" {
		t.Errorf("best Flatpak release = %+v", c.Release)
	}
	if err := (plugin.Catalog{Schema: plugin.SchemaVersion, Plugins: []plugin.Entry{withName(e)}}).Validate(); len(err) > 0 {
		t.Errorf("invalid: %v", err)
	}
}

func TestFlatpakCarryOver(t *testing.T) {
	prev := plugin.Entry{ID: "test", Releases: []plugin.Release{{Version: "1.0.0", Artifacts: []plugin.Artifact{
		{Platform: plugin.PlatformFlatpak, Format: plugin.FormatFlatpak, FlatpakRef: "com.obsproject.Studio.Plugin.Test", FlatpakCommit: commit('a')},
	}}}}
	e := plugin.Entry{ID: "test"}
	var warn warnings
	addFlatpak(context.Background(), nil, &e, Source{ID: "test", Flatpak: &FlatpakSource{Ref: "com.obsproject.Studio.Plugin.Test"}}, prev, &warn)
	if len(e.Releases) != 1 || e.Releases[0].Artifacts[0].FlatpakCommit != commit('a') || len(warn) != 0 {
		t.Fatalf("carried over: %+v, %v", e.Releases, warn)
	}
}

func mustVersion(s string) obsver.Version { return obsver.MustParse(s) }

func withName(e plugin.Entry) plugin.Entry {
	e.Name = "Test"
	return e
}
