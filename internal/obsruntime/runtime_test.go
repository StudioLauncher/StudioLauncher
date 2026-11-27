package obsruntime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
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

func TestFlatpakResolveCommit(t *testing.T) {
	versions := map[string]string{"c2": "33.0.1", "c1": "32.2.2"}
	calls := 0
	b := &FlatpakBackend{
		Dir: t.TempDir(),
		Run: func(_ context.Context, env []string, args ...string) ([]byte, error) {
			joined := strings.Join(args, " ")
			switch {
			case strings.Contains(joined, "remote-info --log"):
				return []byte(remoteInfoLog), nil
			case strings.Contains(joined, "remote-info --commit="):
				calls++
				c := strings.TrimPrefix(args[2], "--commit=")
				return []byte("   Version: " + versions[c] + "\n    Commit: " + c + "\n"), nil
			default:
				return nil, nil
			}
		},
	}
	b.CacheFile = filepath.Join(b.Dir, "cache.json")
	ctx := context.Background()
	stable := func(v string) Available {
		return Available{Version: obsver.MustParse(v), Remote: flathubRemote, Branch: flatpakStableBranch}
	}

	if c, err := b.resolveCommit(ctx, stable("33.0.1")); err != nil || c != "c3" {
		t.Fatalf("newest commit of 33.0.1 expected, got %q, %v", c, err)
	}
	if c, err := b.resolveCommit(ctx, stable("32.2.2")); err != nil || c != "c1" {
		t.Fatalf("32.2.2: got %q, %v", c, err)
	}
	before := calls
	if _, err := b.resolveCommit(ctx, stable("32.2.2")); err != nil {
		t.Fatal(err)
	}
	if calls != before {
		t.Error("commit versions should be served from the cache")
	}
	if _, err := b.resolveCommit(ctx, stable("31.0.0")); !errors.Is(err, ErrNotOnFlathub) {
		t.Fatalf("expected ErrNotOnFlathub, got %v", err)
	}
}

func TestFlatpakAvailableUsesGitHubReleases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
		  {"tag_name":"33.0.1","prerelease":false},
		  {"tag_name":"33.1.0-beta1","prerelease":true},
		  {"tag_name":"29.1.3","prerelease":false}
		]`))
	}))
	defer srv.Close()
	b := &FlatpakBackend{
		Dir:      t.TempDir(),
		Releases: &ghrelease.Client{HTTP: srv.Client(), BaseURL: srv.URL, Repo: "obsproject/obs-studio"},
		Run:      func(context.Context, []string, ...string) ([]byte, error) { return nil, nil },
	}
	av, err := b.Available(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(av) != 1 || av[0].Version.String() != "33.0.1" || av[0].Branch != flatpakStableBranch {
		t.Fatalf("stable list = %+v", av)
	}
	av, _ = b.Available(context.Background(), true)
	if len(av) != 2 || av[0].Branch != flatpakBetaBranch || av[0].Remote != flathubBetaRemote {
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
