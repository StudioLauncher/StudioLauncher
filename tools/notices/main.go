// Command notices writes the license texts of the third-party code that is
// linked into the launcher, for the build workflow.
//
//	go run ./tools/notices -goos windows -tags softgl,obsplugin,notices \
//	    -extra "Mesa 3D=internal/softgl/payload/NOTICE.txt" \
//	    -out internal/legal/payload/THIRD_PARTY_NOTICES.txt
//
// The packages come from "go list -deps" for the given platform and build
// tags, so test dependencies and code of other platforms are left out. For
// every module the license files in the module folder are taken, those in
// the folders of the linked packages, of their embedded files (for example
// fonts) and, for packages with C code, in all folders below the package.
// The license of the Go standard library is added. A module without any
// license file is an error. Embedded payload files that do not exist yet
// (such as the output file) do not matter for the list of packages.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type extraFlag []string

func (e *extraFlag) String() string     { return strings.Join(*e, ",") }
func (e *extraFlag) Set(v string) error { *e = append(*e, v); return nil }

func main() {
	goos := flag.String("goos", "", "target operating system (default: the current one)")
	goarch := flag.String("goarch", "amd64", "target architecture")
	tags := flag.String("tags", "", "build tags of the build")
	pkg := flag.String("pkg", "./cmd/studiolauncher", "main package")
	out := flag.String("out", "", "output file (default: standard output)")
	var extras extraFlag
	flag.Var(&extras, "extra", "additional notice as TITLE=FILE; can be repeated")
	flag.Parse()

	pkgs, err := listPackages(*goos, *goarch, *tags, *pkg)
	if err != nil {
		fail(err)
	}
	std, err := stdLibrary()
	if err != nil {
		fail(err)
	}
	comps, err := collect(pkgs)
	if err != nil {
		fail(err)
	}
	comps = append([]component{std}, comps...)
	for _, e := range extras {
		title, file, ok := strings.Cut(e, "=")
		if !ok {
			fail(fmt.Errorf("-extra %q: expected TITLE=FILE", e))
		}
		data, err := os.ReadFile(file)
		if err != nil {
			fail(err)
		}
		comps = append(comps, component{Title: title, Files: []licenseFile{{Name: filepath.Base(file), Text: string(data)}}})
	}

	platform := *goos
	if platform == "" {
		platform = goEnv("GOOS")
	}
	var w io.Writer = os.Stdout
	if *out != "" {
		if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
			fail(err)
		}
		f, err := os.Create(*out)
		if err != nil {
			fail(err)
		}
		defer f.Close()
		w = f
	}
	if err := render(w, platform+"/"+*goarch, comps); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "notices:", err)
	os.Exit(1)
}

// pkgInfo is the part of the output of "go list -json" that is needed.
type pkgInfo struct {
	ImportPath string
	Dir        string
	Standard   bool
	EmbedFiles []string
	CgoFiles   []string
	Error      *struct{ Err string }
	Module     *struct {
		Path    string
		Version string
		Dir     string
		Main    bool
	}
}

func listPackages(goos, goarch, tags, pkg string) ([]pkgInfo, error) {
	// -e: the embedded payload files of the build (including the output
	// of this command) may not exist yet; such errors are ignored below.
	args := []string{"list", "-e", "-deps", "-json"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	args = append(args, pkg)
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOARCH="+goarch, "CGO_ENABLED=1")
	if goos != "" {
		cmd.Env = append(cmd.Env, "GOOS="+goos)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w\n%s", err, stderr.String())
	}
	var pkgs []pkgInfo
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkgInfo
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if p.Error != nil && !strings.Contains(p.Error.Err, "no matching files found") {
			return nil, fmt.Errorf("go list: %s: %s", p.ImportPath, p.Error.Err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

func goEnv(name string) string {
	out, err := exec.Command("go", "env", name).Output()
	if err != nil {
		fail(fmt.Errorf("go env %s: %w", name, err))
	}
	return strings.TrimSpace(string(out))
}

func stdLibrary() (component, error) {
	root := goEnv("GOROOT")
	data, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		return component{}, err
	}
	return component{
		Title: "Go standard library and runtime " + goEnv("GOVERSION"),
		URL:   "https://go.dev",
		Files: []licenseFile{{Name: "LICENSE", Text: string(data)}},
	}, nil
}
