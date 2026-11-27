package obsruntime

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

func TestPickAsset(t *testing.T) {
	rel := ghrelease.Release{Assets: []ghrelease.Asset{
		{Name: "OBS-Studio-33.0.1-Windows-x64-Installer.exe"},
		{Name: "OBS-Studio-33.0.1-Windows-x64-PDBs.zip"},
		{Name: "OBS-Studio-33.0.1-Windows-arm64.zip"},
		{Name: "OBS-Studio-33.0.1-Windows-x64.zip"},
		{Name: "OBS-Studio-33.0.1-Sources.tar.gz"},
	}}
	if a, ok := PickAsset(rel, "x64"); !ok || a.Name != "OBS-Studio-33.0.1-Windows-x64.zip" {
		t.Fatalf("x64: %+v %v", a, ok)
	}
	if a, ok := PickAsset(rel, "arm64"); !ok || a.Name != "OBS-Studio-33.0.1-Windows-arm64.zip" {
		t.Fatalf("arm64: %+v %v", a, ok)
	}
	old := ghrelease.Release{Assets: []ghrelease.Asset{{Name: "OBS-Studio-30.2.3.zip"}, {Name: "OBS-Studio-30.2.3-Full-Installer-x64.exe"}}}
	if a, ok := PickAsset(old, "x64"); !ok || a.Name != "OBS-Studio-30.2.3.zip" {
		t.Fatalf("old naming: %+v %v", a, ok)
	}
}

func TestChecksumFromBody(t *testing.T) {
	sum := strings.Repeat("ab", 32)
	rel := ghrelease.Release{Body: "### Checksums\n```\n" + sum + "  OBS-Studio-33.0.1-Windows-x64.zip\n```"}
	if got := rel.ChecksumFromBody("OBS-Studio-33.0.1-Windows-x64.zip"); got != sum {
		t.Fatalf("got %q", got)
	}
	if got := rel.ChecksumFromBody("other.zip"); got != "" {
		t.Fatalf("unexpected match %q", got)
	}
}

const remoteInfoLog = `        ID: com.obsproject.Studio
       Ref: app/com.obsproject.Studio/x86_64/stable
      Arch: x86_64
    Branch: stable
   Version: 33.0.1
   License: GPL-2.0-or-later
Collection: org.flathub.Stable
  Download: 141.0 MB
 Installed: 380.4 MB
   Runtime: org.kde.Platform/x86_64/6.10
    Commit: c3
    Parent: c2
   Subject: Update to 33.0.1
      Date: 2026-10-29 10:00:00 +0000
   History:

    Commit: c2
   Subject: Rebuild
      Date: 2026-10-25 10:00:00 +0000

    Commit: c1
   Subject: Update to 32.2.2
      Date: 2026-08-15 10:00:00 +0000
`

func TestParseRemoteInfo(t *testing.T) {
	head, hist := parseRemoteInfo([]byte(remoteInfoLog))
	if head["Version"] != "33.0.1" || head["Commit"] != "c3" {
		t.Fatalf("head = %v", head)
	}
	if len(hist) != 2 || hist[0]["Commit"] != "c2" || hist[1]["Commit"] != "c1" {
		t.Fatalf("history = %v", hist)
	}
	if parseFlatpakDate(hist[1]["Date"]).Year() != 2026 {
		t.Fatal("date not parsed")
	}
}

func TestFlatpakAvailableGroupsVersions(t *testing.T) {
	versions := map[string]string{"c2": "33.0.1", "c1": "32.2.2"}
	b := &FlatpakBackend{
		Dir: t.TempDir(),
		Run: func(_ context.Context, env []string, args ...string) ([]byte, error) {
			joined := strings.Join(args, " ")
			switch {
			case strings.Contains(joined, "remote-info --log"):
				return []byte(remoteInfoLog), nil
			case strings.Contains(joined, "remote-info --commit="):
				c := strings.TrimPrefix(args[2], "--commit=")
				return []byte("   Version: " + versions[c] + "\n    Commit: " + c + "\n"), nil
			default:
				return nil, nil
			}
		},
	}
	b.CacheFile = filepath.Join(b.Dir, "cache.json")
	av, err := b.Available(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(av) != 2 {
		t.Fatalf("expected two distinct versions, got %+v", av)
	}
	if !av[0].Version.Equal(obsver.MustParse("33.0.1")) || av[0].Commit != "c3" {
		t.Errorf("newest commit should win: %+v", av[0])
	}
	if av[1].Commit != "c1" {
		t.Errorf("unexpected second entry: %+v", av[1])
	}
}
