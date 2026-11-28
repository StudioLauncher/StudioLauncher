package main

import (
	"regexp"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
)

func TestOBSFloor(t *testing.T) {
	for in, want := range map[string]string{
		"31.1.1":         "31.1.0",
		"30.0.0-fixmac":  "30.0.0",
		"28.0.0-beta1":   "28.0.0",
		"31.0.0-fix1":    "31.0.0",
		"":               "",
		"garbage":        "",
		"32.0.2-rc1+abc": "32.0.0",
	} {
		if got := obsFloor(in); got != want {
			t.Errorf("obsFloor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPickAssets(t *testing.T) {
	r := ghrelease.Release{Assets: []ghrelease.Asset{
		{Name: "color-monitor-0.10.0-obs31-Windows-x64.zip"},
		{Name: "color-monitor-0.10.0-obs32-Windows-x64.zip"},
		{Name: "color-monitor-0.10.0-obs32-Windows-x64-Installer.exe"},
		{Name: "color-monitor-0.10.0-obs32-Windows-arm64.zip"},
	}}
	got := pickAssets(r, regexp.MustCompile(`(?i)-obs(\d+)-windows-x64\.zip$`), true)
	if len(got) != 2 || got[0].major != 31 || got[1].major != 32 {
		t.Errorf("per-OBS assets: %+v", got)
	}

	def := regexp.MustCompile(defaultAssets[0].Pattern)
	names := map[string]bool{
		"audio-monitor-0.10.1-windows.zip":                         true,
		"obs-composite-blur-1.6.1-windows-x64.zip":                 true,
		"obs-composite-blur-1.6.1-windows-legacy-x64.zip":          false,
		"obs-composite-blur-1.6.1-windows-portable-legacy-x64.zip": false,
		"audio-monitor-0.10.1-windows-programdata.zip":             false,
		"input-overlay-5.0.5-windows-x86.zip":                      false,
		"vertical-canvas-windows.zip":                              true,
		"move-transition-3.2.2-windows-installer.exe":              false,
	}
	for n, want := range names {
		if got := def.MatchString(n); got != want {
			t.Errorf("default pattern on %q = %v, want %v", n, got, want)
		}
	}
}
