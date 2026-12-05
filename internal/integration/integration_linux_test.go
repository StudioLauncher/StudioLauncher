//go:build linux

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecQuote(t *testing.T) {
	for in, want := range map[string]string{
		"/opt/StudioLauncher/studiolauncher": `"/opt/StudioLauncher/studiolauncher"`,
		`/home/a b/100%/x`:                   `"/home/a b/100%%/x"`,
		`/tmp/$HOME/"q"`:                     `"/tmp/\\$HOME/\\"q\\""`,
	} {
		if got := execQuote(in); got != want {
			t.Errorf("execQuote(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestRegisterAndCurrent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "share"))
	// Make xdg-user-dir unavailable so that ~/Desktop is used.
	t.Setenv("PATH", t.TempDir())
	if err := os.Mkdir(filepath.Join(home, "Desktop"), 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(home, "Downloads", "studio launcher")
	if err := Register(Options{Executable: exe, Version: "1.2.0", Desktop: true}); err != nil {
		t.Fatal(err)
	}
	st := Current()
	if !st.Registered || st.Executable != exe || st.Version != "1.2.0" || !st.Desktop {
		t.Fatalf("status = %+v", st)
	}
	data, _ := os.ReadFile(filepath.Join(home, "share", "applications", "io.github.studiolauncher.desktop"))
	if !strings.Contains(string(data), `Exec="`+exe+`"`) || !strings.Contains(string(data), "Icon=io.github.studiolauncher\n") {
		t.Errorf("desktop entry:\n%s", data)
	}
	icon := filepath.Join(home, "share", "icons", "hicolor", "256x256", "apps", "io.github.studiolauncher.png")
	if fi, err := os.Stat(icon); err != nil || fi.Size() == 0 {
		t.Errorf("icon not installed: %v", err)
	}
	fi, err := os.Stat(filepath.Join(home, "Desktop", "io.github.studiolauncher.desktop"))
	if err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Errorf("desktop shortcut missing or not executable: %v", err)
	}

	// Re-registering without desktop shortcut removes it.
	if err := Register(Options{Executable: exe, Version: "1.3.0"}); err != nil {
		t.Fatal(err)
	}
	if st := Current(); st.Desktop || st.Version != "1.3.0" {
		t.Errorf("status after update = %+v", st)
	}
	if err := Unregister(); err != nil {
		t.Fatal(err)
	}
	if Current().Registered {
		t.Error("still registered")
	}
	if _, err := os.Stat(icon); !os.IsNotExist(err) {
		t.Errorf("icon not removed: %v", err)
	}
}

func TestOutdated(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "old")
	if err := os.WriteFile(old, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	st := Status{Registered: true, Executable: old, Version: "1.0.0"}
	if st.Outdated(old, "2.0.0") {
		t.Error("same executable is never outdated")
	}
	if !st.Outdated(filepath.Join(dir, "new"), "1.1.0") {
		t.Error("newer version elsewhere should be offered")
	}
	if st.Outdated(filepath.Join(dir, "new"), "0.9.0") || st.Outdated(filepath.Join(dir, "new"), "0.0.0-dev") {
		t.Error("older or development version should not be offered")
	}
	st.Executable = filepath.Join(dir, "missing")
	if !st.Outdated(filepath.Join(dir, "new"), "0.9.0") {
		t.Error("missing registered executable should be offered")
	}
}
