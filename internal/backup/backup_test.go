package backup

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

func write(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture creates a data folder with one space, a scene collection that
// references a file in the assets folder and one outside of it, settings
// and an installed OBS version.
func fixture(t *testing.T) (root, external string) {
	root = t.TempDir()
	sp := filepath.Join(root, "spaces", "default")
	assetsDir := filepath.Join(sp, "assets")
	external = filepath.Join(t.TempDir(), "logo.png")
	write(t, external, "png")
	write(t, filepath.Join(assetsDir, "intro.mp4"), "video")
	write(t, filepath.Join(sp, "space.json"), `{"kind":"user","assets_root":"`+filepath.ToSlash(assetsDir)+`"}`)
	write(t, filepath.Join(sp, "profiles.json"), `{"version":1,"profiles":[]}`)
	scene := `{"name":"Show","sources":[{"settings":{"local_file":"` + filepath.ToSlash(filepath.Join(assetsDir, "intro.mp4")) +
		`"}},{"settings":{"file":"` + filepath.ToSlash(external) + `"}}]}`
	write(t, filepath.Join(sp, "obs-config", "obs-studio", "basic", "scenes", "Show.json"), scene)
	write(t, filepath.Join(sp, "obs-config", "obs-studio", "basic", "profiles", "Main", "basic.ini"), "[General]\nName=Main\n")
	write(t, filepath.Join(sp, "xdg", "cache", "big.bin"), "cache")
	if err := state.Save(filepath.Join(root, "state.json"), state.State{SelectedVersion: "32.0.1", SoftwareFallback: true}); err != nil {
		t.Fatal(err)
	}
	obsDir := filepath.Join(root, "obs", "windows-x64", "32.0.1")
	write(t, filepath.Join(obsDir, "bin", "64bit", "obs64.exe"), "obs")
	write(t, filepath.Join(root, "versions.json"), `{"version":1,"installed":[{"backend":"zip","version":"32.0.1","path":`+
		jsonString(obsDir)+`,"installed_at":"2026-01-01T00:00:00Z"}]}`)
	write(t, filepath.Join(root, "plugins", "move-transition", "3.2.2", "windows-x64", "plugin.json"), `{}`)
	write(t, filepath.Join(root, "custom-plugins", "mine-1234", "plugin.json"), `{"name":"Mine"}`)
	return root, external
}

func jsonString(s string) string {
	var b bytes.Buffer
	_ = jsonEncode(&b, s)
	return strings.TrimSpace(b.String())
}

func options(root string) Options {
	return Options{
		Root: root, SpaceDir: filepath.Join(root, "spaces", "default"), StateFile: filepath.Join(root, "state.json"),
		Runtimes: true, RuntimeDirs: []string{filepath.Join("obs", "windows-x64")},
		VersionsFile: filepath.Join(root, "versions.json"), PluginsDir: filepath.Join(root, "plugins"),
		OBSVersions: []string{"32.0.1", "31.1.2"}, SelectedVersion: "32.0.1", AppVersion: "1.0.0",
		CustomPluginsDir: filepath.Join(root, "custom-plugins"),
	}
}

func TestCreateAndRestoreEncryptedSelfExtracting(t *testing.T) {
	root, external := fixture(t)
	launcher := filepath.Join(t.TempDir(), "launcher.exe")
	write(t, launcher, "MZ-program-bytes")

	o := options(root)
	o.Password = "correct horse"
	o.Launcher = launcher
	dst := filepath.Join(t.TempDir(), "backup.exe")
	sum, err := Create(dst, o)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Manifest.Collections != 1 || len(sum.Missing) != 0 {
		t.Errorf("summary: %+v", sum)
	}
	info, err := Inspect(dst)
	if err != nil || !info.Encrypted || !info.SelfExtracting() || info.Offset != int64(len("MZ-program-bytes")) {
		t.Fatalf("info = %+v, %v", info, err)
	}

	// The launcher can be recovered, also from a backup of a backup.
	exe := filepath.Join(t.TempDir(), "StudioLauncher.exe")
	if err := ExtractLauncher(dst, exe); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(exe); string(data) != "MZ-program-bytes" {
		t.Errorf("extracted launcher = %q", data)
	}
	o2 := o
	o2.Launcher = dst
	dst2 := filepath.Join(t.TempDir(), "backup2.exe")
	if _, err := Create(dst2, o2); err != nil {
		t.Fatal(err)
	}
	if info2, _ := Inspect(dst2); info2.Offset != info.Offset {
		t.Errorf("payload of the source backup was copied: offset %d", info2.Offset)
	}

	tmp := t.TempDir()
	if _, err := Open(dst, "", tmp); !errors.Is(err, ErrPasswordRequired) {
		t.Errorf("open without password: %v", err)
	}
	if _, err := Open(dst, "wrong", tmp); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("open with wrong password: %v", err)
	}
	a, err := Open(dst, "correct horse", tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.Manifest.SelectedVersion != "32.0.1" || a.Manifest.Profiles != 0 {
		t.Errorf("manifest: %+v", a.Manifest)
	}

	// Restore into another data folder that already has a space.
	newRoot := t.TempDir()
	write(t, filepath.Join(newRoot, "spaces", "default", "space.json"), `{"kind":"user"}`)
	newSpace := filepath.Join(newRoot, "spaces", "default")
	res, err := a.Restore(RestoreOptions{
		Root: newRoot, SpaceDir: newSpace, StateFile: filepath.Join(newRoot, "state.json"),
		Runtimes: true, VersionsFile: filepath.Join(newRoot, "versions.json"), PluginsDir: filepath.Join(newRoot, "plugins"),
		CustomPluginsDir: filepath.Join(newRoot, "custom-plugins"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(newRoot, "custom-plugins", "mine-1234", "plugin.json")); err != nil {
		t.Errorf("custom plugin not restored: %v", err)
	}
	if res.MovedAside == "" {
		t.Error("existing space was not moved aside")
	} else if _, err := os.Stat(filepath.Join(res.MovedAside, "spaces", "default", "space.json")); err != nil {
		t.Errorf("moved space missing: %v", err)
	}

	scene, err := os.ReadFile(filepath.Join(newSpace, "obs-config", "obs-studio", "basic", "scenes", "Show.json"))
	if err != nil {
		t.Fatal(err)
	}
	newAssets := filepath.ToSlash(filepath.Join(newSpace, "assets"))
	if !strings.Contains(string(scene), newAssets+"/intro.mp4") || strings.Contains(string(scene), filepath.ToSlash(external)) {
		t.Errorf("scene paths not rewritten:\n%s", scene)
	}
	if !strings.Contains(string(scene), newAssets+"/external/") {
		t.Errorf("external media not redirected:\n%s", scene)
	}
	if _, err := os.Stat(filepath.Join(newSpace, "xdg", "cache", "big.bin")); err == nil {
		t.Error("cache was backed up")
	}
	var meta map[string]any
	if err := jsonfile.Read(filepath.Join(newSpace, "space.json"), &meta); err != nil || meta["assets_root"] != filepath.Join(newSpace, "assets") {
		t.Errorf("space meta: %v %v", meta, err)
	}
	st, _ := state.Load(filepath.Join(newRoot, "state.json"))
	if st.SelectedVersion != "32.0.1" || st.SoftwareFallback {
		t.Errorf("state: %+v", st)
	}

	if runtime.GOOS == a.Manifest.Platform {
		if len(res.RestoredVersions) != 1 || res.RestoredVersions[0] != "32.0.1" {
			t.Errorf("restored versions: %v", res.RestoredVersions)
		}
		if len(res.MissingVersions) != 1 || res.MissingVersions[0] != "31.1.2" {
			t.Errorf("missing versions: %v", res.MissingVersions)
		}
		var reg versionsFile
		_ = jsonfile.Read(filepath.Join(newRoot, "versions.json"), &reg)
		if len(reg.Installed) != 1 || !strings.HasPrefix(reg.Installed[0]["path"].(string), newRoot) {
			t.Errorf("versions registry: %+v", reg)
		}
		if _, err := os.Stat(filepath.Join(newRoot, "plugins", "move-transition", "3.2.2", "windows-x64", "plugin.json")); err != nil {
			t.Errorf("plugins not restored: %v", err)
		}
	}
}

func TestPlainBackupAndDamage(t *testing.T) {
	root, _ := fixture(t)
	o := options(root)
	o.Runtimes = false
	dst := filepath.Join(t.TempDir(), "backup"+Extension)
	if _, err := Create(dst, o); err != nil {
		t.Fatal(err)
	}
	info, err := Inspect(dst)
	if err != nil || info.Encrypted || info.SelfExtracting() {
		t.Fatalf("info = %+v, %v", info, err)
	}
	a, err := Open(dst, "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if a.Manifest.Runtimes {
		t.Error("runtimes recorded although excluded")
	}
	_ = a.Close()

	if _, err := LauncherSize(dst); err == nil {
		t.Error("plain backup reported a launcher")
	}

	data, _ := os.ReadFile(dst)
	data[10] ^= 0xff
	if err := os.WriteFile(dst, data, 0o600); err != nil { //nolint:gosec // G703: test file below t.TempDir
		t.Fatal(err)
	}
	if _, err := Open(dst, "", t.TempDir()); !errors.Is(err, ErrDamaged) {
		t.Errorf("damaged file: %v", err)
	}
	if _, err := Inspect(filepath.Join(root, "state.json")); !errors.Is(err, ErrNoBackup) {
		t.Errorf("ordinary file: %v", err)
	}
}

func jsonEncode(b *bytes.Buffer, v any) error {
	return json.NewEncoder(b).Encode(v)
}

func TestCreateLeavesOutMediaFoldersAndExternal(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*Options, string)
	}{
		{"media folder", func(o *Options, external string) { o.MediaFolders = []string{filepath.Dir(external)} }},
		{"skip external", func(o *Options, _ string) { o.SkipExternal = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, external := fixture(t)
			o := options(root)
			tc.set(&o, external)
			dst := filepath.Join(t.TempDir(), "backup"+Extension)
			sum, err := Create(dst, o)
			if err != nil {
				t.Fatal(err)
			}
			wantSkipped := 0
			if o.SkipExternal {
				wantSkipped = 1
			}
			if sum.Skipped != wantSkipped || len(sum.Missing) != 0 {
				t.Errorf("summary: skipped %d, missing %v", sum.Skipped, sum.Missing)
			}
			a, err := Open(dst, "", t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			for _, f := range a.zr.File {
				if strings.Contains(f.Name, "/external/") {
					t.Errorf("external media packed: %s", f.Name)
				}
			}
		})
	}
}
