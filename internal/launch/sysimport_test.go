package launch

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/sysobs"
)

func TestImportSystem(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fixture builds ELF modules")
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
	svc.Runtimes = &obsruntime.Manager{Backend: &fakeBackend{}, File: layout.VersionsFile()}
	svc.catalog = plugin.Catalog{Plugins: []plugin.Entry{{
		ID: "move-transition", Name: "Move Transition", Module: "move-transition",
		Releases: []plugin.Release{{Version: "3.2.2", Artifacts: []plugin.Artifact{{Platform: plugin.PlatformWindowsX64, Format: plugin.FormatZip, URL: "https://x/y.zip", SHA256: strings.Repeat("0", 64)}}}},
	}}}

	// An installed OBS with one profile, one collection that references
	// a media file outside of any assets folder, and two user plugins.
	cfg := obsconfig.Root(filepath.Join(t.TempDir(), "obs-studio"))
	media := filepath.Join(t.TempDir(), "intro.mp4")
	writeFile(t, media)
	writeFile(t, filepath.Join(string(cfg), "basic", "profiles", "Stream", "basic.ini"))
	if err := os.WriteFile(filepath.Join(string(cfg), "basic", "profiles", "Stream", "basic.ini"), []byte("[General]\nName=Stream\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(string(cfg), "basic", "scenes", "Show.json"))
	scene := `{"name":"Show","sources":[{"settings":{"local_file":"` + filepath.ToSlash(media) + `"}}]}`
	if err := os.WriteFile(filepath.Join(string(cfg), "basic", "scenes", "Show.json"), []byte(scene), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(string(cfg), "user.ini"), []byte("[Basic]\nProfile=Stream\nSceneCollection=Show\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "m.c")
	if err := os.WriteFile(src, []byte("int obs_module_load(void){return 1;}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"foo", "move-transition"} {
		out := filepath.Join(string(cfg), "plugins", m, "bin", "64bit", m+".dll")
		writeFile(t, out)
		if b, err := exec.Command(cc, "-shared", "-fPIC", "-o", out, src).CombinedOutput(); err != nil {
			t.Skipf("compiler failed: %v %s", err, b)
		}
	}
	writeFile(t, filepath.Join(string(cfg), "plugins", "foo", "data", "locale", "en-US.ini"))

	inst := sysobs.Installation{Kind: sysobs.KindNative, Config: cfg, Version: "31.1.2", Loaded: map[string]bool{"foo": true}}
	found := svc.SystemPlugins(inst)
	if len(found) != 2 || found[0].Group != sysobs.GroupCatalog || found[1].Group != sysobs.GroupCustom || !found[1].Loaded {
		t.Fatalf("found = %+v", found)
	}

	sp, err := svc.Spaces.Default()
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.ImportSystem(sp, SystemImportOptions{Installation: inst, Plugins: true, CollectMedia: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Profile.OBSProfile != "Stream" || res.Profile.SceneCollection != "Show" || res.Media.Items != 1 || res.Media.Files != 1 {
		t.Errorf("result = %+v", res)
	}
	if len(res.CatalogPlugins) != 1 || len(res.CustomPlugins) != 1 || len(res.Profile.Plugins) != 2 {
		t.Errorf("plugins = %+v", res)
	}
	data, _ := os.ReadFile(filepath.Join(sp.OBS().ScenesDir(), "Show.json"))
	if !strings.Contains(string(data), filepath.ToSlash(sp.AssetsDir())+"/collected/") {
		t.Errorf("media path not moved into the assets folder:\n%s", data)
	}
	customs, _ := svc.Custom.List()
	if len(customs) != 1 {
		t.Fatalf("customs = %+v", customs)
	}
	if known, loaded := customs[0].Result(mustVersion("31.1.2")); !known || !loaded {
		t.Errorf("load result of the installation not recorded: %+v", customs[0].Results)
	}
	mods, _ := customs[0].Modules(plugin.PlatformWindowsX64)
	if len(mods) != 1 || !strings.HasSuffix(filepath.ToSlash(mods[0].DataDir()), "foo/data") {
		t.Errorf("custom modules = %+v", mods)
	}

	// A second import keeps the existing profile and reuses the custom
	// plugin.
	res2, err := svc.ImportSystem(sp, SystemImportOptions{Installation: inst, Plugins: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.Merge.Skipped) != 2 || res2.Profile.Name != "Stream (Import)" {
		t.Errorf("second import = %+v", res2)
	}
	if customs, _ := svc.Custom.List(); len(customs) != 1 {
		t.Errorf("custom plugin duplicated")
	}
}
