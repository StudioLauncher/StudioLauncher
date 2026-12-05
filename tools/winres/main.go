// Command winres writes the Windows resources of the launcher executable,
// the program icon and the version information, as a COFF object file
// (.syso). The Go linker adds .syso files of a package directory to the
// executable, so no resource compiler is needed:
//
//	go run ./tools/winres -version 1.2.0
//	go build -ldflags "-H=windowsgui" ./cmd/studiolauncher
//
// The default output is cmd/studiolauncher/rsrc_windows_amd64.syso; the
// file name suffix limits it to Windows x64 builds. The file is generated
// by the build workflow and not committed.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/StudioLauncher/StudioLauncher/internal/buildinfo"
)

func main() {
	version := flag.String("version", buildinfo.Version, "version of the build, e.g. 1.2.0 or 1.3.0-beta.1")
	icon := flag.String("icon", filepath.Join("internal", "branding", "studiolauncher.ico"), "icon file (.ico)")
	arch := flag.String("arch", "amd64", "target architecture: amd64, arm64 or 386")
	out := flag.String("out", "", "output file (default cmd/studiolauncher/rsrc_windows_<arch>.syso)")
	flag.Parse()
	if *out == "" {
		*out = filepath.Join("cmd", "studiolauncher", "rsrc_windows_"+*arch+".syso")
	}
	if err := run(*icon, *version, *arch, *out); err != nil {
		fmt.Fprintln(os.Stderr, "winres:", err)
		os.Exit(1)
	}
}

func run(iconFile, version, arch, out string) error {
	machine, ok := machines[arch]
	if !ok {
		return fmt.Errorf("unsupported architecture %q", arch)
	}
	data, err := os.ReadFile(iconFile)
	if err != nil {
		return err
	}
	images, err := parseICO(data)
	if err != nil {
		return fmt.Errorf("%s: %w", iconFile, err)
	}
	var res resources
	res.addIcon(1, images)
	res.add(typeVersion, 1, versionInfo(version))
	obj, err := res.object(machine)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, obj, 0o644); err != nil { //nolint:gosec // G306: build output, not secret
		return err
	}
	fmt.Println("wrote", out)
	return nil
}
