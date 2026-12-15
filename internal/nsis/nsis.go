// Package nsis reads the files an NSIS installer would install into its
// installation directory, without running it.
//
// Some OBS plugins are only published as Windows installers built with NSIS
// (Nullsoft Scriptable Install System). Running such an installer would
// write into a system-wide OBS installation, change the registry and
// possibly system folders. StudioLauncher instead takes the plugin files out
// of the installer and puts them into its own plugin store.
//
// An NSIS installer is a small program followed by the data: a header with
// the compiled install script ("entries") and a string table, followed by
// the files. The package evaluates the parts of the script that decide where
// files go:
//
//   - SetOutPath (EW_CREATEDIR with the "update $OUTDIR" flag),
//   - File (EW_EXTRACTFILE),
//   - StrCpy into variables (EW_ASSIGNVAR), which File /r uses for
//     sub-folders.
//
// The script is read from top to bottom without following jumps or
// function calls. Files whose destination is not below $INSTDIR, or whose
// destination depends on anything but $INSTDIR, $OUTDIR and variables set
// from them, are ignored; installers use those for their own helpers
// ($PLUGINSDIR) and for system folders. One exception: installers that
// write into the plugin folder OBS reads from ProgramData or AppData
// (<shell folder>\obs-studio\plugins) are read as if that folder were
// the installation directory, which yields the plugin folder layout
// <plugin>/bin/64bit.
//
// Supported are NSIS 3 installers (ANSI and Unicode, 32 and 64 bit) in the
// default non-solid mode with zlib (deflate) compression or without
// compression. The 64-bit builds of NSIS store the offsets in the header
// as 64-bit values; they are recognised by their PE32+ stub.
// Solid archives and the LZMA and bzip2 compressors are reported as
// ErrUnsupported. Integrity is not checked here: callers verify the SHA-256
// of the whole installer before reading it.
package nsis

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// ErrNotNSIS is returned for files that are no NSIS installer.
var ErrNotNSIS = errors.New("not an NSIS installer")

// ErrUnsupported is returned for NSIS installers in a format this package
// does not read.
var ErrUnsupported = errors.New("unsupported NSIS installer format")

// Limits protect against damaged or hostile files.
const (
	maxHeaderSize = 64 << 20
	maxFileSize   = 1 << 30
	maxTotalSize  = 4 << 30
	maxFiles      = 100000
)

// First header (struct firstheader in NSIS' fileform.h).
const (
	firstHeaderSize  = 28
	firstHeaderMagic = 0xDEADBEEF
	// The first header starts at a multiple of 512 bytes.
	firstHeaderAlign = 512
)

var signature = []byte("NullsoftInst")

// Opcodes of the entries used here (enum in fileform.h of NSIS 3).
const (
	opCreateDir   = 11
	opExtractFile = 20
	opAssignVar   = 25
	entrySize     = 28 // opcode and six parameters
)

// Indices of built-in variables.
const (
	varInstDir = 21
	varOutDir  = 22
)

// Special codes in NSIS 3 strings: a language string, a shell folder, a
// variable, or the next character taken literally.
const (
	codeLang  = 1
	codeShell = 2
	codeVar   = 3
	codeSkip  = 4
)

// unknown marks parts of a destination that cannot be evaluated.
const unknown = "\x00"

// File is a file the installer puts below its installation directory.
type File struct {
	// Path is relative to the installation directory and uses forward
	// slashes, for example "obs-plugins/64bit/plugin.dll".
	Path   string
	offset int64
}

// Installer is an opened NSIS installer.
type Installer struct {
	f         *os.File
	dataStart int64
	dataEnd   int64
	// Files lists the files below the installation directory in script
	// order. A path appears once; the last File command for it wins.
	Files []File
}

// Open reads the header of the installer at name.
func Open(name string) (*Installer, error) {
	f, err := os.Open(name) //nolint:gosec // G703: the caller names the installer to read
	if err != nil {
		return nil, err
	}
	in, err := open(f)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return in, nil
}

// Close closes the installer file.
func (in *Installer) Close() error { return in.f.Close() }

func open(f *os.File) (*Installer, error) {
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	pos, archiveLen, headerLen, err := findFirstHeader(f, fi.Size())
	if err != nil {
		return nil, err
	}
	start := pos + firstHeaderSize
	end := start + archiveLen - firstHeaderSize
	if end > fi.Size() {
		return nil, fmt.Errorf("%w: truncated", ErrNotNSIS)
	}
	// Non-solid installers start with the header as an ordinary data
	// block (length, highest bit set when compressed). A solid installer
	// compresses everything as one stream instead.
	var lenBuf [4]byte
	if _, err := f.ReadAt(lenBuf[:], start); err != nil {
		return nil, err
	}
	n := int64(binary.LittleEndian.Uint32(lenBuf[:]) & 0x7fffffff)
	if n <= 0 || start+4+n > end || n > maxHeaderSize {
		return nil, fmt.Errorf("%w: solid archive", ErrUnsupported)
	}
	in := &Installer{f: f, dataStart: start, dataEnd: end}
	wide, _ := isPE64(f)
	header, err := in.block(0, headerLen)
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if int64(len(header)) != headerLen {
		return nil, fmt.Errorf("%w: header has %d bytes instead of %d", ErrUnsupported, len(header), headerLen)
	}
	// File data offsets count from the first block after the header.
	in.dataStart = start + 4 + n
	files, err := parseHeader(header, wide)
	if err != nil {
		return nil, err
	}
	in.Files = files
	return in, nil
}

// isPE64 reports whether the installer stub is a PE32+ (64-bit) program,
// built by a 64-bit NSIS. Files without readable PE header are treated as
// 32-bit installers.
func isPE64(f io.ReaderAt) (bool, error) {
	var dos [64]byte
	if _, err := f.ReadAt(dos[:], 0); err != nil || dos[0] != 'M' || dos[1] != 'Z' {
		return false, nil
	}
	peOff := int64(binary.LittleEndian.Uint32(dos[0x3c:]))
	var pe [26]byte // signature, file header, optional header magic
	if _, err := f.ReadAt(pe[:], peOff); err != nil || !bytes.Equal(pe[:4], []byte("PE\x00\x00")) {
		return false, nil
	}
	return binary.LittleEndian.Uint16(pe[24:]) == 0x20b, nil
}

// findFirstHeader locates the first header and returns its position, the
// length of the archive and of the uncompressed header.
func findFirstHeader(f io.ReaderAt, size int64) (pos, archiveLen, headerLen int64, err error) {
	buf := make([]byte, firstHeaderSize)
	for pos = 0; pos+firstHeaderSize <= size; pos += firstHeaderAlign {
		if _, err := f.ReadAt(buf, pos); err != nil {
			return 0, 0, 0, err
		}
		if binary.LittleEndian.Uint32(buf[4:]) != firstHeaderMagic || !bytes.Equal(buf[8:20], signature) {
			continue
		}
		headerLen = int64(binary.LittleEndian.Uint32(buf[20:]))
		archiveLen = int64(binary.LittleEndian.Uint32(buf[24:]))
		if headerLen <= 0 || headerLen > maxHeaderSize || archiveLen < firstHeaderSize {
			return 0, 0, 0, fmt.Errorf("%w: invalid first header", ErrNotNSIS)
		}
		return pos, archiveLen, headerLen, nil
	}
	return 0, 0, 0, ErrNotNSIS
}

// block reads the data block at offset (relative to dataStart) and returns
// its content, at most limit bytes.
func (in *Installer) block(offset, limit int64) ([]byte, error) {
	var buf bytes.Buffer
	if err := in.copyBlock(&buf, offset, limit); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// copyBlock writes the content of the data block at offset to w.
func (in *Installer) copyBlock(w io.Writer, offset, limit int64) error {
	pos := in.dataStart + offset
	var lenBuf [4]byte
	if pos < in.dataStart || pos+4 > in.dataEnd {
		return fmt.Errorf("%w: data offset %d out of range", ErrUnsupported, offset)
	}
	if _, err := in.f.ReadAt(lenBuf[:], pos); err != nil {
		return err
	}
	raw := binary.LittleEndian.Uint32(lenBuf[:])
	compressed := raw&0x80000000 != 0
	n := int64(raw & 0x7fffffff)
	if pos+4+n > in.dataEnd {
		return fmt.Errorf("%w: data block exceeds the archive", ErrUnsupported)
	}
	src := io.NewSectionReader(in.f, pos+4, n)
	var r io.Reader = src
	if compressed {
		fr := flate.NewReader(src)
		defer fr.Close()
		r = fr
	}
	copied, err := io.Copy(w, io.LimitReader(r, limit+1))
	if err != nil {
		// LZMA streams start with their properties, usually 0x5d. Only
		// a failed deflate stream is reported as LZMA, because 0x5d is
		// also a valid first byte of deflate data.
		var first [1]byte
		if _, rerr := src.ReadAt(first[:], 0); rerr == nil && compressed && first[0] == 0x5d {
			return fmt.Errorf("%w: LZMA compression", ErrUnsupported)
		}
		return fmt.Errorf("%w: decompress: %w", ErrUnsupported, err)
	}
	if copied > limit {
		return fmt.Errorf("%w: block larger than %d bytes", ErrUnsupported, limit)
	}
	return nil
}

// header is the parsed install script.
type header struct {
	data    []byte
	strings []byte
	unicode bool
	vars    map[int]string
}

// parseHeader reads the destinations of the files from the header. wide
// selects the layout of 64-bit installers.
func parseHeader(h []byte, wide bool) ([]File, error) {
	// flags, then eight blocks (offset, count): pages, sections, entries,
	// strings, language tables, colours, font, data. The offset is a
	// pointer-sized value; 64-bit installers pack offset and count into
	// 12 bytes.
	stride := 8
	if wide {
		stride = 12
	}
	if len(h) < 4+8*stride {
		return nil, fmt.Errorf("%w: header too short", ErrUnsupported)
	}
	block := func(i int) (off, num int) {
		b := h[4+stride*i:]
		if wide {
			if binary.LittleEndian.Uint32(b[4:]) != 0 {
				return -1, 0
			}
			return int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[8:]))
		}
		return int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	}
	entriesOff, entriesNum := block(2)
	stringsOff, _ := block(3)
	langOff, _ := block(4)
	if entriesOff <= 0 || entriesNum <= 0 || entriesOff+entriesNum*entrySize > len(h) ||
		stringsOff <= 0 || stringsOff >= len(h) || langOff <= stringsOff || langOff > len(h) {
		return nil, fmt.Errorf("%w: invalid header layout", ErrUnsupported)
	}
	hd := &header{data: h, strings: h[stringsOff:langOff], vars: map[int]string{varInstDir: "$INSTDIR"}}
	// The string table starts with an empty string: one zero byte in
	// ANSI installers, two in Unicode installers.
	hd.unicode = len(hd.strings) >= 2 && hd.strings[0] == 0 && hd.strings[1] == 0

	outDir := ""
	index := map[string]int{}
	var files []File
	for i := 0; i < entriesNum; i++ {
		e := h[entriesOff+i*entrySize:]
		op := int32(binary.LittleEndian.Uint32(e))
		parm := func(k int) int32 { return int32(binary.LittleEndian.Uint32(e[4+4*k:])) }
		switch op {
		case opAssignVar:
			v := int(parm(0))
			s, err := hd.str(parm(1))
			if err != nil {
				return nil, err
			}
			if parm(2) != 0 || parm(3) != 0 {
				// A part of a string; not needed for destinations.
				s = unknown
			}
			hd.vars[v] = s
		case opCreateDir:
			if parm(1) == 0 {
				continue // CreateDirectory without SetOutPath
			}
			s, err := hd.str(parm(0))
			if err != nil {
				return nil, err
			}
			outDir = s
			hd.vars[varOutDir] = s
		case opExtractFile:
			name, err := hd.str(parm(1))
			if err != nil {
				return nil, err
			}
			dest := name
			if !strings.HasPrefix(name, "$") && !strings.Contains(name, unknown) {
				dest = outDir + `\` + name
			}
			rel, ok := relativePath(dest)
			if !ok {
				continue
			}
			f := File{Path: rel, offset: int64(parm(2))}
			if j, seen := index[strings.ToLower(rel)]; seen {
				files[j] = f
				continue
			}
			if len(files) >= maxFiles {
				return nil, fmt.Errorf("%w: too many files", ErrUnsupported)
			}
			index[strings.ToLower(rel)] = len(files)
			files = append(files, f)
		}
	}
	return files, nil
}

// pluginsFolder follows the shell folder (ProgramData, AppData) in the
// destinations of installers that write into the plugin folder of OBS.
const pluginsFolder = `\obs-studio\plugins\`

// relativePath turns an evaluated destination into a path relative to
// $INSTDIR, or to the plugin folder of OBS, or reports false if it is
// outside or not fully known.
func relativePath(dest string) (string, bool) {
	rest, ok := strings.CutPrefix(dest, `$INSTDIR\`)
	if !ok {
		after, isShell := strings.CutPrefix(dest, unknown)
		if isShell && len(after) > len(pluginsFolder) && strings.EqualFold(after[:len(pluginsFolder)], pluginsFolder) {
			rest, ok = after[len(pluginsFolder):], true
		}
	}
	if !ok || strings.Contains(rest, unknown) || strings.Contains(rest, "$") {
		return "", false
	}
	var parts []string
	for _, p := range strings.Split(strings.ReplaceAll(rest, "/", `\`), `\`) {
		switch p {
		case "", ".":
			continue
		case "..":
			return "", false
		}
		if strings.ContainsAny(p, `:*?"<>|`) {
			return "", false
		}
		parts = append(parts, p)
	}
	if len(parts) == 0 {
		return "", false
	}
	return path.Join(parts...), true
}

// str evaluates the string at offset (bytes in ANSI, characters in Unicode
// installers). Variables other than the tracked ones, language strings
// and shell folders become unknown.
func (hd *header) str(offset int32) (string, error) {
	if offset < 0 {
		// Negative offsets refer to language strings.
		return unknown, nil
	}
	var b strings.Builder
	if hd.unicode {
		pos := int(offset) * 2
		var units []uint16
		flush := func() {
			b.WriteString(string(utf16.Decode(units)))
			units = units[:0]
		}
		for {
			if pos+2 > len(hd.strings) {
				return "", fmt.Errorf("%w: string outside the table", ErrUnsupported)
			}
			c := binary.LittleEndian.Uint16(hd.strings[pos:])
			pos += 2
			if c == 0 {
				flush()
				return b.String(), nil
			}
			if c > codeSkip {
				units = append(units, c)
				continue
			}
			if pos+2 > len(hd.strings) {
				return "", fmt.Errorf("%w: string outside the table", ErrUnsupported)
			}
			arg := binary.LittleEndian.Uint16(hd.strings[pos:])
			pos += 2
			if c == codeSkip {
				units = append(units, arg)
				continue
			}
			flush()
			// Like in ANSI strings, both bytes carry seven bits each.
			hd.special(&b, int(c), int(arg&0x7f)|int(arg>>8&0x7f)<<7)
		}
	}
	pos := int(offset)
	for {
		if pos >= len(hd.strings) {
			return "", fmt.Errorf("%w: string outside the table", ErrUnsupported)
		}
		c := hd.strings[pos]
		pos++
		if c == 0 {
			return b.String(), nil
		}
		if c > codeSkip {
			b.WriteByte(c)
			continue
		}
		if pos+2 > len(hd.strings) {
			return "", fmt.Errorf("%w: string outside the table", ErrUnsupported)
		}
		b0, b1 := hd.strings[pos], hd.strings[pos+1]
		pos += 2
		if c == codeSkip {
			b.WriteByte(b0)
			continue
		}
		hd.special(&b, int(c), int(b0&0x7f)|int(b1&0x7f)<<7)
	}
}

func (hd *header) special(b *strings.Builder, code, value int) {
	if code == codeVar {
		if v, ok := hd.vars[value]; ok {
			b.WriteString(v)
			return
		}
	}
	b.WriteString(unknown)
}

// Extract writes the files for which keep returns true below dest and
// returns how many were written. keep receives the relative path with
// forward slashes; nil keeps everything.
func (in *Installer) Extract(dest string, keep func(rel string) bool) (int, error) {
	var total int64
	count := 0
	for _, f := range in.Files {
		if keep != nil && !keep(f.Path) {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(f.Path))
		if rel, err := filepath.Rel(dest, target); err != nil || !filepath.IsLocal(rel) {
			return count, fmt.Errorf("unsafe path %q", f.Path)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return count, err
		}
		out, err := os.Create(target)
		if err != nil {
			return count, err
		}
		cw := &countingWriter{w: out}
		err = in.copyBlock(cw, f.offset, maxFileSize)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return count, fmt.Errorf("%s: %w", f.Path, err)
		}
		total += cw.n
		if total > maxTotalSize {
			return count, fmt.Errorf("%w: more than %d bytes", ErrUnsupported, int64(maxTotalSize))
		}
		count++
	}
	return count, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
