package main

import (
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/flatpakinfo"
	"github.com/StudioLauncher/StudioLauncher/internal/ghrelease"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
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

func names(assets ...string) []ghrelease.Asset {
	var out []ghrelease.Asset
	for _, n := range assets {
		out = append(out, ghrelease.Asset{Name: n})
	}
	return out
}

func TestAutoWindowsAssets(t *testing.T) {
	type want struct{ name, min, max string }
	cases := []struct {
		assets []string
		want   []want
	}{
		{[]string{"audio-monitor-0.10.1-windows.zip", "audio-monitor-0.10.1-windows-programdata.zip", "audio-monitor-0.10.1-windows-installer.exe", "audio-monitor-0.10.1-source.tar.xz"},
			[]want{{"audio-monitor-0.10.1-windows.zip", "", ""}}},
		{[]string{"move-transition-3.2.1-windows-programdata.zip", "move-transition-3.2.1-windows-installer.exe"},
			[]want{{"move-transition-3.2.1-windows-programdata.zip", "", ""}}},
		{[]string{"move-transition-3.2.2-windows.zip", "move-transition-3.2.2-windows-OBS33.zip"},
			[]want{{"move-transition-3.2.2-windows-OBS33.zip", "33.0.0", ""}, {"move-transition-3.2.2-windows.zip", "", "33.0.0"}}},
		{[]string{"advanced-scene-switcher-1.37.2-windows-x64-obs32.zip", "advanced-scene-switcher-1.37.2-windows-x64-obs31.zip", "advanced-scene-switcher-1.37.2-macos.pkg"},
			[]want{{"advanced-scene-switcher-1.37.2-windows-x64-obs31.zip", "31.0.0", "32.0.0"}, {"advanced-scene-switcher-1.37.2-windows-x64-obs32.zip", "32.0.0", ""}}},
		{[]string{"color-monitor-0.10.0-obs31-Windows-x64.zip", "color-monitor-0.10.0-obs32-Windows-x64.zip", "color-monitor-0.10.0-obs32-Windows-arm64.zip", "color-monitor-0.10.0-obs32-Windows-x64-Installer.exe"},
			[]want{{"color-monitor-0.10.0-obs31-Windows-x64.zip", "31.0.0", "32.0.0"}, {"color-monitor-0.10.0-obs32-Windows-x64.zip", "32.0.0", ""}}},
		{[]string{"distroav-6.2.2-windows-x64-portable.zip", "distroav-6.2.2-windows-x64-Installer.exe"},
			[]want{{"distroav-6.2.2-windows-x64-portable.zip", "", ""}}},
		{[]string{"obs-composite-blur-1.6.1-windows-x64.zip", "obs-composite-blur-1.6.1-windows-legacy-x64.zip", "obs-composite-blur-1.6.1-windows-portable-legacy-x64.zip"},
			[]want{{"obs-composite-blur-1.6.1-windows-x64.zip", "", ""}}},
		{[]string{"input-overlay-5.0.5-windows-x64.zip", "input-overlay-5.0.5-windows-x86.zip", "input-overlay-5.0.5-linux-x86_64.zip", "input-overlay-5.0.5-presets.zip"},
			[]want{{"input-overlay-5.0.5-windows-x64.zip", "", ""}}},
		{[]string{"Waveform_v1.9.1_Windows_x86_64.zip"}, []want{{"Waveform_v1.9.1_Windows_x86_64.zip", "", ""}}},
		{[]string{"obs-teleport-0.8.0-windows.zip", "obs-backgroundremoval-1.4.1-windows-x64.pdb.zip"}, []want{{"obs-teleport-0.8.0-windows.zip", "", ""}}},
	}
	for _, tc := range cases {
		got := autoWindowsAssets(names(tc.assets...))
		if len(got) != len(tc.want) {
			t.Errorf("%v: got %d assets: %+v", tc.assets, len(got), got)
			continue
		}
		for i, w := range tc.want {
			g := got[i]
			if g.asset.Name != w.name || g.obsMin != w.min || g.obsMax != w.max {
				t.Errorf("%v[%d] = %s [%s,%s), want %s [%s,%s)", tc.assets, i, g.asset.Name, g.obsMin, g.obsMax, w.name, w.min, w.max)
			}
		}
	}
}

func TestSelectAssetsWithRule(t *testing.T) {
	s := Source{ID: "x", GitHub: &GitHubSource{Assets: []AssetRule{{Platform: "windows-x64", Pattern: `(?i)-obs(\d+)-windows-x64\.zip$`, OBSFromName: true}}}}
	r := ghrelease.Release{Assets: names("x-obs30-Windows-x64.zip", "x-obs32-Windows-x64.zip")}
	var w warnings
	got := selectAssets(s, r, &w)
	if len(got) != 2 || got[0].obsMax != "32.0.0" || got[1].obsMin != "32.0.0" || got[1].obsMax != "" {
		t.Errorf("got %+v", got)
	}
}

func TestBlockVersion(t *testing.T) {
	for out, want := range map[string]string{
		"     ID: x\n Version: 0.3.5\n Subject: Update (abc)\n":                          "0.3.5",
		"     ID: x\n Version: v1.0.10\n":                                                "1.0.10",
		"     ID: x\n Subject: Update to 1.2 (#12)\n    Date: 2026-11-20 10:00:00 +0000": "1.2",
		"     ID: x\n Subject: Export x\n    Date: 2026-11-02 10:00:00 +0000":            "2026.11.2",
	} {
		head, _ := flatpakinfo.Parse([]byte(out))
		if got := blockVersion(head); got != want {
			t.Errorf("blockVersion(%q) = %q, want %q", out, got, want)
		}
	}
}

func TestAssetFormat(t *testing.T) {
	for name, want := range map[string]string{
		"plugin-1.0-windows-x64.zip":                        plugin.FormatZip,
		"obs-streamelements-setup-20260904000994-64bit.exe": plugin.FormatNSIS,
	} {
		if got, err := assetFormat(name); err != nil || got != want {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	if _, err := assetFormat("plugin.pkg"); err == nil {
		t.Error("macOS package accepted")
	}
}
