package nsis

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// builder writes a minimal ANSI NSIS 3 installer: a stub, the first
// header, the compressed header and the file data blocks. With wide set it
// writes the layout of a 64-bit NSIS (PE32+ stub, 12-byte header blocks).
type builder struct {
	strs    bytes.Buffer
	entries []byte
	data    bytes.Buffer
	wide    bool
}

func newBuilder() *builder {
	b := &builder{}
	b.strs.WriteByte(0) // empty string at offset 0
	return b
}

// str adds a string; "%INSTDIR%", "%OUTDIR%" and "%_OUTDIR%" become
// variable codes, "%PLUGINSDIR%" an untracked variable, "%APPDATA%" a shell
// folder.
func (b *builder) str(s string) int32 {
	off := int32(b.strs.Len())
	vars := map[string]int{"%INSTDIR%": 21, "%OUTDIR%": 22, "%_OUTDIR%": 31, "%PLUGINSDIR%": 26}
	for len(s) > 0 {
		if rest, ok := strings.CutPrefix(s, "%APPDATA%"); ok {
			b.strs.Write([]byte{codeShell, 0x9a, 0x9a})
			s = rest
			continue
		}
		matched := false
		for name, v := range vars {
			if strings.HasPrefix(s, name) {
				b.strs.Write([]byte{codeVar, byte(v&0x7f) | 0x80, byte(v>>7) | 0x80})
				s = s[len(name):]
				matched = true
				break
			}
		}
		if !matched {
			b.strs.WriteByte(s[0])
			s = s[1:]
		}
	}
	b.strs.WriteByte(0)
	return off
}

func (b *builder) entry(op int32, parms ...int32) {
	e := make([]byte, entrySize)
	binary.LittleEndian.PutUint32(e, uint32(op))
	for i, p := range parms {
		binary.LittleEndian.PutUint32(e[4+4*i:], uint32(p))
	}
	b.entries = append(b.entries, e...)
}

func compressedBlock(content []byte) []byte {
	var c bytes.Buffer
	w, _ := flate.NewWriter(&c, flate.BestCompression)
	_, _ = w.Write(content)
	_ = w.Close()
	out := make([]byte, 4, 4+c.Len())
	binary.LittleEndian.PutUint32(out, uint32(c.Len())|0x80000000)
	return append(out, c.Bytes()...)
}

func (b *builder) setOutPath(p string) { b.entry(opCreateDir, b.str(p), 1) }

func (b *builder) file(name string, content []byte, stored bool) {
	off := int32(b.data.Len())
	if stored {
		var l [4]byte
		binary.LittleEndian.PutUint32(l[:], uint32(len(content)))
		b.data.Write(l[:])
		b.data.Write(content)
	} else {
		b.data.Write(compressedBlock(content))
	}
	b.entry(opExtractFile, 0, b.str(name), off)
}

func (b *builder) write(t *testing.T) string {
	t.Helper()
	stride := 8
	if b.wide {
		stride = 12
	}
	fixed := 4 + 8*stride
	entriesOff := fixed
	stringsOff := entriesOff + len(b.entries)
	langOff := stringsOff + b.strs.Len()
	h := make([]byte, fixed)
	put := func(i, off, num int) {
		binary.LittleEndian.PutUint32(h[4+stride*i:], uint32(off))
		binary.LittleEndian.PutUint32(h[4+stride*i+stride-4:], uint32(num))
	}
	put(2, entriesOff, len(b.entries)/entrySize)
	put(3, stringsOff, 0)
	put(4, langOff, 1)
	h = append(h, b.entries...)
	h = append(h, b.strs.Bytes()...)
	h = append(h, make([]byte, 16)...) // language table

	headerBlock := compressedBlock(h)
	var out bytes.Buffer
	stub := append([]byte("MZ"), make([]byte, 1022)...) // 2 x 512 bytes
	if b.wide {
		binary.LittleEndian.PutUint32(stub[0x3c:], 0x80)
		copy(stub[0x80:], "PE\x00\x00")
		binary.LittleEndian.PutUint16(stub[0x80+4:], 0x8664) // machine
		binary.LittleEndian.PutUint16(stub[0x80+24:], 0x20b) // PE32+ magic
	}
	out.Write(stub)
	fh := make([]byte, firstHeaderSize)
	binary.LittleEndian.PutUint32(fh[4:], firstHeaderMagic)
	copy(fh[8:], signature)
	binary.LittleEndian.PutUint32(fh[20:], uint32(len(h)))
	binary.LittleEndian.PutUint32(fh[24:], uint32(firstHeaderSize+len(headerBlock)+b.data.Len()))
	out.Write(fh)
	out.Write(headerBlock)
	out.Write(b.data.Bytes())
	file := filepath.Join(t.TempDir(), "setup.exe")
	if err := os.WriteFile(file, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestExtract(t *testing.T) {
	b := newBuilder()
	b.file(`%PLUGINSDIR%\System.dll`, []byte("helper"), false)
	b.setOutPath(`%INSTDIR%\data\obs-plugins\demo`)
	b.file("de-DE.ini", []byte("[de]"), false)
	// File /r: StrCpy $_OUTDIR $OUTDIR, SetOutPath $_OUTDIR\locale.
	b.entry(opAssignVar, 31, b.str("%OUTDIR%"))
	b.setOutPath(`%_OUTDIR%\locale`)
	b.file("en-US.ini", []byte("[en]"), true)
	b.setOutPath(`C:\Windows\System32`)
	b.file("vcruntime140.dll", []byte("system"), false)
	b.setOutPath(`%INSTDIR%\obs-plugins\64bit`)
	b.file("demo.dll", bytes.Repeat([]byte("MZ"), 5000), false)
	b.file("demo.pdb", []byte("symbols"), false)
	b.file(`..\..\escape.dll`, []byte("bad"), false)
	file := b.write(t)

	in, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	var got []string
	for _, f := range in.Files {
		got = append(got, f.Path)
	}
	want := []string{
		"data/obs-plugins/demo/de-DE.ini",
		"data/obs-plugins/demo/locale/en-US.ini",
		"obs-plugins/64bit/demo.dll",
		"obs-plugins/64bit/demo.pdb",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("files %v, want %v", got, want)
	}
	dest := t.TempDir()
	n, err := in.Extract(dest, func(p string) bool { return !strings.HasSuffix(p, ".pdb") })
	if err != nil || n != 3 {
		t.Fatalf("extracted %d: %v", n, err)
	}
	data, _ := os.ReadFile(filepath.Join(dest, "obs-plugins", "64bit", "demo.dll"))
	if len(data) != 10000 {
		t.Errorf("dll has %d bytes", len(data))
	}
	data, _ = os.ReadFile(filepath.Join(dest, "data", "obs-plugins", "demo", "locale", "en-US.ini"))
	if string(data) != "[en]" {
		t.Errorf("stored file: %q", data)
	}
	if _, err := os.Stat(filepath.Join(dest, "obs-plugins", "64bit", "demo.pdb")); !os.IsNotExist(err) {
		t.Error("filtered file written")
	}
}

func TestNotNSIS(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x.exe")
	if err := os.WriteFile(file, bytes.Repeat([]byte("MZ"), 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(file); !errors.Is(err, ErrNotNSIS) {
		t.Errorf("got %v", err)
	}
}

func TestRelativePath(t *testing.T) {
	for in, want := range map[string]string{
		`$INSTDIR\a\b.dll`:      "a/b.dll",
		`$INSTDIR\a\.\b\\c.ini`: "a/b/c.ini",
		`$INSTDIR\..\x.dll`:     "",
		`$INSTDIR\a\C:x`:        "",
		`$INSTDIR`:              "",
		"$INSTDIR\\a" + unknown: "",
		`C:\x.dll`:              "",
	} {
		got, ok := relativePath(in)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q %v", in, got, ok)
		}
	}
}

// TestSample reads a real installer named in NSIS_SAMPLE, for example the
// SE.Live installer, and checks that a module and its data are found.
func TestSample(t *testing.T) {
	file := os.Getenv("NSIS_SAMPLE")
	if file == "" {
		t.Skip("NSIS_SAMPLE not set")
	}
	in, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	for _, f := range in.Files {
		t.Log(f.Path)
	}
	dest := t.TempDir()
	n, err := in.Extract(dest, func(p string) bool { return !strings.HasSuffix(p, ".pdb") })
	if err != nil || n == 0 {
		t.Fatalf("extracted %d: %v", n, err)
	}
	module := os.Getenv("NSIS_SAMPLE_MODULE")
	if module == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(dest, "obs-plugins", "64bit", module+".dll")) //nolint:gosec // G703: test input from the developer
	if err != nil || !bytes.HasPrefix(data, []byte("MZ")) {
		t.Errorf("module %s: %v", module, err)
	}
}

func TestExtract64Bit(t *testing.T) {
	b := newBuilder()
	b.wide = true
	b.setOutPath(`%INSTDIR%\obs-plugins\64bit`)
	b.file("demo.dll", []byte("MZ64"), false)
	in, err := Open(b.write(t))
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if len(in.Files) != 1 || in.Files[0].Path != "obs-plugins/64bit/demo.dll" {
		t.Fatalf("files = %+v", in.Files)
	}
	dir := t.TempDir()
	if n, err := in.Extract(dir, nil); err != nil || n != 1 {
		t.Fatalf("extract: %d, %v", n, err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "obs-plugins", "64bit", "demo.dll")); err != nil || string(data) != "MZ64" {
		t.Fatalf("content %q, %v", data, err)
	}
}

func TestExtractIntoOBSPluginFolder(t *testing.T) {
	// StrCpy $INSTDIR "$APPDATA\obs-studio\plugins\demo\bin\64bit",
	// SetOutPath $INSTDIR, File demo.dll; a file outside stays ignored.
	b := newBuilder()
	b.entry(opAssignVar, varInstDir, b.str(`%APPDATA%\obs-studio\plugins\demo\bin\64bit`))
	b.setOutPath(`%INSTDIR%`)
	b.file("demo.dll", []byte("MZ"), false)
	b.setOutPath(`%APPDATA%\elsewhere`)
	b.file("elsewhere.dll", []byte("MZ"), false)
	in, err := Open(b.write(t))
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if len(in.Files) != 1 || in.Files[0].Path != "demo/bin/64bit/demo.dll" {
		t.Fatalf("files = %+v", in.Files)
	}
}

func TestUnicodeStrings(t *testing.T) {
	// "$INSTDIR\x" and "<shell folder>\y" in a Unicode string table:
	// variable 21 is stored as 0x8095, both bytes with seven bits.
	units := []uint16{0, codeVar, 0x8095, '\\', 'x', 0, codeShell, 0x2323, '\\', 'y', 0}
	table := make([]byte, 2*len(units))
	for i, u := range units {
		binary.LittleEndian.PutUint16(table[2*i:], u)
	}
	hd := &header{strings: table, unicode: true, vars: map[int]string{varInstDir: "$INSTDIR"}}
	if s, err := hd.str(1); err != nil || s != `$INSTDIR\x` {
		t.Errorf("variable: %q, %v", s, err)
	}
	if s, err := hd.str(6); err != nil || s != unknown+`\y` {
		t.Errorf("shell folder: %q, %v", s, err)
	}
}
