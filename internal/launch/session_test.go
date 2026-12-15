package launch

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// fakeBackend starts a short-lived process instead of OBS and records the
// request it was given.
type fakeBackend struct {
	got       obsruntime.LaunchRequest
	cleanedUp bool
}

func (f *fakeBackend) Name() string           { return "fake" }
func (f *fakeBackend) PluginPlatform() string { return plugin.PlatformWindowsX64 }
func (f *fakeBackend) Available(context.Context, bool) ([]obsruntime.Available, error) {
	return []obsruntime.Available{{Backend: "fake", Version: obsver.MustParse("33.0.1")}}, nil
}
func (f *fakeBackend) Install(_ context.Context, a obsruntime.Available, _ obsruntime.Progress) (obsruntime.Installed, error) {
	return obsruntime.Installed{Backend: "fake", Version: a.Version, Path: os.TempDir(), InstalledAt: time.Now()}, nil
}
func (f *fakeBackend) Uninstall(context.Context, obsruntime.Installed) error { return nil }
func (f *fakeBackend) Prepare(_ context.Context, _ obsruntime.Installed, req obsruntime.LaunchRequest) (*obsruntime.Prepared, error) {
	f.got = req
	name, args := "true", []string{}
	if runtime.GOOS == "windows" {
		name, args = "cmd.exe", []string{"/c", "exit", "0"}
	}
	return &obsruntime.Prepared{
		Cmd:     exec.Command(name, args...),
		Cleanup: func() error { f.cleanedUp = true; return nil },
	}, nil
}

func TestStartRunsAndCleansUp(t *testing.T) {
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := New(layout)
	fb := &fakeBackend{}
	svc.Runtimes = &obsruntime.Manager{Backend: fb, File: layout.VersionsFile()}

	inst, err := svc.Runtimes.Install(context.Background(), obsruntime.Available{Version: obsver.MustParse("33.0.1")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sp, err := svc.Spaces.Default()
	if err != nil {
		t.Fatal(err)
	}
	prof := space.NewProfile("Stream", "Main", "Show")
	prof.Plugins = []string{"unknown-plugin"}
	if err := sp.SaveProfiles([]space.Profile{prof}); err != nil {
		t.Fatal(err)
	}

	sess, err := svc.Start(context.Background(), &sp, prof, inst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.Wait(); err != nil {
		t.Fatal(err)
	}
	if !fb.cleanedUp {
		t.Error("backend cleanup was not called")
	}
	if len(sess.Warnings) != 1 {
		t.Errorf("expected a warning for the unknown plugin, got %v", sess.Warnings)
	}
	if _, ok := sp.OBS().FindProfile("Main"); !ok {
		t.Error("OBS profile was not created")
	}
	if _, ok := sp.OBS().FindSceneCollection("Show"); !ok {
		t.Error("scene collection was not created")
	}
	if fb.got.ConfigDir != sp.ConfigDir() || fb.got.Profile != "Main" || fb.got.Collection != "Show" {
		t.Errorf("unexpected request: %+v", fb.got)
	}
	if _, err := os.Stat(fb.got.RunDir); !os.IsNotExist(err) {
		t.Error("run directory was not removed")
	}
	if got, _ := svc.Runtimes.Get("33.0.1"); got.LastUsed.IsZero() {
		t.Error("last used time not recorded")
	}
	ps, _ := sp.LoadProfiles()
	if ps[0].LastUsed.IsZero() || ps[0].LastOBSVersion != "33.0.1" || ps[0].StartVersion() != "33.0.1" {
		t.Error("profile last used time or version not recorded")
	}
	if sp.Meta.AssetsRoot != sp.AssetsDir() {
		t.Error("assets root not recorded")
	}
}

func TestBackupBeforeUpgrade(t *testing.T) {
	st := space.Store{Dir: t.TempDir()}
	sp, err := st.Default()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sp.OBS().EnsureSceneCollection("Show"); err != nil {
		t.Fatal(err)
	}
	// First start: nothing to back up, version is recorded.
	if err := backupBeforeUpgrade(&sp, obsver.MustParse("32.2.2")); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(sp.BackupsDir()); len(entries) != 0 {
		t.Fatal("no backup expected on first start")
	}
	// Same version: no backup. Newer version: one backup.
	_ = backupBeforeUpgrade(&sp, obsver.MustParse("32.2.2"))
	if err := backupBeforeUpgrade(&sp, obsver.MustParse("33.0.1")); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(sp.BackupsDir())
	if len(entries) != 1 {
		t.Fatalf("expected one backup, got %d", len(entries))
	}
	// Downgrade: no backup.
	_ = backupBeforeUpgrade(&sp, obsver.MustParse("32.2.2"))
	if entries, _ := os.ReadDir(sp.BackupsDir()); len(entries) != 1 {
		t.Fatal("no backup expected on downgrade")
	}
}

func writeFile(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolvePluginsLocalAndPinned(t *testing.T) {
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := New(layout)
	svc.Runtimes = &obsruntime.Manager{Backend: &fakeBackend{}, File: layout.VersionsFile()}
	svc.LocalPluginsDir = t.TempDir()
	writeFile(t, filepath.Join(svc.LocalPluginsDir, "StreamDeckPlugin", "bin", "64bit", "StreamDeckPlugin.dll"))

	// A pinned release that is installed but no longer in the catalog and
	// not compatible with the OBS version.
	pinnedDir := filepath.Join(layout.Plugins(), "old-plugin", "1.0.0", plugin.PlatformWindowsX64)
	writeFile(t, filepath.Join(pinnedDir, "bin", "old.dll"))
	if err := jsonfile.Write(filepath.Join(pinnedDir, "plugin.json"), plugin.Installed{
		ID: "old-plugin", Name: "Old", Module: "old", Version: "1.0.0", Platform: plugin.PlatformWindowsX64, OBSMax: "31.0.0",
	}); err != nil {
		t.Fatal(err)
	}

	inst := obsruntime.Installed{Version: obsver.MustParse("33.0.1")}
	prof := space.NewProfile("P", "Main", "Show")
	prof.Plugins = []string{"old-plugin"}
	prof.PluginVersions = map[string]string{"old-plugin": "1.0.0"}

	req, warnings, err := svc.resolvePlugins(context.Background(), prof, inst, nil)
	if err != nil {
		t.Fatal(err)
	}
	modules := map[string]bool{}
	for _, p := range req.Plugins {
		modules[p.Module] = true
	}
	if !modules["StreamDeckPlugin"] || !modules["old"] || len(req.Plugins) != 2 {
		t.Errorf("plugins = %+v", req.Plugins)
	}
	if len(warnings) != 1 {
		t.Errorf("expected one incompatibility warning, got %v", warnings)
	}

	prof.DisabledLocal = []string{plugin.LocalIDPrefix + "StreamDeckPlugin"}
	delete(prof.PluginVersions, "old-plugin")
	req, warnings, err = svc.resolvePlugins(context.Background(), prof, inst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Plugins) != 0 {
		t.Errorf("disabled local plugin or incompatible release loaded: %+v", req.Plugins)
	}
	if len(warnings) != 1 {
		t.Errorf("expected a warning for the skipped plugin, got %v", warnings)
	}
}

func TestCustomPluginsAndLoadResults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("module detection needs a real DLL; covered by the plugin package")
	}
	cc, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("no C compiler")
	}
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := New(layout)
	fb := &fakeBackend{}
	svc.Runtimes = &obsruntime.Manager{Backend: fb, File: layout.VersionsFile()}
	c, err := svc.Custom.Create("Mine", "")
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "mine.c")
	writeFile(t, src)
	if err := os.WriteFile(src, []byte("int obs_module_load(void){return 1;}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The fake backend reports the Windows platform; the module detection
	// looks for .dll files there, so the ELF library gets that name.
	out := filepath.Join(c.FilesDir(), "mine", "mine.dll")
	writeFile(t, out)
	if b, err := exec.Command(cc, "-shared", "-fPIC", "-o", out, src).CombinedOutput(); err != nil {
		t.Skipf("compiler failed: %v %s", err, b)
	}

	inst := obsruntime.Installed{Version: obsver.MustParse("33.0.1")}
	prof := space.NewProfile("P", "Main", "Show")
	prof.Plugins = []string{c.Key(), plugin.CustomIDPrefix + "gone-1234"}
	req, warnings, err := svc.resolvePlugins(context.Background(), prof, inst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Plugins) != 1 || req.Plugins[0].Module != "mine" || req.Plugins[0].ID != c.Key() {
		t.Fatalf("plugins = %+v", req.Plugins)
	}
	if len(warnings) != 1 || warnings[0].Key != "notice.custom.missing" {
		t.Errorf("warnings = %v", warnings)
	}

	logDir := t.TempDir()
	writeFile(t, filepath.Join(logDir, "x"))
	start := time.Now()
	log := "10:00:00.000: OBS 33.0.1 (64-bit, windows)\n10:00:01.000:   Loaded Modules:\n10:00:01.000:     win-wasapi.dll\n10:00:01.001: ---\n"
	if err := os.WriteFile(filepath.Join(logDir, "session.txt"), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	failed := svc.recordLoadResults(logDir, start, inst, req.Plugins)
	if len(failed) != 1 || failed[0] != "Mine" {
		t.Errorf("failed = %v", failed)
	}
	got, _ := svc.Custom.Get(c.ID)
	if known, loaded := got.Result(inst.Version); !known || loaded {
		t.Errorf("result not recorded: %+v", got.Results)
	}
	// The next start warns about the failure.
	_, warnings, _ = svc.resolvePlugins(context.Background(), prof, inst, nil)
	found := false
	for _, w := range warnings {
		if w.Key == "notice.custom.failed" {
			found = true
		}
	}
	if !found {
		t.Errorf("no failure notice: %v", warnings)
	}
}

func mustVersion(s string) obsver.Version { return obsver.MustParse(s) }

// flatpakTestService returns a service with a FlatpakBackend whose flatpak
// command is simulated: one plugin extension with the builds c1 (1.0.0) and
// c2 (1.1.0) on Flathub, both listed in the catalog. It returns pointers to
// the newest build on Flathub and the deployed build.
func flatpakTestService(t *testing.T) (*Service, *string, *string) {
	t.Helper()
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := New(layout)
	head, deployed := "c2", ""
	versions := map[string]string{"c1": "1.0.0", "c2": "1.1.0", "c3": "1.2.0"}
	run := func(_ context.Context, _ []string, args ...string) ([]byte, error) {
		switch args[1] {
		case "install":
			deployed = head
		case "update":
			deployed = head
			for _, a := range args {
				if c, ok := strings.CutPrefix(a, "--commit="); ok {
					deployed = c
				}
			}
		case "info":
			if deployed == "" {
				return nil, errors.New("not installed")
			}
			if args[2] == "--show-commit" {
				return []byte(deployed + "\n"), nil
			}
			return []byte("   Version: " + versions[deployed] + "\n"), nil
		}
		return nil, nil
	}
	svc.Runtimes = &obsruntime.Manager{Backend: &obsruntime.FlatpakBackend{Dir: t.TempDir(), Run: run}, File: layout.VersionsFile()}
	build := func(version, commit string) plugin.Release {
		return plugin.Release{Version: version, OBSMin: "31.0.0", Artifacts: []plugin.Artifact{{
			Platform: plugin.PlatformFlatpak, Format: plugin.FormatFlatpak,
			FlatpakRef: "com.obsproject.Studio.Plugin.MoveTransition", FlatpakCommit: commit,
		}}}
	}
	svc.catalog = plugin.Catalog{Schema: plugin.SchemaVersion, Plugins: []plugin.Entry{{
		ID: "move", Name: "Move", Module: "move-transition",
		Releases: []plugin.Release{build("1.1.0", "c2"), build("1.0.0", "c1")},
	}}}
	return svc, &head, &deployed
}

func TestResolvePluginsDeploysFlatpakBuilds(t *testing.T) {
	svc, head, deployed := flatpakTestService(t)
	inst := obsruntime.Installed{Version: obsver.MustParse("33.0.1"), Path: t.TempDir()}
	prof := space.NewProfile("P", "Main", "Show")
	prof.Plugins = []string{"move"}
	resolve := func() (obsruntime.LaunchRequest, []Notice) {
		t.Helper()
		req, warnings, err := svc.resolvePlugins(context.Background(), prof, inst, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req, warnings
	}

	// An older build installed earlier is switched to the newest catalog
	// release.
	*deployed = "c1"
	req, warnings := resolve()
	if *deployed != "c2" || len(warnings) != 0 || len(req.FlatpakPlugins) != 1 || req.FlatpakPlugins[0].Module != "move-transition" {
		t.Fatalf("automatic: deployed %s, %v, %+v", *deployed, warnings, req.FlatpakPlugins)
	}

	// Flathub has a newer build the catalog does not list yet: the
	// catalog release, which the list shows, stays.
	*head = "c3"
	if resolve(); *deployed != "c2" {
		t.Fatalf("unlisted newer build deployed: %s", *deployed)
	}

	// The profile goes back to 1.0.0.
	prof.PluginVersions = map[string]string{"move": "1.0.0"}
	if _, warnings = resolve(); *deployed != "c1" || len(warnings) != 0 {
		t.Fatalf("pinned: deployed %s, %v", *deployed, warnings)
	}
	if vs := svc.Runtimes.ExtensionVersions("com.obsproject.Studio.Plugin.MoveTransition"); strings.Join(vs, ",") != "1.1.0,1.0.0" {
		t.Fatalf("recorded versions: %v", vs)
	}

	// Without a compatible release in the catalog the installed build is
	// kept.
	inst.Version = obsver.MustParse("30.2.3")
	delete(prof.PluginVersions, "move")
	req, warnings = resolve()
	if len(req.FlatpakPlugins) != 1 || *deployed != "c1" || len(warnings) != 1 {
		t.Fatalf("keep: %+v, deployed %s, %v", req.FlatpakPlugins, *deployed, warnings)
	}
}
