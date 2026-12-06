// Command changelog reads and updates CHANGELOG.md for the release
// workflow.
//
//	go run ./tools/changelog notes -version 1.2.0
//	go run ./tools/changelog release -version 1.2.0 -date 2026-01-31
//
// notes prints the release notes of a version: the section of the version,
// or the section "Unreleased" when there is none. It fails when neither has
// entries.
//
// release turns the entries under "Unreleased" into the section of the
// version and starts a new, empty "Unreleased" section. It changes nothing
// when the version already has a section or there are no entries.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: changelog notes|release -version VERSION [-date YYYY-MM-DD] [-file CHANGELOG.md]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	version := fs.String("version", "", "version without the leading v")
	date := fs.String("date", time.Now().UTC().Format(time.DateOnly), "release date (release only)")
	file := fs.String("file", "CHANGELOG.md", "changelog file")
	_ = fs.Parse(os.Args[2:])
	if *version == "" {
		fmt.Fprintln(os.Stderr, "-version is required")
		os.Exit(2)
	}
	data, err := os.ReadFile(*file) //nolint:gosec // G703: file named by the maintainer or the release workflow
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch cmd {
	case "notes":
		notes, err := Notes(string(data), *version)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(notes)
	case "release":
		out, changed, err := Release(string(data), *version, *date)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if !changed {
			fmt.Fprintf(os.Stderr, "%s: nothing to move into a section [%s]\n", *file, *version)
			return
		}
		if err := os.WriteFile(*file, []byte(out), 0o644); err != nil { //nolint:gosec // G703: see above
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q; use notes or release\n", cmd)
		os.Exit(2)
	}
}
