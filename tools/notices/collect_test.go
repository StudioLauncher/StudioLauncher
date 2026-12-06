package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsLicenseFile(t *testing.T) {
	yes := []string{"LICENSE", "LICENSE.txt", "LICENSE.md", "licence", "COPYING", "COPYING.txt", "NOTICE",
		"UNLICENSE", "PATENTS", "LICENSE-MIT", "LICENSE_Inter.txt", "LICENSE_DejaVu-Powerline.txt", "COPYRIGHT"}
	no := []string{"license.go", "license_test.go", "README.md", "LICENSES.json", "licenser.txt", "font.ttf"}
	for _, n := range yes {
		if !isLicenseFile(n) {
			t.Errorf("%s not recognised", n)
		}
	}
	for _, n := range no {
		if isLicenseFile(n) {
			t.Errorf("%s recognised as license file", n)
		}
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

type modInfo = struct {
	Path    string
	Version string
	Dir     string
	Main    bool
}

func TestCollect(t *testing.T) {
	root := t.TempDir()
	ui := filepath.Join(root, "ui")
	write(t, filepath.Join(ui, "LICENSE"), "BSD ui")
	write(t, filepath.Join(ui, "theme", "font", "LICENSE_Font.txt"), "OFL font")
	write(t, filepath.Join(ui, "theme", "font", "a.ttf"), "")
	write(t, filepath.Join(ui, "unused", "LICENSE"), "not linked")
	gl := filepath.Join(root, "gl")
	write(t, filepath.Join(gl, "LICENSE"), "BSD gl")
	write(t, filepath.Join(gl, "csrc", "LICENSE.md"), "zlib")
	write(t, filepath.Join(gl, "testdata", "LICENSE"), "test only")
	bare := filepath.Join(root, "bare")
	write(t, filepath.Join(bare, "x.go"), "package x")

	pkgs := []pkgInfo{
		{ImportPath: "fmt", Standard: true},
		{ImportPath: "example.com/app", Module: &modInfo{Path: "example.com/app", Main: true}},
		{ImportPath: "example.com/ui/theme", Dir: filepath.Join(ui, "theme"), EmbedFiles: []string{"font/a.ttf"},
			Module: &modInfo{Path: "example.com/ui", Version: "v1.0.0", Dir: ui}},
		{ImportPath: "github.com/o/gl", Dir: gl, CgoFiles: []string{"c.go"},
			Module: &modInfo{Path: "github.com/o/gl", Version: "v0.1.0", Dir: gl}},
	}
	comps, err := collect(pkgs)
	if err != nil {
		t.Fatal(err)
	}
	if len(comps) != 2 || comps[0].Title != "example.com/ui v1.0.0" || comps[1].Title != "github.com/o/gl v0.1.0" {
		t.Fatalf("components: %+v", comps)
	}
	names := func(c component) string {
		var n []string
		for _, f := range c.Files {
			n = append(n, f.Name)
		}
		return strings.Join(n, ",")
	}
	if got := names(comps[0]); got != "LICENSE,theme/font/LICENSE_Font.txt" {
		t.Errorf("ui files: %s", got)
	}
	if got := names(comps[1]); got != "LICENSE,csrc/LICENSE.md" {
		t.Errorf("gl files: %s", got)
	}
	if comps[1].URL != "https://github.com/o/gl" {
		t.Errorf("url: %s", comps[1].URL)
	}

	pkgs = append(pkgs, pkgInfo{ImportPath: "example.com/bare", Dir: bare, Module: &modInfo{Path: "example.com/bare", Version: "v1.0.0", Dir: bare}})
	if _, err := collect(pkgs); err == nil {
		t.Error("module without license accepted")
	}

	var b strings.Builder
	if err := render(&b, "linux/amd64", comps); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"(linux/amd64)", "  - example.com/ui v1.0.0\n", "--- theme/font/LICENSE_Font.txt ---\n\nOFL font\n"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("output lacks %q", want)
		}
	}
}
