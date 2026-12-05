package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestEncodeICO(t *testing.T) {
	logo := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 64; y < 192; y++ {
		for x := 64; x < 192; x++ {
			logo.SetNRGBA(x, y, color.NRGBA{R: 230, G: 20, B: 50, A: 255})
		}
	}
	sizes := []int{16, 48, 256}
	ico, err := encodeICO(logo, sizes)
	if err != nil {
		t.Fatal(err)
	}
	var dir [3]uint16
	if err := binary.Read(bytes.NewReader(ico), binary.LittleEndian, &dir); err != nil {
		t.Fatal(err)
	}
	if dir != [3]uint16{0, 1, 3} {
		t.Fatalf("ICONDIR = %v", dir)
	}
	end := 6 + 16*len(sizes)
	for i, s := range sizes {
		e := ico[6+16*i : 6+16*(i+1)]
		dim := int(e[0])
		if dim == 0 {
			dim = 256
		}
		size := int(binary.LittleEndian.Uint32(e[8:]))
		offset := int(binary.LittleEndian.Uint32(e[12:]))
		if dim != s || int(e[1]) != int(e[0]) || binary.LittleEndian.Uint16(e[6:]) != 32 {
			t.Errorf("entry %d: %v", i, e)
		}
		if offset != end {
			t.Errorf("entry %d starts at %d, want %d", i, offset, end)
		}
		end = offset + size
		data := ico[offset:end]
		if s == 256 {
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil || img.Bounds().Dx() != 256 {
				t.Errorf("256 pixel image is not a 256 pixel PNG: %v", err)
			}
			continue
		}
		maskStride := ((s + 31) / 32) * 4
		if want := 40 + s*s*4 + maskStride*s; len(data) != want {
			t.Errorf("%d pixel bitmap has %d bytes, want %d", s, len(data), want)
		}
		if w, h := int32(binary.LittleEndian.Uint32(data[4:])), int32(binary.LittleEndian.Uint32(data[8:])); w != int32(s) || h != int32(2*s) {
			t.Errorf("%d pixel bitmap header says %dx%d", s, w, h)
		}
		// The centre pixel is red; rows are stored bottom-up as BGRA.
		px := 40 + ((s-1-s/2)*s+s/2)*4
		if b, g, r, a := data[px], data[px+1], data[px+2], data[px+3]; r < 200 || g > 60 || b > 80 || a != 255 {
			t.Errorf("%d pixel bitmap centre = %d,%d,%d,%d", s, r, g, b, a)
		}
		// A corner pixel is transparent.
		if data[40+3] != 0 {
			t.Errorf("%d pixel bitmap corner is not transparent", s)
		}
	}
	if end != len(ico) {
		t.Errorf("icon has %d bytes after the last image", len(ico)-end)
	}
}
