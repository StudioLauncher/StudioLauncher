package obsruntime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

const digest = "sha256:" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func releasesServer(t *testing.T, byRepo map[string][]ghrelease.Release) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repo := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/repos/"), "/releases")
		rels, ok := byRepo[repo]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(rels)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func zipRelease(tag, asset, dig string) ghrelease.Release {
	return ghrelease.Release{TagName: tag, Assets: []ghrelease.Asset{{Name: asset, URL: "https://example.org/" + asset, Size: 1, Digest: dig}}}
}

func TestCustomSources(t *testing.T) {
	srv := releasesServer(t, map[string][]ghrelease.Release{
		"obsproject/obs-studio": {zipRelease("33.0.3", "OBS-Studio-33.0.3-Windows-x64.zip", digest)},
		"someone/obs-studio": {
			zipRelease("v33.0.3+build2", "obs-custom-windows-x64.zip", digest),
			zipRelease("v33.0.3", "obs-older-windows-x64.zip", digest),    // same version, older
			zipRelease("33.0.2", "OBS-Studio-33.0.2-Windows-x64.zip", ""), // no digest
			zipRelease("nightly", "OBS-Studio-nightly-Windows-x64.zip", digest),
			zipRelease("33.0.1", "obs-linux.flatpak", digest), // other platform
		},
	})
	be := &ZipBackend{Arch: "x64", Releases: &ghrelease.Client{BaseURL: srv.URL, Repo: "obsproject/obs-studio"}}
	m := &Manager{Backend: be, GitHubAPI: srv.URL}
	m.SetSources([]string{"https://github.com/someone/obs-studio", "not a repo"})

	av, err := m.Available(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range av {
		got = append(got, a.Version.String())
	}
	want := []string{"33.0.3", "33.0.3+someone/obs-studio"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
	if av[1].URL != "https://example.org/obs-custom-windows-x64.zip" || av[1].SHA256 == "" {
		t.Errorf("custom asset: %+v", av[1])
	}

	// A repository that cannot be read is reported; the rest is returned.
	m.SetSources([]string{"someone/missing"})
	av, err = m.Available(context.Background(), false)
	if err == nil || len(av) != 1 {
		t.Errorf("missing repository: %v, %d versions", err, len(av))
	}
}

func TestNormalizeSource(t *testing.T) {
	for in, want := range map[string]string{
		"someone/obs-studio":                         "someone/obs-studio",
		" https://github.com/someone/obs-studio.git": "someone/obs-studio",
		"github.com/someone/obs.studio_x/":           "someone/obs.studio_x",
	} {
		if got, err := NormalizeSource(in); err != nil || got != want {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "someone", "https://gitlab.com/a/b", "a/b/c"} {
		if _, err := NormalizeSource(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestFlatpakCustomAvailable(t *testing.T) {
	b := &FlatpakBackend{}
	v := obsver.MustParse("33.0.3").WithSource("someone/obs-studio")
	rel := ghrelease.Release{Assets: []ghrelease.Asset{
		{Name: "obs-aarch64.flatpak", Digest: digest},
		{Name: "obs-x86_64.flatpak", URL: "u", Digest: digest},
	}}
	a, ok := b.customAvailable(rel, v)
	if !ok || a.URL != "u" || !a.Version.Equal(v) {
		t.Errorf("bundle not found: %+v", a)
	}
	if _, ok := b.customAvailable(ghrelease.Release{Assets: []ghrelease.Asset{{Name: "obs.flatpak"}}}, v); ok {
		t.Error("bundle without digest accepted")
	}
}
