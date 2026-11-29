package virtualcam

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindModules(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "data", "obs-plugins", "win-dshow")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := FindModules(root); ok {
		t.Fatal("found modules in an empty installation")
	}
	for _, n := range []string{Module64, Module32} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m64, m32, ok := FindModules(root)
	if !ok || filepath.Base(m64) != Module64 || filepath.Base(m32) != Module32 {
		t.Fatalf("got %q %q %v", m64, m32, ok)
	}
	copyTo := filepath.Join(root, "copy.dll")
	if err := copyFile(m64, copyTo); err != nil || !sameContent(m64, copyTo) || sameContent(m64, m32) {
		t.Errorf("copy: %v", err)
	}
}
