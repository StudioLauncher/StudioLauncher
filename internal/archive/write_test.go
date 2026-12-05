package archive

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"io"
	"testing"
)

func TestMethod(t *testing.T) {
	text := bytes.Repeat([]byte("scene collection settings "), 20000)
	noise := make([]byte, 300<<10)
	_, _ = rand.Read(noise)
	for _, tc := range []struct {
		name string
		data []byte
		want uint16
	}{
		{"clip.MP4", nil, zip.Store},
		{"overlay.png", text, zip.Store},
		{"settings.json", text, zip.Deflate},
		{"small.bin", noise[:1000], zip.Deflate},
		{"video.unknown", noise, zip.Store},
		{"libobs.dll", text, zip.Deflate},
	} {
		var r io.ReaderAt
		if tc.data != nil {
			r = bytes.NewReader(tc.data)
		}
		if got := Method(tc.name, r, int64(len(tc.data))); got != tc.want {
			t.Errorf("Method(%s) = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestNewWriterRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	zw := NewWriter(&buf)
	data := bytes.Repeat([]byte("abc"), 10000)
	w, err := zw.CreateHeader(&zip.FileHeader{Name: "a.txt", Method: zip.Deflate})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(data)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	if !bytes.Equal(got, data) || zr.File[0].CompressedSize64 >= uint64(len(data))/10 {
		t.Errorf("round trip: %d bytes, compressed %d", len(got), zr.File[0].CompressedSize64)
	}
}
