//go:build obsplugin

package obsplugin

import (
	"os"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

func TestInstallTagged(t *testing.T) {
	dir := t.TempDir()
	p, err := Install(dir, plugin.PlatformFlatpak)
	if err != nil {
		t.Fatal(err)
	}
	if !plugin.IsModule(p.BinDir() + "/studiolauncher.so") {
		t.Error("installed file is no OBS module")
	}
	if _, err := os.Stat(p.DataDir()); err != nil {
		t.Error(err)
	}
	run := t.TempDir()
	env, err := plugin.Assemble(run, mustV("33.0.0"), []plugin.Installed{p})
	if err != nil || len(env) != 1 {
		t.Fatal(env, err)
	}
	if _, err := os.Stat(run + "/plugins/studiolauncher/studiolauncher.so"); err != nil {
		t.Error(err)
	}
	if Available(plugin.PlatformWindowsX64) {
		t.Error("windows payload reported in linux build")
	}
}

func mustV(s string) obsver.Version { return obsver.MustParse(s) }
