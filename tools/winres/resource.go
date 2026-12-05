package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
)

// Resource types (winuser.h).
const (
	typeIcon      = 3
	typeGroupIcon = 14
	typeVersion   = 16
)

// languageEnUS is the language of every resource. Windows falls back to
// any language when the user's language is missing, so one is enough.
const languageEnUS = 0x0409

// machine is a COFF target with its relocation type for image-relative
// addresses (the resource data entries point to their data by RVA).
type machine struct {
	id    uint16
	reloc uint16
}

var machines = map[string]machine{
	"amd64": {id: 0x8664, reloc: 0x0003}, // IMAGE_REL_AMD64_ADDR32NB
	"arm64": {id: 0xAA64, reloc: 0x0002}, // IMAGE_REL_ARM64_ADDR32NB
	"386":   {id: 0x014C, reloc: 0x0007}, // IMAGE_REL_I386_DIR32NB
}

// iconImage is one image of an icon file.
type iconImage struct {
	width, height, colors byte
	planes, bitCount      uint16
	data                  []byte
}

// parseICO splits an icon file into its images.
func parseICO(data []byte) ([]iconImage, error) {
	if len(data) < 6 || binary.LittleEndian.Uint16(data[0:]) != 0 || binary.LittleEndian.Uint16(data[2:]) != 1 {
		return nil, errors.New("not an icon file")
	}
	n := int(binary.LittleEndian.Uint16(data[4:]))
	if n == 0 || len(data) < 6+16*n {
		return nil, errors.New("icon file without images")
	}
	images := make([]iconImage, n)
	for i := range images {
		e := data[6+16*i:]
		size := int(binary.LittleEndian.Uint32(e[8:]))
		offset := int(binary.LittleEndian.Uint32(e[12:]))
		if offset < 6+16*n || size <= 0 || offset > len(data) || size > len(data)-offset {
			return nil, fmt.Errorf("image %d lies outside of the file", i+1)
		}
		images[i] = iconImage{
			width: e[0], height: e[1], colors: e[2],
			planes: binary.LittleEndian.Uint16(e[4:]), bitCount: binary.LittleEndian.Uint16(e[6:]),
			data: data[offset : offset+size],
		}
	}
	return images, nil
}

// resource is one entry of the resource tree.
type resource struct {
	typ, id uint16
	data    []byte
}

// resources collects resources and writes them as COFF object.
type resources struct{ list []resource }

func (r *resources) add(typ, id uint16, data []byte) {
	r.list = append(r.list, resource{typ: typ, id: id, data: data})
}

// addIcon adds the images as RT_ICON resources 1..n and the icon group
// that refers to them as RT_GROUP_ICON resource id. Explorer shows the
// group with the lowest id as program icon.
func (r *resources) addIcon(id uint16, images []iconImage) {
	var group bytes.Buffer
	le := binary.LittleEndian
	_ = binary.Write(&group, le, [3]uint16{0, 1, uint16(len(images))}) //nolint:gosec // G115: icon files hold at most 65535 images
	for i, img := range images {
		r.add(typeIcon, uint16(i+1), img.data) //nolint:gosec // G115: see above
		group.Write([]byte{img.width, img.height, img.colors, 0})
		_ = binary.Write(&group, le, [2]uint16{img.planes, img.bitCount})
		_ = binary.Write(&group, le, uint32(len(img.data))) //nolint:gosec // G115: icon images are far below 4 GiB
		_ = binary.Write(&group, le, uint16(i+1))           //nolint:gosec // G115: see above
	}
	r.add(typeGroupIcon, id, group.Bytes())
}

// object returns a COFF object file with a single .rsrc section that holds
// the resource directory tree (type, id, language) followed by the data.
// The data entries carry the offset of their data within the section; a
// relocation per entry lets the linker turn it into an address of the
// image.
func (r *resources) object(m machine) ([]byte, error) {
	list := append([]resource(nil), r.list...)
	sort.Slice(list, func(i, j int) bool {
		if list[i].typ != list[j].typ {
			return list[i].typ < list[j].typ
		}
		return list[i].id < list[j].id
	})
	var types []uint16
	byType := map[uint16][]resource{}
	for _, res := range list {
		if len(byType[res.typ]) == 0 {
			types = append(types, res.typ)
		}
		byType[res.typ] = append(byType[res.typ], res)
	}

	// Sizes of the tree: a directory has a 16 byte header and 8 bytes per
	// entry, a data entry 16 bytes.
	const dirHeader, dirEntry, dataEntry = 16, 8, 16
	rootSize := dirHeader + dirEntry*len(types)
	idDirs := 0
	for _, t := range types {
		idDirs += dirHeader + dirEntry*len(byType[t])
	}
	langDirs := len(list) * (dirHeader + dirEntry)
	entriesStart := rootSize + idDirs + langDirs
	dataStart := align(entriesStart+dataEntry*len(list), 8)

	var sec bytes.Buffer
	le := binary.LittleEndian
	writeDir := func(n int) {
		_ = binary.Write(&sec, le, [2]uint32{0, 0})
		_ = binary.Write(&sec, le, [4]uint16{0, 0, 0, uint16(n)}) //nolint:gosec // G115: a few resources
	}
	writeEntry := func(id uint16, offset int, subdir bool) {
		v := uint32(offset) //nolint:gosec // G115: the section is small
		if subdir {
			v |= 0x80000000
		}
		_ = binary.Write(&sec, le, [2]uint32{uint32(id), v})
	}

	// Root: one entry per type.
	writeDir(len(types))
	next := rootSize
	for _, t := range types {
		writeEntry(t, next, true)
		next += dirHeader + dirEntry*len(byType[t])
	}
	// Second level: one entry per id of a type, pointing to its language
	// directory.
	lang := rootSize + idDirs
	for _, t := range types {
		writeDir(len(byType[t]))
		for _, res := range byType[t] {
			writeEntry(res.id, lang, true)
			lang += dirHeader + dirEntry
		}
	}
	// Third level: one language per resource, pointing to its data entry.
	for i := range list {
		writeDir(1)
		writeEntry(languageEnUS, entriesStart+dataEntry*i, false)
	}
	// Data entries and data.
	var relocs []uint32
	offset := dataStart
	for _, res := range list {
		relocs = append(relocs, uint32(sec.Len()))                                         //nolint:gosec // G115: the section is small
		_ = binary.Write(&sec, le, [4]uint32{uint32(offset), uint32(len(res.data)), 0, 0}) //nolint:gosec // G115: see above
		offset = align(offset+len(res.data), 8)
	}
	for _, res := range list {
		sec.Write(make([]byte, align(sec.Len(), 8)-sec.Len()))
		sec.Write(res.data)
	}
	sec.Write(make([]byte, align(sec.Len(), 8)-sec.Len()))
	if sec.Len() > 0x7FFFFFFF || len(relocs) > 0xFFFF {
		return nil, errors.New("resources too large")
	}

	// File header, section header, section data, relocations, symbol table
	// with the section symbol the relocations refer to, string table.
	const fileHeader, sectionHeader, relocSize = 20, 40, 10
	rawStart := fileHeader + sectionHeader
	relocStart := rawStart + sec.Len()
	symStart := relocStart + relocSize*len(relocs)

	var obj bytes.Buffer
	_ = binary.Write(&obj, le, struct {
		Machine              uint16
		NumberOfSections     uint16
		TimeDateStamp        uint32
		PointerToSymbolTable uint32
		NumberOfSymbols      uint32
		SizeOfOptionalHeader uint16
		Characteristics      uint16
	}{m.id, 1, 0, uint32(symStart), 1, 0, 0}) //nolint:gosec // G115: checked above
	_ = binary.Write(&obj, le, struct {
		Name                 [8]byte
		VirtualSize          uint32
		VirtualAddress       uint32
		SizeOfRawData        uint32
		PointerToRawData     uint32
		PointerToRelocations uint32
		PointerToLinenumbers uint32
		NumberOfRelocations  uint16
		NumberOfLinenumbers  uint16
		Characteristics      uint32
	}{
		Name: [8]byte{'.', 'r', 's', 'r', 'c'}, SizeOfRawData: uint32(sec.Len()), //nolint:gosec // G115: checked above
		PointerToRawData: uint32(rawStart), PointerToRelocations: uint32(relocStart), //nolint:gosec // G115: checked above
		NumberOfRelocations: uint16(len(relocs)), //nolint:gosec // G115: checked above
		// IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ
		Characteristics: 0x00000040 | 0x40000000,
	})
	obj.Write(sec.Bytes())
	for _, at := range relocs {
		_ = binary.Write(&obj, le, at)
		_ = binary.Write(&obj, le, uint32(0)) // symbol index of .rsrc
		_ = binary.Write(&obj, le, m.reloc)
	}
	_ = binary.Write(&obj, le, struct {
		Name               [8]byte
		Value              uint32
		SectionNumber      int16
		Type               uint16
		StorageClass       uint8
		NumberOfAuxSymbols uint8
	}{Name: [8]byte{'.', 'r', 's', 'r', 'c'}, SectionNumber: 1, StorageClass: 3}) // IMAGE_SYM_CLASS_STATIC
	_ = binary.Write(&obj, le, uint32(4)) // empty string table
	return obj.Bytes(), nil
}

func align(n, to int) int { return (n + to - 1) / to * to }
