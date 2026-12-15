package plugin

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

func touch(t *testing.T, root string, rel ...string) {
	t.Helper()
	for _, r := range rel {
		p := filepath.Join(root, filepath.FromSlash(r))
		if strings.HasSuffix(r, "/") {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDetectLayout(t *testing.T) {
	cases := []struct {
		name     string
		files    []string
		wantBin  string
		wantData string
	}{
		{"obs install dir", []string{"obs-plugins/64bit/mt.dll", "data/obs-plugins/mt/locale/en-US.ini"}, "obs-plugins/64bit", "data/obs-plugins/mt"},
		{"programdata", []string{"mt/bin/64bit/mt.dll", "mt/data/locale/en-US.ini"}, "mt/bin/64bit", "mt/data"},
		{"obs33", []string{"mt/mt.dll", "mt/data/locale/en-US.ini"}, "mt", "mt/data"},
		{"wrapped obs33", []string{"release/mt/mt.dll", "release/mt/data/locale/en-US.ini"}, "release/mt", "release/mt/data"},
		{"flat", []string{"mt.dll", "data/locale/en-US.ini"}, ".", "data"},
		{"no data", []string{"bin/64bit/mt.dll"}, "bin/64bit", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			touch(t, root, tc.files...)
			bin, data, err := DetectLayout(root, "mt", ".dll")
			if err != nil {
				t.Fatal(err)
			}
			rel := func(p string) string {
				if p == "" {
					return ""
				}
				r, _ := filepath.Rel(root, p)
				return filepath.ToSlash(r)
			}
			if rel(bin) != tc.wantBin || rel(data) != tc.wantData {
				t.Fatalf("got bin=%q data=%q, want bin=%q data=%q", rel(bin), rel(data), tc.wantBin, tc.wantData)
			}
		})
	}
}

func installedFixture(t *testing.T, module string) Installed {
	t.Helper()
	dir := t.TempDir()
	touch(t, dir, "bin/"+module+".dll", "bin/helper.dll", "data/locale/en-US.ini")
	return Installed{ID: module, Module: module, Version: "1.0.0", Platform: PlatformWindowsX64, Dir: dir}
}

func TestAssembleModern(t *testing.T) {
	run := t.TempDir()
	env, err := Assemble(run, obsver.MustParse("33.0.1"), []Installed{installedFixture(t, "mt")})
	if err != nil {
		t.Fatal(err)
	}
	if len(env) != 1 || env[0] != EnvPluginsPath+"="+filepath.Join(run, "plugins") {
		t.Fatalf("env = %v", env)
	}
	for _, f := range []string{"plugins/mt/mt.dll", "plugins/mt/helper.dll", "plugins/mt/data/locale/en-US.ini"} {
		if _, err := os.Stat(filepath.Join(run, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
}

func TestAssembleLegacy(t *testing.T) {
	run := t.TempDir()
	env, err := Assemble(run, obsver.MustParse("32.2.2"), []Installed{installedFixture(t, "mt")})
	if err != nil {
		t.Fatal(err)
	}
	if len(env) != 2 {
		t.Fatalf("env = %v", env)
	}
	for _, f := range []string{"legacy/bin/mt.dll", "legacy/data/mt/locale/en-US.ini"} {
		if _, err := os.Stat(filepath.Join(run, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
}

func TestAssembleRejectsDuplicateModules(t *testing.T) {
	a, b := installedFixture(t, "mt"), installedFixture(t, "mt")
	b.ID = "fork"
	if _, err := Assemble(t.TempDir(), obsver.MustParse("33.0.0"), []Installed{a, b}); err == nil {
		t.Fatal("expected duplicate module error")
	}
}

func TestBestRespectsRanges(t *testing.T) {
	sha := strings.Repeat("a", 64)
	e := Entry{ID: "mt", Name: "Move", Module: "mt", Releases: []Release{
		{Version: "2.0.0", OBSMin: "33.0.0", Artifacts: []Artifact{{Platform: PlatformWindowsX64, Format: FormatZip, URL: "https://x/2.zip", SHA256: sha}}},
		{Version: "1.5.0", OBSMin: "30.0.0", OBSMax: "33.0.0", Artifacts: []Artifact{{Platform: PlatformWindowsX64, Format: FormatZip, URL: "https://x/1.zip", SHA256: sha}}},
	}}
	if c, ok := e.Best(PlatformWindowsX64, obsver.MustParse("32.2.2")); !ok || c.Release.Version != "1.5.0" {
		t.Fatalf("OBS 32: got %+v %v", c.Release, ok)
	}
	if c, ok := e.Best(PlatformWindowsX64, obsver.MustParse("33.0.0-rc1")); !ok || c.Release.Version != "2.0.0" {
		t.Fatalf("OBS 33 rc: got %+v %v", c.Release, ok)
	}
	if _, ok := e.Best(PlatformFlatpak, obsver.MustParse("33.0.0")); ok {
		t.Fatal("no flatpak artifact expected")
	}
}

func TestParseDropsInvalidEntries(t *testing.T) {
	data := []byte(`{"schema":1,"plugins":[
	  {"id":"ok","name":"OK","module":"ok","releases":[{"version":"1.0.0","artifacts":[{"platform":"flatpak","format":"flatpak","flatpak_ref":"com.obsproject.Studio.Plugin.OK"}]}]},
	  {"id":"nosha","name":"Bad","module":"bad","releases":[{"version":"1.0.0","artifacts":[{"platform":"windows-x64","format":"zip","url":"https://x/y.zip"}]}]},
	  {"id":"http","name":"Bad","module":"bad","releases":[{"version":"1.0.0","artifacts":[{"platform":"windows-x64","format":"zip","url":"http://x/y.zip","sha256":"` + strings.Repeat("b", 64) + `"}]}]}
	]}`)
	c, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Plugins) != 1 || c.Plugins[0].ID != "ok" {
		t.Fatalf("plugins = %+v", c.Plugins)
	}
}

func TestParseNSIS(t *testing.T) {
	sum := strings.Repeat("c", 64)
	data := []byte(`{"schema":1,"plugins":[
	  {"id":"se","name":"SE","module":"se","releases":[{"version":"26.9.4.994","obs_min":"32.2.0","artifacts":[{"platform":"windows-x64","format":"nsis","url":"https://x/setup.exe","sha256":"` + sum + `"}]}]},
	  {"id":"nomodule","name":"Bad","releases":[{"version":"1.0.0","artifacts":[{"platform":"windows-x64","format":"nsis","url":"https://x/setup.exe","sha256":"` + sum + `"}]}]},
	  {"id":"nosha","name":"Bad","module":"bad","releases":[{"version":"1.0.0","artifacts":[{"platform":"windows-x64","format":"nsis","url":"https://x/setup.exe"}]}]}
	]}`)
	c, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Plugins) != 1 || c.Plugins[0].ID != "se" {
		t.Fatalf("plugins = %+v", c.Plugins)
	}
	e := c.Plugins[0]
	if _, ok := e.Best(PlatformWindowsX64, obsver.MustParse("32.1.0")); ok {
		t.Error("release offered below obs_min")
	}
	if got, ok := e.Best(PlatformWindowsX64, obsver.MustParse("32.2.1")); !ok || got.Release.Version != "26.9.4.994" {
		t.Errorf("best = %+v", got)
	}
	if e.Supports(PlatformFlatpak) || e.SystemNames() != "Windows" {
		t.Errorf("Windows-only plugin: %q", e.SystemNames())
	}
}

// TestUnpackNSIS checks a real installer named in NSIS_SAMPLE with the
// module in NSIS_SAMPLE_MODULE, for example the SE.Live installer.
func TestUnpackNSIS(t *testing.T) {
	file, module := os.Getenv("NSIS_SAMPLE"), os.Getenv("NSIS_SAMPLE_MODULE")
	if file == "" || module == "" {
		t.Skip("NSIS_SAMPLE and NSIS_SAMPLE_MODULE not set")
	}
	dir := t.TempDir()
	if err := Unpack(FormatNSIS, file, dir); err != nil {
		t.Fatal(err)
	}
	bin, data, err := DetectLayout(dir, module, ".dll")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("bin %s, data %s", bin, data)
	if matches, _ := filepath.Glob(filepath.Join(bin, "*.pdb")); len(matches) > 0 {
		t.Errorf("debug symbols extracted: %v", matches)
	}
}

func TestUnpackZipWithProgram(t *testing.T) {
	// A ZIP archive whose only file is a program, but no NSIS installer,
	// is extracted as it is.
	zipPath := filepath.Join(t.TempDir(), "tool.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("Tool/tool.exe")
	_, _ = w.Write([]byte("MZ not an installer"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	dir := filepath.Join(t.TempDir(), "out")
	if err := Unpack(FormatZip, zipPath, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Tool", "tool.exe")); err != nil {
		t.Fatalf("program not extracted: %v", err)
	}
}
