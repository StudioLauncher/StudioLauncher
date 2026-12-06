package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/launch"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

func TestParse(t *testing.T) {
	o, err := Parse([]string{"--portable", "--profile", " Stream ", "--obs-version", "Latest", "--plugins", "move-transition@3.2.1, se-live",
		"--start", "--headless", "--set", "obs-admin=off", "--set=catalogs=https://a.example/c.json,https://b.example/c.json"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Location != LocationPortable || o.Profile != "Stream" || o.OBSVersion != launch.LatestVersion || !o.Start || !o.Headless {
		t.Errorf("options = %+v", o)
	}
	if !o.SetPlugins || len(o.Plugins) != 2 || o.Plugins[0] != (launch.PluginChoice{ID: "move-transition", Version: "3.2.1"}) {
		t.Errorf("plugins = %+v", o.Plugins)
	}
	var st state.State
	o.ApplySettings(&st)
	if !st.NoOBSAdmin || len(st.ExtraCatalogs) != 2 {
		t.Errorf("settings not applied: %+v", st)
	}
	if !o.Automation() || !o.ChangesProfile() || !o.Console() {
		t.Error("automation not detected")
	}

	// An empty --plugins is an empty selection, not a missing option.
	o, err = Parse([]string{"--plugins="})
	if err != nil || !o.SetPlugins || len(o.Plugins) != 0 {
		t.Errorf("empty plugins: %+v, %v", o, err)
	}
	// Plain start: nothing to do besides opening the window.
	o, err = Parse(nil)
	if err != nil || o.Automation() || o.Console() {
		t.Errorf("no arguments: %+v, %v", o, err)
	}
	// Help wins over everything else, also "-h".
	for _, args := range [][]string{{"--help"}, {"-h"}, {"--local", "--help", "--portable"}} {
		if o, err := Parse(args); err != nil || !o.Help {
			t.Errorf("%v: %+v, %v", args, o, err)
		}
	}
	// A custom build keeps its repository.
	o, _ = Parse([]string{"--obs-version", "v33.0.3+someone/obs-studio"})
	if o.OBSVersion != "33.0.3+someone/obs-studio" {
		t.Errorf("custom build version = %q", o.OBSVersion)
	}
}

func TestParseLicenses(t *testing.T) {
	o, err := Parse([]string{"--licenses"})
	if err != nil || !o.Licenses || !o.Console() || o.Automation() {
		t.Errorf("--licenses: %+v, %v", o, err)
	}
	var b strings.Builder
	Usage(&b)
	if !strings.Contains(b.String(), "--licenses") {
		t.Error("help text lacks --licenses")
	}
}

func TestParseErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--bogus"}, "unknown option --bogus"},
		{[]string{"--profile"}, "--profile needs a value"},
		{[]string{"--profile", ""}, "--profile needs a name"},
		{[]string{"start"}, `unexpected argument "start"`},
		{[]string{"--local", "--portable"}, "cannot be combined"},
		{[]string{"--local", "--data-dir", "x"}, "cannot be combined"},
		{[]string{"--obs-version", "newest"}, "neither an OBS version"},
		{[]string{"--plugins", "a,a"}, "listed more than once"},
		{[]string{"--set", "obs-admin=maybe"}, "--set: obs-admin"},
		{[]string{"--set", "colour=red"}, "unknown setting"},
		{[]string{"--set", "catalogs=http://x"}, "not an HTTPS address"},
		{[]string{"--set", "obs-sources=not a repo"}, "--set: obs-sources"},
		{[]string{"--list", "things"}, "--list needs"},
		{[]string{"--json"}, "only works with --list"},
		{[]string{"--list", "plugins", "--start"}, "cannot be combined"},
		{[]string{"--unregister", "--profile", "x"}, "cannot be combined"},
		{[]string{"--start=maybe"}, "--start:"},
	} {
		_, err := Parse(tc.args)
		var ue *UsageError
		if !errors.As(err, &ue) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want usage error with %q", tc.args, err, tc.want)
		}
	}
}

func TestApplySettingsAddsSource(t *testing.T) {
	o, err := Parse([]string{"--obs-version", "33.0.3+Someone/obs-studio", "--set", "rendering=software"})
	if err != nil {
		t.Fatal(err)
	}
	st := state.State{OBSSources: []string{"other/obs"}, SoftwareFallback: true}
	added := o.ApplySettings(&st)
	if len(added) != 1 || len(st.OBSSources) != 2 || st.OBSSources[1] != "Someone/obs-studio" {
		t.Errorf("sources = %v, added %v", st.OBSSources, added)
	}
	if st.Rendering != state.RenderingSoftware || st.SoftwareFallback {
		t.Errorf("rendering = %q, fallback %v", st.Rendering, st.SoftwareFallback)
	}
	// A repository that is already known (in other case) is not added again.
	st.OBSSources = []string{"someone/OBS-studio"}
	if added := o.ApplySettings(&st); len(added) != 0 || len(st.OBSSources) != 1 {
		t.Errorf("known source added again: %v", st.OBSSources)
	}
}

func TestUsageMentionsEverySetting(t *testing.T) {
	var b bytes.Buffer
	Usage(&b)
	for _, d := range settingDefs {
		if !strings.Contains(b.String(), d.name+"="+d.values) {
			t.Errorf("help text lacks %s", d.name)
		}
	}
	for _, line := range strings.Split(b.String(), "\n") {
		if len(line) > 80 {
			t.Errorf("help line longer than 80 characters: %q", line)
		}
	}
}

// fakeBackend offers OBS 33.0.1 and runs a short command instead of OBS that
// exits with code.
type fakeBackend struct{ code int }

func (f *fakeBackend) Name() string           { return "fake" }
func (f *fakeBackend) PluginPlatform() string { return plugin.PlatformWindowsX64 }
func (f *fakeBackend) Available(context.Context, bool) ([]obsruntime.Available, error) {
	return []obsruntime.Available{{Backend: "fake", Version: obsver.MustParse("33.0.1")}}, nil
}
func (f *fakeBackend) Install(_ context.Context, a obsruntime.Available, p obsruntime.Progress) (obsruntime.Installed, error) {
	if p != nil {
		p("download", 50, 100)
		p("download", 100, 100)
	}
	return obsruntime.Installed{Backend: "fake", Version: a.Version, Path: os.TempDir(), InstalledAt: time.Now()}, nil
}
func (f *fakeBackend) Uninstall(context.Context, obsruntime.Installed) error { return nil }
func (f *fakeBackend) Prepare(context.Context, obsruntime.Installed, obsruntime.LaunchRequest) (*obsruntime.Prepared, error) {
	name, args := "sh", []string{"-c", "exit " + string(rune('0'+f.code))}
	if runtime.GOOS == "windows" {
		name, args = "cmd.exe", []string{"/c", "exit", string(rune('0' + f.code))}
	}
	return &obsruntime.Prepared{Cmd: exec.Command(name, args...), Cleanup: func() error { return nil }}, nil
}

func testService(t *testing.T, code int) *launch.Service {
	t.Helper()
	runtimeMissing = func() bool { return false }
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := launch.New(layout)
	svc.Runtimes = &obsruntime.Manager{Backend: &fakeBackend{code: code}, File: layout.VersionsFile()}
	svc.LocalPluginsDir = ""
	// The tests run offline: only the embedded catalog is used.
	if err := state.Save(layout.StateFile(), state.State{OfflineCatalog: true}); err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestHeadlessPrepareAndStart(t *testing.T) {
	svc := testService(t, 0)
	var out, errOut bytes.Buffer
	env := Env{Out: &out, Err: &errOut, DefaultProfile: "Standard"}

	o, err := Parse([]string{"--headless", "--profile", "Stream", "--obs-version", "latest", "--plugins", "pwvideo", "--set", "obs-module=off"})
	if err != nil {
		t.Fatal(err)
	}
	if code := Headless(svc, nil, o, env); code != ExitOK {
		t.Fatalf("exit code %d, stderr:\n%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `Launch profile "Stream" (created): OBS 33.0.1, plugin pwvideo.`) {
		t.Errorf("stdout:\n%s", out.String())
	}
	if !strings.Contains(errOut.String(), "Downloading OBS 33.0.1:  50 %") || strings.Count(errOut.String(), "Note: PipeWire Video is only available for Linux") != 1 {
		t.Errorf("stderr:\n%s", errOut.String())
	}
	st, _ := state.Load(svc.Layout.StateFile())
	if st.SelectedVersion != "33.0.1" || st.LastProfile["default"] == "" || !st.NoOBSModule || !st.OfflineCatalog {
		t.Errorf("state = %+v", st)
	}

	// The second run starts the profile selected last.
	out.Reset()
	errOut.Reset()
	o, _ = Parse([]string{"--headless", "--start", "--quiet"})
	if code := Headless(svc, nil, o, env); code != ExitOK {
		t.Fatalf("start: exit code %d, stderr:\n%s", code, errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("--quiet printed:\n%s", out.String())
	}
}

func TestHeadlessErrors(t *testing.T) {
	var out, errOut bytes.Buffer
	env := Env{Out: &out, Err: &errOut}

	// OBS ends with an error.
	svc := testService(t, 3)
	o, _ := Parse([]string{"--headless", "--start", "--profile", "P"})
	if code := Headless(svc, nil, o, env); code != ExitOBSError {
		t.Errorf("exit code %d, want %d; stderr:\n%s", code, ExitOBSError, errOut.String())
	}

	// No launch profile and no default name.
	svc = testService(t, 0)
	o, _ = Parse([]string{"--headless"})
	if code := Headless(svc, nil, o, env); code != ExitFailed || !strings.Contains(errOut.String(), "no launch profile") {
		t.Errorf("exit code %d; stderr:\n%s", code, errOut.String())
	}

	// Unknown plugins point to the list.
	errOut.Reset()
	o, _ = Parse([]string{"--headless", "--profile", "P", "--plugins", "nope"})
	if code := Headless(svc, nil, o, env); code != ExitFailed || !strings.Contains(errOut.String(), "unknown plugins: nope (see --list plugins)") {
		t.Errorf("exit code %d; stderr:\n%s", code, errOut.String())
	}

	// No OBS backend on this system.
	errOut.Reset()
	if code := Headless(svc, obsruntime.ErrUnsupported, o, env); code != ExitFailed || !strings.Contains(errOut.String(), "not supported") {
		t.Errorf("exit code %d; stderr:\n%s", code, errOut.String())
	}
}

func TestList(t *testing.T) {
	svc := testService(t, 0)
	env := Env{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}
	o, _ := Parse([]string{"--headless", "--profile", "Stream", "--plugins", "move-transition@3.2.1"})
	if code := Headless(svc, nil, o, env); code != ExitOK {
		t.Fatalf("setup failed: %s", env.Err)
	}

	var b bytes.Buffer
	o, _ = Parse([]string{"--list", "profiles", "--json"})
	if err := List(context.Background(), &b, svc, nil, o); err != nil {
		t.Fatal(err)
	}
	var ps []ProfileInfo
	if err := json.Unmarshal(b.Bytes(), &ps); err != nil {
		t.Fatal(err)
	}
	if len(ps) != 1 || ps[0].Name != "Stream" || !ps[0].Selected || ps[0].StartVersion != "33.0.1" || ps[0].Plugins[0] != "move-transition@3.2.1" {
		t.Errorf("profiles = %+v", ps)
	}

	b.Reset()
	o, _ = Parse([]string{"--list", "versions"})
	if err := List(context.Background(), &b, svc, nil, o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "33.0.1 *") || !strings.Contains(b.String(), "installed") {
		t.Errorf("versions:\n%s", b.String())
	}

	b.Reset()
	o, _ = Parse([]string{"--list", "plugins"})
	if err := List(context.Background(), &b, svc, nil, o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "move-transition") || !strings.Contains(b.String(), "Linux (not here)") {
		t.Errorf("plugins:\n%s", b.String())
	}

	// Profiles of a data folder without user space are an empty list.
	empty, _ := launch.New(appdir.Layout{Root: t.TempDir()})
	b.Reset()
	o, _ = Parse([]string{"--list", "profiles", "--json"})
	if err := List(context.Background(), &b, empty, nil, o); err != nil || strings.TrimSpace(b.String()) != "[]" {
		t.Errorf("empty profiles: %q, %v", b.String(), err)
	}
}
