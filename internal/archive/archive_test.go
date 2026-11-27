package archive

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestExtractZip(t *testing.T) {
	src := writeZip(t, map[string]string{
		"bin/64bit/obs64.exe": "exe",
		"data/locale/de.ini":  "x=y",
	})
	dest := t.TempDir()
	if err := ExtractZip(src, dest); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "bin", "64bit", "obs64.exe"))
	if err != nil || string(b) != "exe" {
		t.Fatalf("unexpected content %q, %v", b, err)
	}
}

func TestExtractZipRejectsTraversal(t *testing.T) {
	for _, name := range []string{"../evil.txt", "a/../../evil.txt", "/abs/evil.txt", `..\evil.txt`} {
		src := writeZip(t, map[string]string{name: "x"})
		err := ExtractZip(src, t.TempDir())
		if !errors.Is(err, ErrUnsafePath) {
			t.Errorf("%q: expected ErrUnsafePath, got %v", name, err)
		}
	}
}
