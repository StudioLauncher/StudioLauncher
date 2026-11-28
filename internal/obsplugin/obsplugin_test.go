package obsplugin

import (
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

func TestInstallWithoutPayload(t *testing.T) {
	if Available(plugin.PlatformWindowsX64) || Available(plugin.PlatformFlatpak) {
		t.Skip("build contains the module")
	}
	if _, err := Install(t.TempDir(), plugin.PlatformFlatpak); err == nil {
		t.Error("install without payload succeeded")
	}
}

func TestEnv(t *testing.T) {
	env := Env("Menu", "/a b")
	if len(env) != 2 || env[0] != EnvMenuText+"=Menu" || env[1] != EnvAssetsDir+"=/a b" {
		t.Errorf("env = %v", env)
	}
}
