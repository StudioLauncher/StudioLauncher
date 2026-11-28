package obsruntime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func TestAssignCommits(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 10, d, 12, 0, 0, 0, time.UTC) }
	releases := []releaseTime{
		{obsver.MustParse("33.0.1"), day(20)},
		{obsver.MustParse("32.2.2"), day(1)},
		{obsver.MustParse("33.0.0"), day(10)},
	}
	commits := []flathubCommit{ // newest first, as flatpak lists them
		{"c5", day(25)},                     // rebuild of 33.0.1
		{"c4", day(20).Add(-2 * time.Hour)}, // published shortly before the GitHub release
		{"c3", day(12)},                     // 33.0.0
		{"c2", day(3)},                      // 32.2.2
		{"c1", day(1).Add(-48 * time.Hour)}, // older than every release in the list
	}
	m := assignCommits(releases, commits)
	check := func(v string, want ...string) {
		t.Helper()
		got := m[v]
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s: got %v, want %v", v, got, want)
		}
	}
	check("33.0.1", "c5", "c4")
	check("33.0.0", "c3")
	check("32.2.2", "c2")
}

func TestFlatpakInstallVerifiesVersion(t *testing.T) {
	// The first candidate turns out to contain another version; the second
	// one is correct.
	deployed := "head"
	versionOf := map[string]string{"head": "33.0.1", "cA": "33.0.1", "cB": "33.0.0"}
	b := &FlatpakBackend{
		Dir: t.TempDir(),
		Run: func(_ context.Context, _ []string, args ...string) ([]byte, error) {
			switch {
			case args[1] == "update":
				for _, a := range args {
					if c, ok := strings.CutPrefix(a, "--commit="); ok {
						deployed = c
					}
				}
			case args[1] == "info" && args[2] == "--show-commit":
				return []byte(deployed + "\n"), nil
			case args[1] == "info":
				return []byte("        ID: com.obsproject.Studio\n   Version: " + versionOf[deployed] + "\n"), nil
			}
			return nil, nil
		},
	}
	inst, err := b.Install(context.Background(), Available{
		Version: obsver.MustParse("33.0.0"), Remote: flathubRemote, Branch: flatpakStableBranch,
		Candidates: []string{"cA", "cB"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Commit != "cB" || deployed != "cB" {
		t.Fatalf("installed %q (deployed %q), want cB", inst.Commit, deployed)
	}

	_, err = b.Install(context.Background(), Available{
		Version: obsver.MustParse("31.0.0"), Remote: flathubRemote, Branch: flatpakStableBranch,
		Candidates: []string{"cA"},
	}, nil)
	if !errors.Is(err, ErrNotOnFlathub) {
		t.Fatalf("expected ErrNotOnFlathub, got %v", err)
	}
}

func TestFlatpakAvailableUsesGitHubReleases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
		  {"tag_name":"33.1.0-beta1","prerelease":true,"published_at":"2026-11-20T12:00:00Z"},
		  {"tag_name":"33.0.1","prerelease":false,"published_at":"2026-10-29T12:00:00Z"},
		  {"tag_name":"32.2.2","prerelease":false,"published_at":"2026-08-01T12:00:00Z"},
		  {"tag_name":"32.2.1","prerelease":false,"published_at":"2026-07-01T12:00:00Z"},
		  {"tag_name":"29.1.3","prerelease":false,"published_at":"2023-07-01T12:00:00Z"}
		]`))
	}))
	defer srv.Close()
	b := &FlatpakBackend{
		Dir:      t.TempDir(),
		Releases: &ghrelease.Client{HTTP: srv.Client(), BaseURL: srv.URL, Repo: "obsproject/obs-studio"},
		// Flathub history: c3 (33.0.1), c2 and c1 (32.2.2); nothing for 32.2.1.
		Run: func(_ context.Context, _ []string, args ...string) ([]byte, error) {
			if strings.Contains(strings.Join(args, " "), "remote-info --log") {
				return []byte(remoteInfoLog), nil
			}
			return nil, nil
		},
	}
	av, err := b.Available(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(av) != 3 || av[0].Version.String() != "33.0.1" || av[0].Branch != flatpakStableBranch {
		t.Fatalf("stable list = %+v", av)
	}
	if av[0].Unavailable || strings.Join(av[0].Candidates, ",") != "c3" {
		t.Errorf("33.0.1 should map to c3: %+v", av[0])
	}
	if av[1].Unavailable || strings.Join(av[1].Candidates, ",") != "c2,c1" {
		t.Errorf("32.2.2 should map to c2,c1: %+v", av[1])
	}
	if !av[2].Unavailable {
		t.Errorf("32.2.1 has no Flathub build and must be unavailable: %+v", av[2])
	}
	av, _ = b.Available(context.Background(), true)
	if len(av) != 4 || av[0].Branch != flatpakBetaBranch || av[0].Remote != flathubBetaRemote {
		t.Fatalf("list with pre-releases = %+v", av)
	}
}

// TestFlatpakRunsInCLocale guards the parsing of flatpak output: field names
// are translated, so queries must run with LC_ALL=C.
func TestFlatpakRunsInCLocale(t *testing.T) {
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	t.Setenv("LANGUAGE", "de")
	var env []string
	b := &FlatpakBackend{Dir: t.TempDir(), Run: func(_ context.Context, e []string, _ ...string) ([]byte, error) {
		env = e
		return nil, nil
	}}
	if _, err := b.run(context.Background(), b.Dir, "--version"); err != nil {
		t.Fatal(err)
	}
	var lcAll, language []string
	for _, kv := range env {
		if strings.HasPrefix(kv, "LC_ALL=") {
			lcAll = append(lcAll, kv)
		}
		if strings.HasPrefix(kv, "LANGUAGE=") {
			language = append(language, kv)
		}
	}
	if len(lcAll) != 1 || lcAll[0] != "LC_ALL=C" || len(language) != 1 || language[0] != "LANGUAGE=" {
		t.Fatalf("locale not forced: LC_ALL=%v LANGUAGE=%v", lcAll, language)
	}
}
