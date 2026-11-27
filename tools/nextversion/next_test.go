package main

import "testing"

func TestNext(t *testing.T) {
	cases := []struct {
		name              string
		tags              []string
		bump, label, base string
		want              string
	}{
		{"first release", nil, BumpMinor, "", "", "0.1.0"},
		{"first prerelease", nil, BumpPrerelease, "beta", BumpMinor, "0.1.0-beta.1"},
		{"patch", []string{"v1.1.0", "v1.0.0"}, BumpPatch, "", "", "1.1.1"},
		{"major", []string{"v1.1.0"}, BumpMajor, "", "", "2.0.0"},
		{"continue beta", []string{"v1.1.0", "v1.2.0-beta.3"}, BumpPrerelease, "beta", BumpMinor, "1.2.0-beta.4"},
		{"beta to rc", []string{"v1.1.0", "v1.2.0-beta.4"}, BumpPrerelease, "rc", BumpMinor, "1.2.0-rc.1"},
		{"rc after rc", []string{"v1.2.0-rc.1", "v1.1.0"}, BumpPrerelease, "rc", BumpMinor, "1.2.0-rc.2"},
		{"stable completes series", []string{"v1.1.0", "v1.2.0-rc.2"}, BumpMinor, "", "", "1.2.0"},
		{"new series after stable", []string{"v1.2.0", "v1.2.0-rc.2"}, BumpPrerelease, "beta", BumpPatch, "1.2.1-beta.1"},
		{"ignores foreign tags", []string{"latest", "v1.0", "1.5.0", "v1.0.0"}, BumpPatch, "", "", "1.0.1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Next(tc.tags, tc.bump, tc.label, tc.base)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestNextRejectsBadInput(t *testing.T) {
	if _, err := Next(nil, "huge", "", ""); err == nil {
		t.Error("unknown type accepted")
	}
	if _, err := Next(nil, BumpPrerelease, "be.ta", BumpMinor); err == nil {
		t.Error("invalid label accepted")
	}
	if _, err := Next([]string{"v1.1.0", "v1.2.0-rc.1"}, BumpPrerelease, "beta", BumpMinor); err == nil {
		t.Error("label sorting before the running series accepted")
	}
}
