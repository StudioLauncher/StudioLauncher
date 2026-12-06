package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// component is one section of the notices: a module or another part of
// the program with its license files.
type component struct {
	Title string
	URL   string
	Files []licenseFile
}

// licenseFile is a license file; Name is relative to the module folder.
type licenseFile struct {
	Name string
	Text string
}

// licenseExt are the extensions of license files; other files with a
// matching name (for example license.go) are source code.
var licenseExt = map[string]bool{"": true, ".txt": true, ".md": true, ".rst": true}

// isLicenseFile reports whether a file name is that of a license or notice
// file: LICENSE, LICENCE, COPYING, NOTICE, UNLICENSE, PATENTS or COPYRIGHT,
// optionally with a suffix (LICENSE-MIT, LICENSE_Inter) and extension.
func isLicenseFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	if !licenseExt[ext] {
		return false
	}
	base := strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
	for _, p := range []string{"license", "licence", "copying", "notice", "unlicense", "patents", "copyright"} {
		if base == p || strings.HasPrefix(base, p+"-") || strings.HasPrefix(base, p+"_") || strings.HasPrefix(base, p+".") {
			return true
		}
	}
	return false
}

// collect groups the non-standard packages by module and reads the license
// files of every module. The main module is left out.
func collect(pkgs []pkgInfo) ([]component, error) {
	type mod struct {
		path, version, dir string
		dirs               map[string]bool // folders searched without subfolders
		trees              map[string]bool // folders searched with subfolders
	}
	mods := map[string]*mod{}
	for _, p := range pkgs {
		if p.Standard || p.Module == nil || p.Module.Main {
			continue
		}
		m := mods[p.Module.Path]
		if m == nil {
			m = &mod{path: p.Module.Path, version: p.Module.Version, dir: p.Module.Dir, dirs: map[string]bool{}, trees: map[string]bool{}}
			mods[p.Module.Path] = m
		}
		if m.dir == "" {
			return nil, fmt.Errorf("module %s has no folder; run go mod download", p.Module.Path)
		}
		m.dirs[m.dir] = true
		m.dirs[p.Dir] = true
		for _, f := range p.EmbedFiles {
			m.dirs[filepath.Join(p.Dir, filepath.Dir(f))] = true
		}
		if len(p.CgoFiles) > 0 {
			m.trees[p.Dir] = true
		}
	}

	paths := make([]string, 0, len(mods))
	for p := range mods {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var comps []component
	for _, p := range paths {
		m := mods[p]
		found := map[string]string{}
		for d := range m.dirs {
			if err := readDir(m.dir, d, false, found); err != nil {
				return nil, err
			}
		}
		for d := range m.trees {
			if err := readDir(m.dir, d, true, found); err != nil {
				return nil, err
			}
		}
		if len(found) == 0 {
			return nil, fmt.Errorf("module %s %s: no license file found in %s", m.path, m.version, m.dir)
		}
		c := component{Title: strings.TrimSpace(m.path + " " + m.version), URL: moduleURL(m.path)}
		names := make([]string, 0, len(found))
		for n := range found {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			c.Files = append(c.Files, licenseFile{Name: n, Text: found[n]})
		}
		comps = append(comps, c)
	}
	return comps, nil
}

// readDir adds the license files in dir (and its subfolders when tree is
// set) to found, keyed by their path relative to root.
func readDir(root, dir string, tree bool, found map[string]string) error {
	add := func(p string) error {
		rel, err := filepath.Rel(root, p)
		if err != nil || strings.HasPrefix(rel, "..") {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if _, ok := found[rel]; ok {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		found[rel] = string(data)
		return nil
	}
	if !tree {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.Type().IsRegular() && isLicenseFile(e.Name()) {
				if err := add(filepath.Join(dir, e.Name())); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != dir && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.Type().IsRegular() && isLicenseFile(d.Name()) {
			return add(p)
		}
		return nil
	})
}

// moduleURL is the web address of a module where it can be derived from
// the module path.
func moduleURL(path string) string {
	switch {
	case strings.HasPrefix(path, "github.com/"):
		parts := strings.SplitN(path, "/", 4)
		if len(parts) >= 3 {
			return "https://" + strings.Join(parts[:3], "/")
		}
	case strings.HasPrefix(path, "golang.org/x/"):
		parts := strings.SplitN(path, "/", 4)
		if len(parts) >= 3 {
			return "https://cs.opensource.google/go/x/" + parts[2]
		}
	}
	return "https://pkg.go.dev/" + path
}

const rule = "================================================================================"

// render writes the notices: a header with the list of components, then
// the license files of each component.
func render(w io.Writer, platform string, comps []component) error {
	var b strings.Builder
	fmt.Fprintf(&b, "StudioLauncher – third-party notices (%s)\n\n", platform)
	b.WriteString("StudioLauncher is licensed under the GNU Lesser General Public License,\n" +
		"version 3 or later (LGPL-3.0-or-later). This build contains the following\n" +
		"third-party components, which are licensed under their own terms. Their\n" +
		"license texts and notices follow.\n\n")
	for _, c := range comps {
		fmt.Fprintf(&b, "  - %s\n", c.Title)
	}
	for _, c := range comps {
		fmt.Fprintf(&b, "\n%s\n%s\n", rule, c.Title)
		if c.URL != "" {
			fmt.Fprintf(&b, "%s\n", c.URL)
		}
		b.WriteString(rule + "\n")
		for _, f := range c.Files {
			text := strings.TrimRight(strings.ReplaceAll(f.Text, "\r\n", "\n"), "\n ")
			fmt.Fprintf(&b, "\n--- %s ---\n\n%s\n", f.Name, text)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
