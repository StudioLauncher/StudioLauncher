// Command icongen derives the icon files of the project from the logo
// internal/branding/icon.png (256×256 pixels, transparent background):
//
//	internal/branding/studiolauncher.ico   Windows icon, embedded into the
//	                                       executable by tools/winres
//	internal/branding/tray.png             notification area (64×64)
//	docs/assets/logo.png                   logo of the documentation (128×128)
//	docs/assets/favicon.png                favicon of the documentation (48×48)
//
// The generated files are committed. Run the command from the repository
// root after changing the logo:
//
//	go run ./tools/icongen
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

// icoSizes are the edge lengths stored in the Windows icon. Windows picks
// the size that fits the display scaling (16 and 32 at 100 %, 20 and 40 at
// 125 %, 24 and 48 at 150 %, ...); 256 is used by Explorer for large views.
var icoSizes = []int{16, 20, 24, 32, 40, 48, 64, 96, 128, 256}

func main() {
	src := flag.String("in", filepath.Join("internal", "branding", "icon.png"), "logo, a square PNG of at least 256 pixels")
	flag.Parse()
	if err := run(*src); err != nil {
		fmt.Fprintln(os.Stderr, "icongen:", err)
		os.Exit(1)
	}
}

func run(src string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	logo, err := png.Decode(f)
	_ = f.Close()
	if err != nil {
		return fmt.Errorf("decode %s: %w", src, err)
	}
	b := logo.Bounds()
	if b.Dx() != b.Dy() || b.Dx() < 256 {
		return fmt.Errorf("%s must be square and at least 256 pixels wide, it is %dx%d", src, b.Dx(), b.Dy())
	}
	ico, err := encodeICO(logo, icoSizes)
	if err != nil {
		return err
	}
	branding := filepath.Dir(src)
	outputs := []struct {
		path string
		data func() ([]byte, error)
	}{
		{filepath.Join(branding, "studiolauncher.ico"), func() ([]byte, error) { return ico, nil }},
		{filepath.Join(branding, "tray.png"), func() ([]byte, error) { return encodePNG(scale(logo, 64)) }},
		{filepath.Join("docs", "assets", "logo.png"), func() ([]byte, error) { return encodePNG(scale(logo, 128)) }},
		{filepath.Join("docs", "assets", "favicon.png"), func() ([]byte, error) { return encodePNG(scale(logo, 48)) }},
	}
	for _, o := range outputs {
		data, err := o.data()
		if err != nil {
			return fmt.Errorf("%s: %w", o.path, err)
		}
		if err := os.MkdirAll(filepath.Dir(o.path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(o.path, data, 0o644); err != nil { //nolint:gosec // G306: generated files of the repository are not secret
			return err
		}
		fmt.Println("wrote", o.path)
	}
	return nil
}

// scale resizes img to size×size pixels with the Catmull-Rom filter, which
// keeps edges sharp when the logo is reduced to a few pixels.
func scale(img image.Image, size int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
	return dst
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeICO writes an icon file with one image per size. Sizes below 256
// are stored as 32-bit bitmaps, which every Windows version and resource
// tool reads; the 256 pixel image is stored as PNG, as Windows expects.
func encodeICO(img image.Image, sizes []int) ([]byte, error) {
	if len(sizes) == 0 || len(sizes) > 0xFFFF {
		return nil, errors.New("invalid number of icon sizes")
	}
	images := make([][]byte, len(sizes))
	for i, s := range sizes {
		scaled := scale(img, s)
		var err error
		if s >= 256 {
			images[i], err = encodePNG(scaled)
		} else {
			images[i] = encodeDIB(scaled)
		}
		if err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	// ICONDIR: reserved, type 1 (icon), number of images.
	_ = binary.Write(&buf, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))}) //nolint:gosec // G115: checked above
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := byte(s) //nolint:gosec // G115: 256 is stored as 0 by definition of the format
		if s >= 256 {
			dim = 0
		}
		// ICONDIRENTRY: width, height, palette size, reserved, planes,
		// bits per pixel, data size, data offset.
		buf.Write([]byte{dim, dim, 0, 0})
		_ = binary.Write(&buf, binary.LittleEndian, [2]uint16{1, 32})
		_ = binary.Write(&buf, binary.LittleEndian, [2]uint32{uint32(len(images[i])), uint32(offset)}) //nolint:gosec // G115: icon files are far below 4 GiB
		offset += len(images[i])
	}
	for _, data := range images {
		buf.Write(data)
	}
	return buf.Bytes(), nil
}

// encodeDIB returns the icon image format of Windows: a BITMAPINFOHEADER
// with doubled height, the colour pixels bottom-up as BGRA and a 1-bit AND
// mask, which is left empty because the alpha channel defines the shape.
func encodeDIB(img *image.NRGBA) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	maskStride := ((w + 31) / 32) * 4
	var buf bytes.Buffer
	header := struct {
		Size          uint32
		Width, Height int32
		Planes        uint16
		BitCount      uint16
		Compression   uint32
		SizeImage     uint32
		XPelsPerMeter int32
		YPelsPerMeter int32
		ClrUsed       uint32
		ClrImportant  uint32
	}{
		Size: 40, Width: int32(w), Height: int32(2 * h), Planes: 1, BitCount: 32, //nolint:gosec // G115: at most 255 pixels
		SizeImage: uint32(w*h*4 + maskStride*h), //nolint:gosec // G115: at most 255 pixels
	}
	_ = binary.Write(&buf, binary.LittleEndian, header)
	for y := h - 1; y >= 0; y-- {
		for x := range w {
			c := img.NRGBAAt(x, y)
			buf.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	buf.Write(make([]byte, maskStride*h))
	return buf.Bytes()
}
