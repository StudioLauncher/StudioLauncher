package main

import (
	"errors"
	"strings"
	"testing"
)

const sample = `# Changelog

Intro.

## [Unreleased]

### Added

- New thing.

## [1.1.0] - 2026-01-31

### Fixed

- Old bug.

[1.1.0]: https://example.com/compare
`

func TestNotes(t *testing.T) {
	cases := []struct{ version, want string }{
		{"1.1.0", "### Fixed\n\n- Old bug."},
		{"1.2.0", "### Added\n\n- New thing."},
		{"1.2.0-beta.1", "### Added\n\n- New thing."},
	}
	for _, tc := range cases {
		got, err := Notes(sample, tc.version)
		if err != nil {
			t.Fatal(tc.version, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.version, got, tc.want)
		}
	}
	empty := strings.Replace(sample, "### Added\n\n- New thing.\n", "", 1)
	if _, err := Notes(empty, "1.2.0"); !errors.Is(err, ErrNoSection) {
		t.Errorf("empty Unreleased: got %v", err)
	}
}

func TestRelease(t *testing.T) {
	out, changed, err := Release(sample, "1.2.0", "2026-02-01")
	if err != nil || !changed {
		t.Fatal(changed, err)
	}
	if body, ok := Section(out, Unreleased); !ok || body != "" {
		t.Errorf("Unreleased after release: %q, %v", body, ok)
	}
	if body, _ := Section(out, "1.2.0"); body != "### Added\n\n- New thing." {
		t.Errorf("section 1.2.0: %q", body)
	}
	if !strings.Contains(out, "## [Unreleased]\n\n## [1.2.0] - 2026-02-01\n\n### Added") {
		t.Errorf("unexpected layout:\n%s", out)
	}
	if body, _ := Section(out, "1.1.0"); body != "### Fixed\n\n- Old bug." {
		t.Errorf("section 1.1.0 changed: %q", body)
	}

	// A second run changes nothing: the version has its section.
	again, changed, err := Release(out, "1.2.0", "2026-02-02")
	if err != nil || changed || again != out {
		t.Errorf("second release changed the text: %v %v", changed, err)
	}
	// Nothing to release: Unreleased is empty.
	if _, changed, _ := Release(out, "1.2.1", "2026-02-02"); changed {
		t.Error("released an empty section")
	}
	if _, _, err := Release("# Changelog\n", "1.0.0", "2026-02-02"); err == nil {
		t.Error("missing Unreleased section accepted")
	}
}

func TestSectionCRLF(t *testing.T) {
	body, ok := Section(strings.ReplaceAll(sample, "\n", "\r\n"), "1.1.0")
	if !ok || body != "### Fixed\n\n- Old bug." {
		t.Errorf("got %q, %v", body, ok)
	}
}
