// Command nextversion prints the next release version for the release
// workflow.
//
//	git tag --list 'v*' | go run ./tools/nextversion -type minor
//	git tag --list 'v*' | go run ./tools/nextversion -type prerelease -label rc -base minor
//
// The version is printed without the leading "v". Tags are read from
// standard input, one per line; tags that are not "v" followed by a strict
// semantic version are ignored.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func main() {
	typ := flag.String("type", "", "release type: major, minor, patch or prerelease")
	label := flag.String("label", "beta", "pre-release label (alpha, beta, rc)")
	base := flag.String("base", BumpMinor, "bump used to start a new pre-release series: major, minor or patch")
	flag.Parse()

	var tags []string
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		tags = append(tags, sc.Text())
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	v, err := Next(tags, *typ, *label, *base)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(v.String())
}
