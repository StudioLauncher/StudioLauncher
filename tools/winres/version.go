package main

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
)

// versionInfo returns the VS_VERSIONINFO resource for version. Windows
// shows its texts in the file properties and the description in Task
// Manager. The numeric version holds the first three numbers of version;
// pre-releases (a "-" suffix) carry the pre-release flag.
func versionInfo(version string) []byte {
	nums := versionNumbers(version)
	var flags uint32
	if strings.Contains(version, "-") {
		flags |= 0x2 // VS_FF_PRERELEASE
	}
	ms := nums[0]<<16 | nums[1]
	ls := nums[2]<<16 | nums[3]
	var fixed bytes.Buffer
	_ = binary.Write(&fixed, binary.LittleEndian, [13]uint32{
		0xFEEF04BD, // signature
		0x00010000, // structure version 1.0
		ms, ls,     // file version
		ms, ls, // product version
		0x3F,    // valid flags
		flags,   // flags
		0x40004, // VOS_NT_WINDOWS32
		0x1,     // VFT_APP
		0, 0, 0, // subtype, date
	})

	strs := []struct{ key, value string }{
		{"CompanyName", buildinfo.AppName + " contributors"},
		{"FileDescription", buildinfo.AppName},
		{"FileVersion", version},
		{"InternalName", "studiolauncher"},
		{"LegalCopyright", "LGPL-3.0-or-later"},
		{"OriginalFilename", buildinfo.AppName + ".exe"},
		{"ProductName", buildinfo.AppName},
		{"ProductVersion", version},
		{"Comments", buildinfo.RepoURL},
	}
	var texts [][]byte
	for _, s := range strs {
		v := utf16z(s.value)
		texts = append(texts, versionNode(s.key, 1, v, uint16(len(v)/2))) //nolint:gosec // G115: short texts
	}
	table := versionNode("040904B0", 1, nil, 0, texts...)
	stringInfo := versionNode("StringFileInfo", 1, nil, 0, table)
	translation := versionNode("Translation", 0, []byte{0x09, 0x04, 0xB0, 0x04}, 4)
	varInfo := versionNode("VarFileInfo", 1, nil, 0, translation)
	return versionNode("VS_VERSION_INFO", 0, fixed.Bytes(), uint16(fixed.Len()), stringInfo, varInfo) //nolint:gosec // G115: 52 bytes
}

// versionNode encodes one block of the version resource: length, value
// length, type (0 binary, 1 text), key, the value and the child blocks,
// each starting at a multiple of four bytes. valueLen counts bytes for
// binary values and characters for texts.
func versionNode(key string, typ uint16, value []byte, valueLen uint16, children ...[]byte) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	_ = binary.Write(&b, le, [3]uint16{0, valueLen, typ})
	b.Write(utf16z(key))
	pad4(&b)
	b.Write(value)
	for _, c := range children {
		pad4(&b)
		b.Write(c)
	}
	out := b.Bytes()
	le.PutUint16(out, uint16(len(out))) //nolint:gosec // G115: version resources are a few hundred bytes
	return out
}

func pad4(b *bytes.Buffer) { b.Write(make([]byte, align(b.Len(), 4)-b.Len())) }

// utf16z encodes s as UTF-16LE with a terminating zero.
func utf16z(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, 2*len(u)+2)
	for i, c := range u {
		binary.LittleEndian.PutUint16(out[2*i:], c)
	}
	return out
}

// versionNumbers returns the four numbers of the binary version: the
// leading "major.minor.patch" of version and 0. Missing or invalid parts
// are 0.
func versionNumbers(version string) [4]uint32 {
	var nums [4]uint32
	core, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), "-")
	core, _, _ = strings.Cut(core, "+")
	for i, part := range strings.SplitN(core, ".", 3) {
		n, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			break
		}
		nums[i] = uint32(n)
	}
	return nums
}
