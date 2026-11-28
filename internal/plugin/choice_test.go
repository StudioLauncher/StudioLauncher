package plugin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

func zipArtifact(minV, maxV string) Artifact {
	return Artifact{Platform: PlatformWindowsX64, Format: FormatZip, URL: "https://example.org/x.zip", SHA256: "0000000000000000000000000000000000000000000000000000000000000000", OBSMin: minV, OBSMax: maxV}
}

func TestChoicesAndSelect(t *testing.T) {
	e := Entry{ID: "cm", Name: "Color Monitor", Module: "color-monitor", Releases: []Release{
		{Version: "0.9.0", OBSMin: "30.0.0", Artifacts: []Artifact{zipArtifact("", "")}},
		{Version: "0.10.0", Artifacts: []Artifact{
			zipArtifact("31.0.0", "32.0.0"),
			zipArtifact("32.0.0", "33.0.0"),
		}},
		{Version: "0.11.0", OBSMin: "33.0.0", Artifacts: []Artifact{zipArtifact("", "")}},
	}}
	obs := obsver.MustParse("32.0.2")
	ch := e.Choices(PlatformWindowsX64, obs)
	if len(ch) != 3 {
		t.Fatalf("got %d choices", len(ch))
	}
	if ch[0].Release.Version != "0.11.0" || ch[0].Compatible {
		t.Errorf("first choice: %+v", ch[0])
	}
	if ch[1].Release.Version != "0.10.0" || !ch[1].Compatible || ch[1].Artifact.OBSMin != "32.0.0" {
		t.Errorf("per-OBS build not picked: %+v", ch[1])
	}
	best, ok := e.Best(PlatformWindowsX64, obs)
	if !ok || best.Release.Version != "0.10.0" {
		t.Errorf("best = %v %v", best.Release.Version, ok)
	}
	if c, ok := e.Select(PlatformWindowsX64, obs, "0.11.0"); !ok || c.Release.Version != "0.11.0" || c.Compatible {
		t.Errorf("pinned incompatible release not selected: %+v %v", c, ok)
	}
	if c, ok := e.Select(PlatformWindowsX64, obs, "9.9.9"); !ok || c.Release.Version != "0.10.0" {
		t.Errorf("unknown pin should fall back to best: %+v", c)
	}

	// OBS 34: no build listed; the per-OBS release offers the newest build
	// below 34 for manual selection.
	obs34 := obsver.MustParse("34.0.0")
	ch = e.Choices(PlatformWindowsX64, obs34)
	if ch[0].Release.Version != "0.11.0" || !ch[0].Compatible {
		t.Errorf("open-ended release should be compatible with 34: %+v", ch[0])
	}
	if ch[1].Artifact.OBSMin != "32.0.0" || ch[1].Compatible {
		t.Errorf("expected newest older build for 0.10.0: %+v", ch[1])
	}
	if min, max := ch[1].Range(); min != "32.0.0" || max != "33.0.0" {
		t.Errorf("range = %s %s", min, max)
	}
}

func TestMergeKeepsHighestRevision(t *testing.T) {
	m := Merge(Catalog{Revision: 3}, Catalog{Revision: 5}, Catalog{})
	if m.Revision != 5 {
		t.Errorf("revision = %d", m.Revision)
	}
}

func TestValidateModuleOptionalForFlatpak(t *testing.T) {
	flat := Entry{ID: "x", Name: "X", Releases: []Release{{Version: "1.0.0", Artifacts: []Artifact{{Platform: PlatformFlatpak, Format: FormatFlatpak, FlatpakRef: "com.obsproject.Studio.Plugin.X"}}}}}
	if err := flat.validate(); err != nil {
		t.Errorf("flatpak-only entry without module rejected: %v", err)
	}
	z := Entry{ID: "y", Name: "Y", Releases: []Release{{Version: "1.0.0", Artifacts: []Artifact{zipArtifact("", "")}}}}
	if z.validate() == nil {
		t.Error("zip entry without module accepted")
	}
	z.Module = "y"
	z.Releases[0].OBSMin = "not a version"
	if z.validate() == nil {
		t.Error("malformed obs_min accepted")
	}
}

func TestLocalPlugins(t *testing.T) {
	root := t.TempDir()
	touch(t, root,
		"StreamDeckPlugin/bin/64bit/StreamDeckPlugin.dll", "StreamDeckPlugin/data/locale/en-US.ini",
		"modern/modern.dll", "modern/data/locale/en-US.ini",
		"broken/readme.txt",
	)
	got := LocalPlugins(root, PlatformWindowsX64)
	if len(got) != 2 {
		t.Fatalf("got %d plugins: %+v", len(got), got)
	}
	byModule := map[string]Installed{}
	for _, p := range got {
		byModule[p.Module] = p
	}
	sd := byModule["StreamDeckPlugin"]
	if sd.Name != "Stream Deck (Elgato)" || sd.ID != LocalIDPrefix+"StreamDeckPlugin" || sd.BinDir() != filepath.Join(root, "StreamDeckPlugin", "bin", "64bit") {
		t.Errorf("stream deck: %+v", sd)
	}
	if m := byModule["modern"]; m.BinDir() != filepath.Join(root, "modern") {
		t.Errorf("modern: %+v", m)
	}
	if LocalPlugins(filepath.Join(root, "missing"), PlatformWindowsX64) != nil {
		t.Error("missing root should yield nil")
	}
}

func TestAssembleLocalModernLayout(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "modern/modern.dll", "modern/data/locale/en-US.ini")
	local := LocalPlugins(root, PlatformWindowsX64)
	run := t.TempDir()
	env, err := Assemble(run, obsver.MustParse("33.0.0"), local)
	if err != nil {
		t.Fatal(err)
	}
	if len(env) != 1 {
		t.Fatalf("env = %v", env)
	}
	touchExists(t, filepath.Join(run, "plugins", "modern", "modern.dll"))
	touchExists(t, filepath.Join(run, "plugins", "modern", "data", "locale", "en-US.ini"))
}

func TestStoreVariantDirectories(t *testing.T) {
	a := zipArtifact("32.0.0", "33.0.0")
	if v := variant(a); v != "windows-x64+obs32_0_0-33_0_0" {
		t.Errorf("variant = %q", v)
	}
	if v := variant(zipArtifact("", "")); v != PlatformWindowsX64 {
		t.Errorf("variant without range = %q", v)
	}
}

func touchExists(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Stat(p); err != nil {
		t.Error(err)
	}
}
