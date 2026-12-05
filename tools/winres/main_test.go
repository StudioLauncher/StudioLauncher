package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"testing"
)

// testICO builds an icon file with two images whose data is recognisable.
func testICO() []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	_ = binary.Write(&b, le, [3]uint16{0, 1, 2})
	imgs := [][]byte{bytes.Repeat([]byte{0xA1}, 40), bytes.Repeat([]byte{0xB2}, 13)}
	offset := 6 + 16*len(imgs)
	for i, img := range imgs {
		b.Write([]byte{byte(16 * (i + 1)), byte(16 * (i + 1)), 0, 0})
		_ = binary.Write(&b, le, [2]uint16{1, 32})
		_ = binary.Write(&b, le, [2]uint32{uint32(len(img)), uint32(offset)})
		offset += len(img)
	}
	for _, img := range imgs {
		b.Write(img)
	}
	return b.Bytes()
}

// readTree walks the resource directory of a .rsrc section and returns the
// data of every resource by type and id. The data entries hold section
// offsets, as the linker has not relocated them yet.
func readTree(t *testing.T, sec []byte) map[[2]uint32][]byte {
	t.Helper()
	le := binary.LittleEndian
	entries := func(off uint32) [][2]uint32 {
		n := uint32(le.Uint16(sec[off+12:])) + uint32(le.Uint16(sec[off+14:]))
		var out [][2]uint32
		for k := range n {
			e := sec[off+16+8*k:]
			out = append(out, [2]uint32{le.Uint32(e), le.Uint32(e[4:])})
		}
		return out
	}
	got := map[[2]uint32][]byte{}
	for _, typ := range entries(0) {
		for _, id := range entries(typ[1] &^ 0x80000000) {
			langs := entries(id[1] &^ 0x80000000)
			if len(langs) != 1 || langs[0][0] != languageEnUS || langs[0][1]&0x80000000 != 0 {
				t.Fatalf("resource %d/%d: unexpected language level %v", typ[0], id[0], langs)
			}
			de := sec[langs[0][1]:]
			off, size := le.Uint32(de), le.Uint32(de[4:])
			if off%8 != 0 {
				t.Errorf("resource %d/%d data is not aligned: %d", typ[0], id[0], off)
			}
			got[[2]uint32{typ[0], id[0]}] = sec[off : off+size]
		}
	}
	return got
}

func TestObject(t *testing.T) {
	images, err := parseICO(testICO())
	if err != nil {
		t.Fatal(err)
	}
	var res resources
	res.addIcon(1, images)
	res.add(typeVersion, 1, versionInfo("1.2.3"))
	obj, err := res.object(machines["amd64"])
	if err != nil {
		t.Fatal(err)
	}
	f, err := pe.NewFile(bytes.NewReader(obj))
	if err != nil {
		t.Fatal(err)
	}
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || len(f.Sections) != 1 || f.Sections[0].Name != ".rsrc" {
		t.Fatalf("unexpected object: machine %#x, sections %v", f.Machine, f.Sections)
	}
	if len(f.Symbols) != 1 || f.Symbols[0].Name != ".rsrc" || f.Symbols[0].SectionNumber != 1 {
		t.Errorf("unexpected symbols %+v", f.Symbols)
	}
	sec, err := f.Sections[0].Data()
	if err != nil {
		t.Fatal(err)
	}
	// One relocation per resource: two images, the group, the version.
	relocs := f.Sections[0].Relocs
	if len(relocs) != 4 {
		t.Fatalf("%d relocations, want 4", len(relocs))
	}
	for _, r := range relocs {
		if r.Type != 0x0003 || r.SymbolTableIndex != 0 {
			t.Errorf("unexpected relocation %+v", r)
		}
	}

	tree := readTree(t, sec)
	if len(tree) != 4 {
		t.Fatalf("resources %v", tree)
	}
	if !bytes.Equal(tree[[2]uint32{typeIcon, 1}], images[0].data) || !bytes.Equal(tree[[2]uint32{typeIcon, 2}], images[1].data) {
		t.Error("icon images differ from the icon file")
	}
	group := tree[[2]uint32{typeGroupIcon, 1}]
	if len(group) != 6+14*2 || binary.LittleEndian.Uint16(group[4:]) != 2 {
		t.Fatalf("group = %x", group)
	}
	second := group[6+14:]
	if second[0] != 32 || binary.LittleEndian.Uint32(second[8:]) != 13 || binary.LittleEndian.Uint16(second[12:]) != 2 {
		t.Errorf("second group entry = %x", second)
	}
	version := tree[[2]uint32{typeVersion, 1}]
	if int(binary.LittleEndian.Uint16(version)) != len(version) || !bytes.Contains(version, utf16z("StudioLauncher")) {
		t.Errorf("version resource %x", version)
	}
}

func TestVersionInfo(t *testing.T) {
	v := versionInfo("2.10.3-beta.1")
	// The fixed part follows the key "VS_VERSION_INFO" (16 characters with
	// terminator) after the 6 byte header and 2 bytes of padding.
	fixed := v[6+32+2:]
	le := binary.LittleEndian
	if le.Uint32(fixed) != 0xFEEF04BD {
		t.Fatalf("signature missing: %x", v[:48])
	}
	if ms, ls := le.Uint32(fixed[8:]), le.Uint32(fixed[12:]); ms != 2<<16|10 || ls != 3<<16 {
		t.Errorf("file version %#x %#x", ms, ls)
	}
	if flags := le.Uint32(fixed[28:]); flags != 0x2 {
		t.Errorf("flags %#x, want pre-release", flags)
	}
	if !bytes.Contains(v, utf16z("2.10.3-beta.1")) {
		t.Error("version text missing")
	}
}

func TestVersionNumbers(t *testing.T) {
	for in, want := range map[string][4]uint32{
		"1.2.3":            {1, 2, 3, 0},
		"v0.4.0-rc.1":      {0, 4, 0, 0},
		"0.0.0-dev":        {0, 0, 0, 0},
		"3.1.0+build.7":    {3, 1, 0, 0},
		"garbage":          {0, 0, 0, 0},
		"1.2.70000":        {1, 2, 0, 0},
		"12.4.5-dev.3+abc": {12, 4, 5, 0},
	} {
		if got := versionNumbers(in); got != want {
			t.Errorf("versionNumbers(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseICOErrors(t *testing.T) {
	ico := testICO()
	for name, data := range map[string][]byte{
		"empty":     nil,
		"cursor":    append([]byte{0, 0, 2, 0}, ico[4:]...),
		"truncated": ico[:len(ico)-5],
	} {
		if _, err := parseICO(data); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
