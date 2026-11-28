// Package obsplugin provides the StudioLauncher module for OBS Studio. The
// module (source in obs-plugin/studiolauncher.c) adds the entry
// "StudioLauncher: open assets folder" to the Tools menu of OBS, so that the
// assets folder of the launch profile is at hand while the launcher waits
// in the background.
//
// Release builds compile the module with the C compiler that also builds
// the launcher and embed it with the build tag "obsplugin" (see the build
// workflow). Builds without the tag report Available() == false and start
// OBS without the module.
package obsplugin

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

const (
	// Module is the module name of the StudioLauncher module.
	Module = "studiolauncher"
	// ID identifies the module among the plugins of a launch.
	ID = "builtin:" + Module

	// EnvMenuText carries the translated menu text to the module.
	EnvMenuText = "STUDIOLAUNCHER_MENU_TEXT"
	// EnvAssetsDir carries the folder the menu entry opens.
	EnvAssetsDir = "STUDIOLAUNCHER_ASSETS_DIR"
)

func binary(platform string) ([]byte, bool) {
	data, err := payload.ReadFile("payload/" + Module + plugin.BinaryExtension(platform))
	return data, err == nil && len(data) > 0
}

// Available reports whether this build contains the module for platform.
func Available(platform string) bool {
	_, ok := binary(platform)
	return ok
}

// Install writes the module below dir and returns it as a plugin for the
// launch plugin tree. The folder name depends on the content, so a launcher
// update replaces the module without touching a running session.
func Install(dir, platform string) (plugin.Installed, error) {
	data, ok := binary(platform)
	if !ok {
		return plugin.Installed{}, errors.New("this build contains no OBS module")
	}
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:6])
	target := filepath.Join(dir, key)
	file := filepath.Join(target, Module+plugin.BinaryExtension(platform))
	if fi, err := os.Stat(file); err != nil || fi.Size() != int64(len(data)) {
		if err := os.MkdirAll(filepath.Join(target, "data"), 0o755); err != nil {
			return plugin.Installed{}, err
		}
		tmp := file + ".tmp"
		if err := os.WriteFile(tmp, data, 0o755); err != nil { //nolint:gosec // G306: the module is a shared library
			return plugin.Installed{}, err
		}
		if err := os.Rename(tmp, file); err != nil {
			return plugin.Installed{}, err
		}
		// Older module versions are not used any more.
		if entries, err := os.ReadDir(dir); err == nil {
			for _, e := range entries {
				if e.IsDir() && e.Name() != key {
					_ = os.RemoveAll(filepath.Join(dir, e.Name()))
				}
			}
		}
	}
	return plugin.Installed{
		ID: ID, Name: "StudioLauncher", Module: Module, Platform: platform,
		Dir: target, Bin: target, Data: filepath.Join(target, "data"),
	}, nil
}

// Env returns the environment variables that configure the module.
func Env(menuText, assetsDir string) []string {
	return []string{EnvMenuText + "=" + menuText, EnvAssetsDir + "=" + assetsDir}
}
