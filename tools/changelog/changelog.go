package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Unreleased is the name of the section that collects changes until the
// next release.
const Unreleased = "Unreleased"

// heading matches a version section: "## [1.2.0]" or "## [1.2.0] - 2026-01-31".
var heading = regexp.MustCompile(`^##\s+\[([^\]]+)\]`)

// linkDef matches a link reference definition such as
// "[1.2.0]: https://...", which ends the last section.
var linkDef = regexp.MustCompile(`^\[[^\]]+\]:\s`)

// ErrNoSection is returned when the changelog has no section with entries
// for a version and no entries under Unreleased.
var ErrNoSection = errors.New("no changelog entries")

// Section returns the body of section name without leading and trailing
// blank lines, and whether the section exists.
func Section(text, name string) (string, bool) {
	lines := splitLines(text)
	start := -1
	for i, l := range lines {
		if m := heading.FindStringSubmatch(l); m != nil && m[1] == name {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return "", false
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") || linkDef.MatchString(lines[i]) {
			end = i
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines[start:end], "\n")), true
}

// Notes returns the release notes of version: its own section, or the
// section Unreleased when there is none (pre-releases, or a stable release
// whose section is created by Release afterwards).
func Notes(text, version string) (string, error) {
	if body, ok := Section(text, version); ok && body != "" {
		return body, nil
	}
	if body, ok := Section(text, Unreleased); ok && body != "" {
		return body, nil
	}
	return "", fmt.Errorf("%w for %s and no entries under %s", ErrNoSection, version, Unreleased)
}

// Release turns the entries under Unreleased into the section of version,
// dated date, and leaves an empty Unreleased section above it. It reports
// false and returns text unchanged when the version already has a section
// or Unreleased has no entries.
func Release(text, version, date string) (string, bool, error) {
	if _, ok := Section(text, version); ok {
		return text, false, nil
	}
	body, ok := Section(text, Unreleased)
	if !ok {
		return "", false, fmt.Errorf("the changelog has no section [%s]", Unreleased)
	}
	if body == "" {
		return text, false, nil
	}
	lines := splitLines(text)
	for i, l := range lines {
		if m := heading.FindStringSubmatch(l); m != nil && m[1] == Unreleased {
			out := append([]string{}, lines[:i+1]...)
			out = append(out, "", fmt.Sprintf("## [%s] - %s", version, date))
			out = append(out, lines[i+1:]...)
			return strings.Join(out, "\n"), true, nil
		}
	}
	return text, false, nil
}

func splitLines(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
