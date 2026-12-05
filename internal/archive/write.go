package archive

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"io"
	"path/filepath"
	"strings"
)

// The writing side is used for exported profiles and full backups. They
// mostly contain two kinds of data: media, which is compressed already,
// and configuration files, scripts and (in backups) OBS program files,
// which compress well. Media are stored as they are, everything else is
// deflated.

// DeflateLevel is the compression level of Deflate entries. Measured on
// program libraries with Go's compress/flate, level 7 is about 2 % smaller
// than the default level 6 for 30 % more time, while level 9 gains less
// than 1 % more and takes five times as long. Writing to the target disk
// usually takes longer than compressing at level 7.
const DeflateLevel = 7

// sampleSize is the amount of a file that is test-compressed when its type
// is not known (see Method).
const sampleSize = 256 << 10

// storedTypes are file types that are compressed already. Deflating them
// costs time and gains nothing.
var storedTypes = map[string]bool{
	// video
	".mp4": true, ".m4v": true, ".mkv": true, ".mov": true, ".webm": true, ".flv": true, ".avi": true,
	".wmv": true, ".ts": true, ".mts": true, ".m2ts": true, ".mpg": true, ".mpeg": true, ".3gp": true,
	// images
	".png": true, ".apng": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".avif": true,
	".heic": true, ".heif": true, ".jxl": true,
	// audio
	".mp3": true, ".aac": true, ".m4a": true, ".ogg": true, ".oga": true, ".opus": true, ".flac": true, ".wma": true,
	// archives and compressed documents
	".zip": true, ".7z": true, ".rar": true, ".gz": true, ".tgz": true, ".xz": true, ".bz2": true, ".zst": true,
	".cab": true, ".woff": true, ".woff2": true, ".docx": true, ".xlsx": true, ".pptx": true,
}

// NewWriter returns a ZIP writer whose Deflate entries use DeflateLevel.
func NewWriter(w io.Writer) *zip.Writer {
	zw := zip.NewWriter(w)
	zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(out, DeflateLevel)
	})
	return zw
}

// Method returns the ZIP method for a file: Store for known compressed
// types, Deflate for small files, and for other files the result of a test:
// the first 256 KiB are compressed at the fastest level, and a file that
// shrinks by less than 5 % is stored. r may be nil for data that is
// compressed anyway (Deflate is returned).
func Method(name string, r io.ReaderAt, size int64) uint16 {
	if storedTypes[strings.ToLower(filepath.Ext(name))] {
		return zip.Store
	}
	if r == nil || size < 64<<10 {
		return zip.Deflate
	}
	sample := make([]byte, min(size, sampleSize))
	n, err := r.ReadAt(sample, 0)
	if n == 0 || (err != nil && err != io.EOF) {
		return zip.Deflate
	}
	if !compressible(sample[:n]) {
		return zip.Store
	}
	return zip.Deflate
}

// compressible reports whether data shrinks by at least 5 % at the
// fastest deflate level.
func compressible(data []byte) bool {
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.BestSpeed)
	if err != nil {
		return true
	}
	_, _ = w.Write(data)
	_ = w.Close()
	return buf.Len() < len(data)*95/100
}
