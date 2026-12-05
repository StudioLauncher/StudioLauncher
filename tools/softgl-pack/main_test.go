package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func TestPackRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "lib.dll")
	data := bytes.Repeat([]byte("MZ\x90\x00 library code "), 50000)
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "lib.dll.zst")
	h := sha256.New()
	if err := pack(src, dst, h); err != nil {
		t.Fatal(err)
	}
	if want := sha256.Sum256(data); !bytes.Equal(h.Sum(nil), want[:]) {
		t.Error("the payload id is not computed over the uncompressed library")
	}
	f, err := os.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := zstd.NewReader(f, zstd.WithDecoderMaxWindow(MaxWindow))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestWindowFor(t *testing.T) {
	for size, want := range map[int64]int{0: 1 << 20, 1 << 20: 1 << 20, 3 << 20: 4 << 20, 60 << 20: 64 << 20, 200 << 20: MaxWindow} {
		if got := windowFor(size); got != want {
			t.Errorf("windowFor(%d) = %d, want %d", size, got, want)
		}
	}
}
