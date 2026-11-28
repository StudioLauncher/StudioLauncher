package plugin

import (
	"bytes"
	"debug/elf"
	"debug/pe"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// moduleEntryPoint is the function every OBS module exports.
const moduleEntryPoint = "obs_module_load"

// IsModule reports whether the shared library at path is an OBS module,
// that is, whether it exports obs_module_load. Plugins ship helper
// libraries next to their module; this check tells them apart without
// relying on file names.
func IsModule(path string) bool {
	names, err := exportedSymbols(path)
	if err != nil {
		return false
	}
	for _, n := range names {
		if n == moduleEntryPoint {
			return true
		}
	}
	return false
}

func exportedSymbols(path string) ([]string, error) {
	f, err := os.Open(path) //nolint:gosec // G703: files in plugin folders the launcher scans on purpose
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var magic [4]byte
	if _, err := f.ReadAt(magic[:], 0); err != nil {
		return nil, err
	}
	switch {
	case bytes.Equal(magic[:], []byte(elf.ELFMAG)):
		ef, err := elf.NewFile(f)
		if err != nil {
			return nil, err
		}
		syms, err := ef.DynamicSymbols()
		if err != nil {
			return nil, err
		}
		var out []string
		for _, s := range syms {
			if s.Section != elf.SHN_UNDEF && elf.ST_TYPE(s.Info) == elf.STT_FUNC {
				out = append(out, s.Name)
			}
		}
		return out, nil
	case magic[0] == 'M' && magic[1] == 'Z':
		pf, err := pe.NewFile(f)
		if err != nil {
			return nil, err
		}
		return peExports(pf)
	}
	return nil, errors.New("not a shared library")
}

// peExports reads the names in the export directory of a PE file.
func peExports(f *pe.File) ([]string, error) {
	var dir pe.DataDirectory
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		if len(oh.DataDirectory) == 0 {
			return nil, nil
		}
		dir = oh.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_EXPORT]
	case *pe.OptionalHeader32:
		if len(oh.DataDirectory) == 0 {
			return nil, nil
		}
		dir = oh.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_EXPORT]
	default:
		return nil, errors.New("PE file without optional header")
	}
	if dir.VirtualAddress == 0 || dir.Size < 40 {
		return nil, nil
	}
	// read returns up to n bytes at rva, limited by the end of the section
	// that contains rva.
	read := func(rva, n uint32) []byte {
		for _, s := range f.Sections {
			end := s.VirtualAddress + min(s.VirtualSize, s.Size)
			if rva < s.VirtualAddress || rva >= end {
				continue
			}
			n = min(n, end-rva)
			buf := make([]byte, n)
			if _, err := s.ReadAt(buf, int64(rva-s.VirtualAddress)); err != nil {
				return nil
			}
			return buf
		}
		return nil
	}
	hdr := read(dir.VirtualAddress, 40)
	if len(hdr) < 40 {
		return nil, errors.New("export directory outside of sections")
	}
	count := binary.LittleEndian.Uint32(hdr[24:])
	namesRVA := binary.LittleEndian.Uint32(hdr[32:])
	if count > 1<<16 {
		return nil, errors.New("implausible export count")
	}
	table := read(namesRVA, 4*count)
	if uint32(len(table)) < 4*count {
		return nil, errors.New("export name table outside of sections")
	}
	out := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		name := read(binary.LittleEndian.Uint32(table[4*i:]), 256)
		if k := bytes.IndexByte(name, 0); k >= 0 {
			out = append(out, string(name[:k]))
		}
	}
	return out, nil
}

// ImportedLibraries returns the names of the libraries a Windows DLL
// imports. It is used to find helper DLLs that a plugin ships next to its
// module.
func ImportedLibraries(path string) ([]string, error) {
	f, err := pe.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.ImportedLibraries()
}

// FindModules returns the OBS modules below root (searched up to six
// levels deep) for platform as a map from module name to the path of the
// module binary. A module name found twice is reported once.
func FindModules(root, platform string) (map[string]string, error) {
	ext := BinaryExtension(platform)
	root = filepath.Clean(root)
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return err
			}
			return nil
		}
		if d.IsDir() {
			if rel, _ := filepath.Rel(root, p); strings.Count(rel, string(filepath.Separator)) >= 6 {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(p), ext) {
			return nil
		}
		if IsModule(p) {
			name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			if _, dup := out[name]; !dup {
				out[name] = p
			}
		}
		return nil
	})
	return out, err
}

// SortedModules returns the module names of a FindModules result in order.
func SortedModules(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
