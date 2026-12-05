package launch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

func TestParsePluginList(t *testing.T) {
	got, err := ParsePluginList(" move-transition , se-live@26.9.4.994,custom:mine,, local:StreamDeckPlugin ")
	if err != nil {
		t.Fatal(err)
	}
	want := []PluginChoice{{ID: "move-transition"}, {ID: "se-live", Version: "26.9.4.994"}, {ID: "custom:mine"}, {ID: "local:StreamDeckPlugin"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got, err := ParsePluginList(""); err != nil || got == nil || len(got) != 0 {
		t.Errorf("empty list = %v, %v; want an empty, non-nil selection", got, err)
	}
	for _, bad := range []string{"a,a", "a@", "@1.0", "a b"} {
		if _, err := ParsePluginList(bad); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

// setupService returns a service with the fake backend, which offers OBS
// 33.0.1, and plugins installed system wide in a temporary folder.
func setupService(t *testing.T) (*Service, space.Space) {
	t.Helper()
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := New(layout)
	svc.Runtimes = &obsruntime.Manager{Backend: &fakeBackend{}, File: layout.VersionsFile()}
	svc.LocalPluginsDir = t.TempDir()
	for _, m := range []string{"StreamDeckPlugin", "OtherVendor"} {
		dir := filepath.Join(svc.LocalPluginsDir, m)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, m+".dll"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sp, err := svc.Spaces.Default()
	if err != nil {
		t.Fatal(err)
	}
	return svc, sp
}

func TestSetupCreatesProfileAndInstallsLatest(t *testing.T) {
	svc, sp := setupService(t)
	ctx := context.Background()

	if _, err := svc.Setup(ctx, &sp, SetupRequest{}, SetupOptions{}, nil); !errors.Is(err, ErrNoProfile) {
		t.Fatalf("without profiles: err = %v, want ErrNoProfile", err)
	}
	// With a default name the first profile is created under that name;
	// the next setup creates the named profile besides it.
	r, err := svc.Setup(ctx, &sp, SetupRequest{}, SetupOptions{DefaultProfile: "Standard"}, nil)
	if err != nil || !r.Created || r.Profile.Name != "Standard" {
		t.Fatalf("default profile: %+v, %v", r.Profile, err)
	}

	r, err = svc.Setup(ctx, &sp, SetupRequest{
		Profile: "Stream", OBSVersion: LatestVersion, ReplacePlugins: true,
		Plugins: []PluginChoice{{ID: "move-transition", Version: "3.2.1"}, {ID: "local:StreamDeckPlugin"}},
	}, SetupOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Created || r.Installed || r.OBS.Version.String() != "33.0.1" {
		t.Errorf("ready = %+v", r)
	}
	p := r.Profile
	if p.Name != "Stream" || p.OBSProfile != "Stream" || p.SceneCollection != "Stream" || p.OBSVersion != "" || p.StartOBSVersion != "33.0.1" {
		t.Errorf("profile = %+v", p)
	}
	if !reflect.DeepEqual(p.Plugins, []string{"move-transition"}) || p.PluginVersions["move-transition"] != "3.2.1" {
		t.Errorf("plugins = %v %v", p.Plugins, p.PluginVersions)
	}
	if !reflect.DeepEqual(p.DisabledLocal, []string{"local:OtherVendor"}) {
		t.Errorf("disabled local plugins = %v", p.DisabledLocal)
	}
	ps, _ := sp.LoadProfiles()
	if len(ps) != 2 || ps[1].ID != p.ID || ps[1].StartOBSVersion != "33.0.1" || !reflect.DeepEqual(ps[1].Plugins, p.Plugins) {
		t.Errorf("saved profiles = %+v", ps)
	}

	// The same name in other case selects the profile; without changes the
	// installed version is used and nothing is downloaded.
	r, err = svc.Setup(ctx, &sp, SetupRequest{Profile: "STREAM"}, SetupOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Created || r.Installed || r.Profile.ID != p.ID {
		t.Errorf("second setup = %+v", r)
	}
	// An empty name selects the last used profile.
	if r, err = svc.Setup(ctx, &sp, SetupRequest{}, SetupOptions{LastProfile: p.ID}, nil); err != nil || r.Profile.ID != p.ID {
		t.Errorf("last profile: %+v, %v", r.Profile, err)
	}
}

func TestSetupPinnedVersion(t *testing.T) {
	svc, sp := setupService(t)
	ctx := context.Background()
	// A version the backend does not offer is refused before anything is
	// saved.
	_, err := svc.Setup(ctx, &sp, SetupRequest{Profile: "Old", OBSVersion: "31.0.0"}, SetupOptions{}, nil)
	if err == nil || !strings.Contains(err.Error(), "31.0.0") {
		t.Fatalf("err = %v", err)
	}
	if ps, _ := sp.LoadProfiles(); len(ps) != 0 {
		t.Fatalf("profile saved despite the error: %+v", ps)
	}
	r, err := svc.Setup(ctx, &sp, SetupRequest{Profile: "Old", OBSVersion: "33.0.1"}, SetupOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Created || r.Profile.OBSVersion != "33.0.1" || !r.Installed {
		t.Errorf("ready = %+v", r)
	}
	if _, err := svc.Setup(ctx, &sp, SetupRequest{Profile: "Old", OBSVersion: "not-a-version"}, SetupOptions{}, nil); err == nil {
		t.Error("invalid version accepted")
	}
}

func TestSetupDefaultsToInstalledVersion(t *testing.T) {
	svc, sp := setupService(t)
	ctx := context.Background()
	for _, v := range []string{"32.0.4", "33.0.1"} {
		if _, err := svc.Runtimes.Install(ctx, obsruntime.Available{Version: obsver.MustParse(v)}, nil); err != nil {
			t.Fatal(err)
		}
	}
	// A new profile starts with the version selected in the main window.
	r, err := svc.Setup(ctx, &sp, SetupRequest{Profile: "New"}, SetupOptions{SelectedVersion: "32.0.4"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Installed || r.OBS.Version.String() != "32.0.4" {
		t.Errorf("ready = %+v", r)
	}
}

func TestSelectPluginsErrors(t *testing.T) {
	svc, sp := setupService(t)
	ctx := context.Background()
	c, err := svc.Custom.Create("Mein Plugin", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		plugins []PluginChoice
		want    string
	}{
		{[]PluginChoice{{ID: "no-such-plugin"}, {ID: "local:Missing"}}, "unknown plugins: no-such-plugin, local:Missing"},
		{[]PluginChoice{{ID: "move-transition", Version: "0.0.1"}}, "has no release 0.0.1"},
		{[]PluginChoice{{ID: c.Key(), Version: "1.0"}}, "can only be chosen for plugins of the catalog"},
	} {
		_, err := svc.Setup(ctx, &sp, SetupRequest{Profile: "P", ReplacePlugins: true, Plugins: tc.plugins}, SetupOptions{}, nil)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.plugins, err, tc.want)
		}
	}
	// Nothing was saved by the failed attempts.
	if ps, _ := sp.LoadProfiles(); len(ps) != 0 {
		t.Errorf("profiles saved despite errors: %+v", ps)
	}

	// A custom plugin and a plugin for another system are accepted; the
	// latter with a notice.
	r, err := svc.Setup(ctx, &sp, SetupRequest{Profile: "P", ReplacePlugins: true,
		Plugins: []PluginChoice{{ID: c.Key()}, {ID: "pwvideo"}}}, SetupOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Profile.Plugins, []string{c.Key(), "pwvideo"}) || len(r.Notices) != 1 || r.Notices[0].Key != "notice.plugin.othersystem" {
		t.Errorf("plugins %v, notices %v", r.Profile.Plugins, r.Notices)
	}
	if !reflect.DeepEqual(r.Profile.DisabledLocal, []string{"local:OtherVendor", "local:StreamDeckPlugin"}) {
		t.Errorf("disabled local plugins = %v", r.Profile.DisabledLocal)
	}
	// An empty selection removes all plugins.
	r, err = svc.Setup(ctx, &sp, SetupRequest{Profile: "P", ReplacePlugins: true, Plugins: []PluginChoice{}}, SetupOptions{}, nil)
	if err != nil || len(r.Profile.Plugins) != 0 {
		t.Errorf("empty selection: %v, %v", r.Profile.Plugins, err)
	}
	if plugin.CustomIDPrefix+c.ID != c.Key() {
		t.Fatal("custom plugin key changed")
	}
}

func TestSelectProfileAmbiguous(t *testing.T) {
	ps := []space.Profile{space.NewProfile("stream", "a", "a"), space.NewProfile("Stream", "b", "b")}
	if i, created, err := selectProfile(&ps, "Stream", ""); err != nil || created || i != 1 {
		t.Errorf("exact name: %d %v %v", i, created, err)
	}
	if _, _, err := selectProfile(&ps, "STREAM", ""); err == nil {
		t.Error("ambiguous name accepted")
	}
	if i, created, err := selectProfile(&ps, ps[0].ID, ""); err != nil || created || i != 0 {
		t.Errorf("id: %d %v %v", i, created, err)
	}
}
