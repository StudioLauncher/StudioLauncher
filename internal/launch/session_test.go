package launch

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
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
	if ps[0].LastUsed.IsZero() {
		t.Error("profile last used time not recorded")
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
