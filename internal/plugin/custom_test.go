package plugin

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

func TestCustomStore(t *testing.T) {
	st := CustomStore{Root: t.TempDir()}
	c, err := st.Create("  Mein Plugin (Beta)  ", "test")
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Mein Plugin (Beta)" || c.Key() != CustomIDPrefix+c.ID || len(c.ID) < 10 {
		t.Errorf("created %+v", c)
	}
	if _, err := os.Stat(c.FilesDir()); err != nil {
		t.Fatal(err)
	}
	v := obsver.MustParse("32.0.2")
	if known, _ := c.Result(v); known {
		t.Error("result known before any session")
	}
	if err := st.Record(c.ID, v, true); err != nil {
		t.Fatal(err)
	}
	if err := st.Record(c.ID, obsver.MustParse("33.0.0"), false); err != nil {
		t.Fatal(err)
	}
	if err := st.Rename(c.ID, "Anderer Name"); err != nil {
		t.Fatal(err)
	}
	list, err := st.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v, %v", list, err)
	}
	got := list[0]
	if known, loaded := got.Result(v); !known || !loaded || got.Name != "Anderer Name" || got.LastLoaded() != "32.0.2" {
		t.Errorf("after records: %+v", got)
	}
	if _, err := st.Get("../x"); err == nil {
		t.Error("path in id accepted")
	}
	if err := st.Remove(c.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := st.List(); len(list) != 0 {
		t.Error("not removed")
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{"Mein Plugin (Beta)": "mein-plugin-beta", "äöü": "plugin", "A--B": "a-b"} {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReadLog(t *testing.T) {
	dir := t.TempDir()
	log := `21:04:03.100: CPU Name: Test
21:04:03.101: OBS 31.1.2 (64-bit, windows)
21:04:05.000: ---------------------------------
21:04:05.001:   Loaded Modules:
21:04:05.001:     win-wasapi.dll
21:04:05.001:     move-transition.dll
21:04:05.002: ---------------------------------
21:04:05.003:     not-a-module.dll
`
	p := filepath.Join(dir, "2026-11-28 21-04-03.txt")
	if err := os.WriteFile(p, []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := ReadLog(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Version != "31.1.2" || !info.Complete || !info.Loaded["move-transition"] || info.Loaded["not-a-module"] || len(info.Loaded) != 2 {
		t.Errorf("info = %+v", info)
	}
	if NewestLog(dir, time.Now().Add(time.Hour)) != "" {
		t.Error("log older than the session start returned")
	}
	if NewestLog(dir, time.Now().Add(-time.Hour)) != p {
		t.Error("newest log not found")
	}
	linux := filepath.Join(dir, "b.txt")
	_ = os.WriteFile(linux, []byte("12:00:00.000: OBS 30.2.3 (linux)\n"), 0o644)
	if info, _ := ReadLog(linux); info.Version != "30.2.3" || info.Complete {
		t.Errorf("linux log = %+v", info)
	}
}
