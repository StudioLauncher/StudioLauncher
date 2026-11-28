package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAssembleUserDir(t *testing.T) {
	src := t.TempDir()
	touch(t, src, "mod/mod.so", "mod/data/locale/en-US.ini")
	p := Installed{ID: "x", Module: "mod", Bin: filepath.Join(src, "mod"), Data: filepath.Join(src, "mod", "data")}
	dir := t.TempDir()
	// A plugin the user installed there himself stays untouched.
	touch(t, dir, "own/bin/64bit/own.so")
	own := Installed{ID: "y", Module: "own", Bin: filepath.Join(src, "mod")}

	created, err := AssembleUserDir(dir, []Installed{p, own})
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 1 {
		t.Fatalf("created = %v", created)
	}
	for _, f := range []string{"mod/bin/64bit/mod.so", "mod/data/locale/en-US.ini", "own/bin/64bit/own.so"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
	// A second session replaces the previous tree.
	if _, err := AssembleUserDir(dir, []Installed{p}); err != nil {
		t.Fatal(err)
	}
	if err := RemoveUserDir(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "mod")); !os.IsNotExist(err) {
		t.Error("module folder not removed")
	}
	if _, err := os.Stat(filepath.Join(dir, "own", "bin", "64bit", "own.so")); err != nil {
		t.Error("user's plugin removed")
	}
	if err := RemoveUserDir(filepath.Join(dir, "missing")); err != nil {
		t.Error(err)
	}
}
