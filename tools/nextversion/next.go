package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Release types accepted by Next.
const (
	BumpMajor      = "major"
	BumpMinor      = "minor"
	BumpPatch      = "patch"
	BumpPrerelease = "prerelease"
)

// Next computes the version that follows the existing tags.
//
// Stable bumps (major, minor, patch) start from the newest stable tag, so a
// pending pre-release series does not influence them: with v1.1.0 and
// v1.2.0-beta.3 present, "minor" yields 1.2.0, which completes the series.
//
// "prerelease" continues the newest pre-release series if it carries the
// requested label (1.2.0-beta.3 -> 1.2.0-beta.4), switches the label on the
// same core version (1.2.0-beta.4 -> 1.2.0-rc.1) when the new label sorts
// after the old one and refuses labels that sort before it. Without a
// running series it starts a new one on top of the newest stable version
// using base as bump (1.1.0 -> 1.2.0-beta.1 for base minor).
func Next(tags []string, bump, label, base string) (*semver.Version, error) {
	var all []*semver.Version
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if !strings.HasPrefix(t, "v") {
			continue
		}
		v, err := semver.StrictNewVersion(strings.TrimPrefix(t, "v"))
		if err != nil {
			continue
		}
		all = append(all, v)
	}
	sort.Sort(semver.Collection(all))

	stable := semver.MustParse("0.0.0")
	for _, v := range all {
		if v.Prerelease() == "" {
			stable = v
		}
	}

	bumpFrom := func(v *semver.Version, kind string) (semver.Version, error) {
		switch kind {
		case BumpMajor:
			return v.IncMajor(), nil
		case BumpMinor:
			return v.IncMinor(), nil
		case BumpPatch:
			return v.IncPatch(), nil
		}
		return semver.Version{}, fmt.Errorf("unknown bump %q", kind)
	}

	switch bump {
	case BumpMajor, BumpMinor, BumpPatch:
		n, err := bumpFrom(stable, bump)
		return &n, err
	case BumpPrerelease:
		if label == "" || strings.ContainsAny(label, ".-+ ") {
			return nil, fmt.Errorf("invalid pre-release label %q", label)
		}
		if len(all) > 0 {
			latest := all[len(all)-1]
			if pre := latest.Prerelease(); pre != "" && stable.LessThan(latest) {
				curLabel, num := splitPre(pre)
				core := fmt.Sprintf("%d.%d.%d", latest.Major(), latest.Minor(), latest.Patch())
				switch {
				case curLabel == label:
					return semver.NewVersion(fmt.Sprintf("%s-%s.%d", core, label, num+1))
				case label > curLabel:
					return semver.NewVersion(fmt.Sprintf("%s-%s.1", core, label))
				default:
					// A label that sorts before the running series would
					// produce a version lower than an existing tag.
					return nil, fmt.Errorf("label %q sorts before the running %s series of %s; finish it with a stable release or use a later label", label, curLabel, core)
				}
			}
		}
		n, err := bumpFrom(stable, base)
		if err != nil {
			return nil, err
		}
		return semver.NewVersion(fmt.Sprintf("%d.%d.%d-%s.1", n.Major(), n.Minor(), n.Patch(), label))
	default:
		return nil, fmt.Errorf("unknown release type %q", bump)
	}
}

func splitPre(pre string) (label string, num int) {
	label, rest, _ := strings.Cut(pre, ".")
	num, _ = strconv.Atoi(rest)
	return label, num
}
