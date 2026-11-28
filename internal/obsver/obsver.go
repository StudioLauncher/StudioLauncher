// Package obsver parses and compares OBS Studio version numbers.
//
// OBS uses semantic-version-like tags such as "33.0.1", "33.0.0-beta5" and
// "33.0.0-rc1". Strict semantic versioning compares the pre-release part
// "beta10" lexically and would sort it before "beta5". To obtain the expected
// order the numeric suffix is split into its own identifier ("beta.5") before
// the value is handed to github.com/Masterminds/semver, which then compares
// it numerically. The original spelling is kept for display.
package obsver

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Version is an immutable, comparable OBS version. The zero value represents
// "no version" and sorts before every real version.
type Version struct {
	sv  *semver.Version
	raw string
}

var preSplit = regexp.MustCompile(`^([A-Za-z]+)(\d+)$`)

// Parse parses s. A leading "v" is accepted and dropped.
func Parse(s string) (Version, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(s), "v")
	if raw == "" {
		return Version{}, fmt.Errorf("empty version")
	}
	norm := raw
	if core, pre, ok := strings.Cut(raw, "-"); ok {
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
			return Version{}, fmt.Errorf("parse version %q: %w", s, err)
		}
	}
	return Version{sv: sv, raw: raw}, nil
}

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

// String returns the version as published by OBS, without a leading "v".
func (v Version) String() string { return v.raw }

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
// or higher than o.
func (v Version) Compare(o Version) int {
	switch {
	case v.sv == nil && o.sv == nil:
		return 0
	case v.sv == nil:
		return -1
	case o.sv == nil:
		return 1
	}
	return v.sv.Compare(o.sv)
}

// Equal reports whether both versions denote the same release.
func (v Version) Equal(o Version) bool { return v.Compare(o) == 0 }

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
func (v Version) MarshalText() ([]byte, error) { return []byte(v.raw), nil }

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
