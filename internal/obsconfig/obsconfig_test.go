package obsconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureAndList(t *testing.T) {
	r := Root(filepath.Join(t.TempDir(), "obs-studio"))
	if r.Exists() {
		t.Fatal("fresh root should not exist")
	}
	if _, err := r.EnsureProfile("Stream: Main"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.EnsureSceneCollection("Talk Show"); err != nil {
		t.Fatal(err)
	}
	// Ensure is idempotent.
	if _, err := r.EnsureProfile("Stream: Main"); err != nil {
		t.Fatal(err)
	}

	ps, err := r.Profiles()
	if err != nil || len(ps) != 1 || ps[0].Name != "Stream: Main" {
		t.Fatalf("profiles = %+v, %v", ps, err)
	}
	if filepath.Base(ps[0].Dir) != "Stream_ Main" {
		t.Errorf("unexpected dir name %q", filepath.Base(ps[0].Dir))
	}
	cs, err := r.SceneCollections()
	if err != nil || len(cs) != 1 || cs[0].Name != "Talk Show" {
		t.Fatalf("collections = %+v, %v", cs, err)
	}
	if !r.Exists() {
		t.Fatal("root should exist now")
	}
}

func TestReadIniWithBOM(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "basic.ini")
	if err := os.WriteFile(p, []byte("\ufeff[General]\nName=Gaming\n[Video]\nBaseCX=1920\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := readIniValue(p, "General", "Name"); got != "Gaming" {
		t.Fatalf("got %q", got)
	}
}

func TestSetModulesEnabledPreservesForeignEntries(t *testing.T) {
	r := Root(t.TempDir())
	existing := `[{"display_name":"Other","module_name":"other","id":"x","version":"1","enabled":true,"sources":["a"],"outputs":[],"encoders":[],"services":[]}]`
	if err := os.MkdirAll(filepath.Dir(r.ModulesFile()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r.ModulesFile(), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.SetModulesEnabled(map[string]bool{"move-transition": false}); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	data, _ := os.ReadFile(r.ModulesFile())
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(got))
	}
	if got[0]["module_name"] != "other" || got[0]["enabled"] != true {
		t.Errorf("foreign entry changed: %v", got[0])
	}
	if got[1]["module_name"] != "move-transition" || got[1]["enabled"] != false {
		t.Errorf("new entry wrong: %v", got[1])
	}
	for _, k := range []string{"display_name", "id", "version", "sources", "outputs", "encoders", "services"} {
		if _, ok := got[1][k]; !ok {
			t.Errorf("new entry lacks key %q", k)
		}
	}
}

func TestMergeFrom(t *testing.T) {
	src := Root(t.TempDir())
	dst := Root(t.TempDir())
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(string(src), "basic", "profiles", "Main", "basic.ini"), "src")
	write(filepath.Join(string(src), "basic", "profiles", "Other", "basic.ini"), "src")
	write(filepath.Join(string(src), "basic", "scenes", "Show.json"), "{}")
	write(filepath.Join(string(src), "basic", "scenes", "Show.json.bak"), "{}")
	write(filepath.Join(string(src), "plugin_config", "x", "a.json"), "src")
	write(filepath.Join(string(dst), "basic", "profiles", "Main", "basic.ini"), "dst")
	write(filepath.Join(string(dst), "plugin_config", "x", "a.json"), "dst")

	res, err := dst.MergeFrom(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Profiles) != 1 || res.Profiles[0] != "Other" || len(res.Collections) != 1 || len(res.Skipped) != 1 || res.Skipped[0] != "Main" {
		t.Errorf("result = %+v", res)
	}
	if b, _ := os.ReadFile(filepath.Join(string(dst), "basic", "profiles", "Main", "basic.ini")); string(b) != "dst" {
		t.Error("existing profile overwritten")
	}
	if b, _ := os.ReadFile(filepath.Join(string(dst), "plugin_config", "x", "a.json")); string(b) != "dst" {
		t.Error("existing plugin setting overwritten")
	}
	if _, err := os.Stat(filepath.Join(string(dst), "basic", "scenes", "Show.json.bak")); err == nil {
		t.Error("backup file copied")
	}
}

func TestDuplicate(t *testing.T) {
	r := Root(t.TempDir())
	p, err := r.EnsureProfile("Stream")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Dir, "basic.ini"), []byte("\ufeff[General]\nName=Stream\n[Output]\nMode=Advanced\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := r.EnsureSceneCollection("Show")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.File, []byte(`{"name":"Show","id":12345678901234567890,"sources":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	np, err := r.DuplicateProfile("Stream", "Stream-Backup-OBS-31.0.2")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := r.FindProfile("Stream-Backup-OBS-31.0.2"); !ok || got.Dir != np.Dir {
		t.Errorf("duplicate profile not found: %+v", got)
	}
	data, _ := os.ReadFile(filepath.Join(np.Dir, "basic.ini"))
	if !strings.Contains(string(data), "Mode=Advanced") {
		t.Errorf("settings not copied: %s", data)
	}
	if _, ok := r.FindProfile("Stream"); !ok {
		t.Error("original profile lost")
	}
	nc, err := r.DuplicateSceneCollection("Show", "Show-Backup-OBS-31.0.2")
	if err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(nc.File)
	if !strings.Contains(string(data), "12345678901234567890") || !strings.Contains(string(data), `"name": "Show-Backup-OBS-31.0.2"`) {
		t.Errorf("collection copy: %s", data)
	}
	if _, err := r.DuplicateProfile("Stream", "Stream-Backup-OBS-31.0.2"); err == nil {
		t.Error("duplicate name accepted")
	}
}
