package obsruntime

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveAndRecoverConfig(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "spaces", "default", "obs-config")
	link := filepath.Join(root, "obs", "32.0.1", "config")
	if err := os.MkdirAll(filepath.Join(target, "obs-studio"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "obs-studio", "global.ini"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := moveConfig(link, target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(link, "obs-studio", "global.ini")); err != nil {
		t.Fatal("configuration not moved:", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("home still exists")
	}

	// The whole data folder moves, as a USB stick that gets another drive
	// letter: the relative marker still finds the home.
	moved := filepath.Join(t.TempDir(), "stick")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	link = filepath.Join(moved, "obs", "32.0.1", "config")
	target = filepath.Join(moved, "spaces", "default", "obs-config")
	if err := RecoverConfig(link); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "obs-studio", "global.ini")); err != nil {
		t.Fatal("configuration not moved back:", err)
	}
	if _, err := os.Stat(filepath.Join(target, movedMarker)); !os.IsNotExist(err) {
		t.Error("marker left behind")
	}
	if _, err := os.Stat(link); !os.IsNotExist(err) {
		t.Error("link location not cleared")
	}
	// Nothing to do any more.
	if err := RecoverConfig(link); err != nil {
		t.Fatal(err)
	}
}

func TestRecoverConfigKeepsBoth(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "home")
	link := filepath.Join(root, "obs", "config")
	for _, d := range []string{target, filepath.Dir(link)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := moveConfig(link, target); err != nil {
		t.Fatal(err)
	}
	// Something created the home again in the meantime.
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := RecoverConfig(link); err != nil {
		t.Fatal(err)
	}
	matches, _ := filepath.Glob(target + ".moved-*")
	if len(matches) != 1 {
		t.Errorf("moved configuration not kept aside: %v", matches)
	}
}

func TestRecoverConfigIgnoresForeignDirectory(t *testing.T) {
	link := filepath.Join(t.TempDir(), "config")
	if err := os.MkdirAll(link, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := RecoverConfig(link); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(link); err != nil {
		t.Error("unrelated directory touched")
	}
}

func TestValidHome(t *testing.T) {
	for rel, want := range map[string]bool{
		filepath.Join("..", "..", "..", "spaces", "default", "obs-config"): true,
		filepath.Join("..", "home"):                                        true,
		filepath.Join("..", "..", "..", "..", "..", "x"):                   false,
		filepath.Join("..", "a", "..", "..", "b"):                          true, // same as ../../b
		"home":                             false,
		"":                                 false,
		filepath.Join("..", ".."):          false,
		string(filepath.Separator) + "etc": false,
	} {
		if got := validHome(rel); got != want {
			t.Errorf("validHome(%q) = %v, want %v", rel, got, want)
		}
	}
}
