package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRemoveTreeKeepsLinkTarget guards the central safety property: removing
// an OBS installation must not delete the user data a link points to.
func TestRemoveTreeKeepsLinkTarget(t *testing.T) {
	base := t.TempDir()
	userData := filepath.Join(base, "user")
	install := filepath.Join(base, "install")
	if err := os.MkdirAll(filepath.Join(userData, "obs-studio"), 0o755); err != nil {
		t.Fatal(err)
	}
	precious := filepath.Join(userData, "obs-studio", "scene.json")
	if err := os.WriteFile(precious, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(install, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := LinkDir(userData, filepath.Join(install, "config")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveTree(install); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install); !os.IsNotExist(err) {
		t.Fatalf("install dir still exists: %v", err)
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatalf("link target was damaged: %v", err)
	}
}

func TestUnlinkDirRefusesRealDir(t *testing.T) {
	d := t.TempDir()
	if err := UnlinkDir(d); err == nil {
		t.Fatal("expected refusal for a real directory")
	}
}

func TestHumanSize(t *testing.T) {
	cases := map[int64]string{512: "512 B", 2048: "2.0 KiB", 5 << 20: "5.0 MiB"}
	for in, want := range cases {
		if got := HumanSize(in); got != want {
			t.Errorf("HumanSize(%d) = %q, want %q", in, got, want)
		}
	}
}
