// Package obsver parses and compares OBS Studio version numbers.
//
// OBS uses semantic-version-like tags such as "33.0.1", "33.0.0-beta5" and
// "33.0.0-rc1". Strict semantic versioning compares the pre-release part
// "beta10" lexically and would sort it before "beta5". To obtain the expected
// order the numeric suffix is split into its own identifier ("beta.5") before
// the value is handed to github.com/Masterminds/semver, which then compares
// it numerically. The original spelling is kept for display.
//
// Builds from other GitHub repositories than the official one carry the
// repository after a "+", for example "33.0.3+someone/obs-studio". The
// repository is part of the identity (String, Equal) but not of the order
// (Compare, Less) and not of compatibility checks (Core, InRange), so such a
// build counts as the OBS version it is based on.
package obsver

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Version is an immutable, comparable OBS version. The zero value represents
// "no version" and sorts before every real version.
type Version struct {
	sv  *semver.Version
	raw string
	src string // repository of a custom build, "owner/name"
	// build is the fourth number of versions such as "26.9.4.994", which
	// some plugins use. It orders versions with equal first three numbers.
	build uint64
}

// fourParts matches versions with a fourth number.
var fourParts = regexp.MustCompile(`^(\d+\.\d+\.\d+)\.(\d+)$`)

// sourcePattern matches a GitHub repository "owner/name".
var sourcePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// ValidSource reports whether s is a repository name usable as source.
func ValidSource(s string) bool { return sourcePattern.MatchString(s) && !strings.Contains(s, "..") }

var preSplit = regexp.MustCompile(`^([A-Za-z]+)(\d+)$`)

// Parse parses s. A leading "v" is accepted and dropped. A source
// repository follows after "+".
func Parse(s string) (Version, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(s), "v")
	if raw == "" {
		return Version{}, fmt.Errorf("empty version")
	}
	raw, src, hasSrc := strings.Cut(raw, "+")
	if hasSrc && !ValidSource(src) {
		return Version{}, fmt.Errorf("parse version %q: invalid source %q", s, src)
	}
	v, err := parseCore(raw)
	if err != nil {
		return Version{}, fmt.Errorf("parse version %q: %w", s, err)
	}
	if hasSrc {
		v = v.WithSource(src)
	}
	return v, nil
}

// parseCore parses a version without source.
func parseCore(raw string) (Version, error) {
	if raw == "" {
		return Version{}, fmt.Errorf("empty version")
	}
	norm := raw
	var build uint64
	if m := fourParts.FindStringSubmatch(raw); m != nil {
		b, err := strconv.ParseUint(m[2], 10, 64)
		if err != nil {
			return Version{}, err
		}
		norm, build = m[1], b
	}
	if core, pre, ok := strings.Cut(norm, "-"); ok {
		parts := strings.Split(pre, ".")
		for i, p := range parts {
			if m := preSplit.FindStringSubmatch(p); m != nil {
				parts[i] = m[1] + "." + m[2]
			}
		}
		norm = core + "-" + strings.Join(parts, ".")
	}
	sv, err := semver.StrictNewVersion(norm)
	if err != nil {
		// OBS has historically published tags such as "30.0" without a patch
		// component; the lenient parser accepts those.
		sv, err = semver.NewVersion(norm)
		if err != nil {
			return Version{}, err
		}
	}
	return Version{sv: sv, raw: raw, build: build}, nil
}

// WithSource returns v as a build from the repository src ("owner/name").
// An empty src returns the official build.
func (v Version) WithSource(src string) Version {
	v.src = src
	return v
}

// Source returns the repository of a custom build, or "" for the official
// build.
func (v Version) Source() string { return v.src }

// Official returns v without source.
func (v Version) Official() Version {
	v.src = ""
	return v
}

// Display returns the version for the user: the number, followed by the
// repository of a custom build in parentheses.
func (v Version) Display() string {
	if v.src == "" {
		return v.raw
	}
	return v.raw + " (" + v.src + ")"
}

// PathName returns String in a form usable as file name.
func (v Version) PathName() string { return strings.ReplaceAll(v.String(), "/", "_") }

// MustParse is like Parse but panics on error. It is intended for constants
// in code and tests.
func MustParse(s string) Version {
	v, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

// IsZero reports whether v is the zero value.
func (v Version) IsZero() bool { return v.sv == nil }

// String returns the version as published by OBS, without a leading "v",
// followed by "+" and the source of a custom build.
func (v Version) String() string {
	if v.src == "" {
		return v.raw
	}
	return v.raw + "+" + v.src
}

// Major returns the major component.
func (v Version) Major() uint64 {
	if v.sv == nil {
		return 0
	}
	return v.sv.Major()
}

// Prerelease reports whether v is a beta or release candidate.
func (v Version) Prerelease() bool { return v.sv != nil && v.sv.Prerelease() != "" }

// Compare returns -1, 0 or +1 depending on whether v is lower than, equal to
// or higher than o. The source is ignored.
func (v Version) Compare(o Version) int {
	switch {
	case v.sv == nil && o.sv == nil:
		return 0
	case v.sv == nil:
		return -1
	case o.sv == nil:
		return 1
	}
	if c := v.sv.Compare(o.sv); c != 0 {
		return c
	}
	switch {
	case v.build < o.build:
		return -1
	case v.build > o.build:
		return 1
	}
	return 0
}

// Equal reports whether both versions denote the same release from the
// same source.
func (v Version) Equal(o Version) bool { return v.Compare(o) == 0 && v.src == o.src }

// Less reports whether v sorts before o.
func (v Version) Less(o Version) bool { return v.Compare(o) < 0 }

// Core returns the version without pre-release information. A beta of 33.0.0
// therefore has the core 33.0.0. Compatibility ranges are evaluated on the
// core so that plugins declared for 33.0.0 also load in its betas.
func (v Version) Core() Version {
	if v.sv == nil {
		return v
	}
	c := fmt.Sprintf("%d.%d.%d", v.sv.Major(), v.sv.Minor(), v.sv.Patch())
	return MustParse(c)
}

// InRange reports whether the core of v lies in [minV, maxV). Empty bounds
// are unbounded. Malformed bounds are treated as unbounded and reported by
// the catalog validator instead of failing at runtime.
func (v Version) InRange(minV, maxV string) bool {
	c := v.Core()
	if minV != "" {
		if lo, err := Parse(minV); err == nil && c.Less(lo.Core()) {
			return false
		}
	}
	if maxV != "" {
		if hi, err := Parse(maxV); err == nil && !c.Less(hi.Core()) {
			return false
		}
	}
	return true
}

// AtLeast reports whether the core of v is greater than or equal to s.
func (v Version) AtLeast(s string) bool { return v.InRange(s, "") }

// MarshalText implements encoding.TextMarshaler.
func (v Version) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler.
func (v *Version) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*v = Version{}
		return nil
	}
	p, err := Parse(string(b))
	if err != nil {
		return err
	}
	*v = p
	return nil
}

// SortDesc sorts versions from newest to oldest.
func SortDesc(vs []Version) {
	sort.SliceStable(vs, func(i, j int) bool { return vs[j].Less(vs[i]) })
}
