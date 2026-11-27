package obsruntime

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

func fakeOBSZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"bin/64bit/obs64.exe", "data/obs-studio/locale/en-US.ini", "obs-plugins/64bit/win-capture.dll"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("x"))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestZipInstallPrepareCleanup exercises the Windows backend end to end with
// a local HTTP server. Starting the process itself is not part of the test.
func TestZipInstallPrepareCleanup(t *testing.T) {
	payload := fakeOBSZip(t)
	sum := sha256.Sum256(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(payload) }))
	defer srv.Close()

	base := t.TempDir()
	b := &ZipBackend{Dir: filepath.Join(base, "obs"), Downloads: filepath.Join(base, "dl"), Arch: "x64", HTTP: srv.Client()}
	inst, err := b.Install(context.Background(), Available{
		Version: obsver.MustParse("33.0.1"), URL: srv.URL + "/obs.zip", SHA256: hex.EncodeToString(sum[:]),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Executable != filepath.Join("bin", "64bit", "obs64.exe") {
		t.Errorf("executable = %q", inst.Executable)
	}
	if _, err := os.Stat(filepath.Join(inst.Path, "portable_mode.txt")); err != nil {
		t.Error("portable marker missing")
	}

	cfg := filepath.Join(base, "space", "obs-config")
	prep, err := b.Prepare(context.Background(), inst, LaunchRequest{
		ConfigDir: cfg, RunDir: filepath.Join(base, "run"), Profile: "Main", Collection: "Show",
	})
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(inst.Path, "config")
	fi, err := os.Lstat(link)
	if err != nil || !fsutil.IsLink(fi) {
		t.Fatalf("config link missing: %v", err)
	}
	for _, want := range []string{"--portable", "--disable-updater", "--profile", "Main", "--collection", "Show"} {
		if !slices.Contains(prep.Cmd.Args, want) {
			t.Errorf("argument %q missing in %v", want, prep.Cmd.Args)
		}
	}
	if prep.Cmd.Dir != filepath.Join(inst.Path, "bin", "64bit") {
		t.Errorf("working directory = %q", prep.Cmd.Dir)
	}

	// Data written through the link must survive cleanup and uninstall.
	if err := os.WriteFile(filepath.Join(link, "marker"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := prep.Cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Error("config link not removed by cleanup")
	}
	if _, err := b.Prepare(context.Background(), inst, LaunchRequest{ConfigDir: cfg, RunDir: filepath.Join(base, "run2")}); err != nil {
		t.Fatal(err)
	}
	if err := b.Uninstall(context.Background(), inst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg, "marker")); err != nil {
		t.Fatal("user configuration was deleted together with the OBS version")
	}
}

func TestZipInstallRejectsWrongChecksum(t *testing.T) {
	payload := fakeOBSZip(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(payload) }))
	defer srv.Close()
	base := t.TempDir()
	b := &ZipBackend{Dir: filepath.Join(base, "obs"), Downloads: filepath.Join(base, "dl"), Arch: "x64", HTTP: srv.Client()}
	_, err := b.Install(context.Background(), Available{Version: obsver.MustParse("33.0.1"), URL: srv.URL, SHA256: "00"}, nil)
	if err == nil {
		t.Fatal("expected checksum error")
	}
	if _, err := os.Stat(filepath.Join(b.Dir, "33.0.1")); !os.IsNotExist(err) {
		t.Fatal("nothing may be installed after a failed verification")
	}
}
