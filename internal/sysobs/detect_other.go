//go:build !windows

package sysobs

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

const flatpakAppID = "com.obsproject.Studio"

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

// detect looks for OBS from Flathub and from distribution packages.
func detect() []Installation {
	var out []Installation
	if h := home(); h != "" {
		out = append(out, Installation{
			Kind:   KindFlatpak,
			Config: obsconfig.Root(filepath.Join(h, ".var", "app", flatpakAppID, "config", "obs-studio")),
		})
	}
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(cfg) {
		cfg = filepath.Join(home(), ".config")
	}
	native := Installation{Kind: KindNative, Config: obsconfig.Root(filepath.Join(cfg, "obs-studio"))}
	if p, err := exec.LookPath("obs"); err == nil {
		native.Dir = filepath.Dir(p)
	}
	return append(out, native)
}

// systemPluginDirs are the plugin folders of distribution packages.
var systemPluginDirs = []string{
	"/usr/lib/obs-plugins", "/usr/lib64/obs-plugins", "/usr/lib/x86_64-linux-gnu/obs-plugins",
	"/usr/local/lib/obs-plugins", "/usr/local/lib64/obs-plugins",
}

func (i Installation) platformPlugins(platform string, byRef map[string]plugin.Entry) []Plugin {
	// Plugins the user installed into the configuration folder are built
	// for any OBS of this platform and are copied as custom plugins.
	out := moduleDirPlugins(filepath.Join(string(i.Config), "plugins"), platform, GroupCustom)
	switch i.Kind {
	case KindNative:
		for _, d := range systemPluginDirs {
			for _, m := range flatModules(d, platform) {
				out = append(out, Plugin{Module: m, Group: GroupUnavailable, Source: d})
			}
		}
	case KindFlatpak:
		for _, ref := range flatpakExtensions() {
			name := strings.TrimPrefix(ref, flatpakAppID+".Plugin.")
			if e, ok := byRef[ref]; ok {
				out = append(out, Plugin{Module: name, Group: GroupCatalog, CatalogID: e.ID, CatalogName: e.Name, Source: ref})
				continue
			}
			out = append(out, Plugin{Module: name, Group: GroupUnavailable, Source: ref})
		}
	}
	return out
}

// flatpakExtensions lists the OBS plugin extensions of the regular Flatpak
// installations.
func flatpakExtensions() []string {
	bin, err := exec.LookPath("flatpak")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "list", "--runtime", "--columns=application")
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANGUAGE=")
	data, err := cmd.Output()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		id := strings.TrimSpace(l)
		if strings.HasPrefix(id, flatpakAppID+".Plugin.") && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
