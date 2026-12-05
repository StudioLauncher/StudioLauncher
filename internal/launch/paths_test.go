package launch

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

func touch(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPathRepair(t *testing.T) {
	root := t.TempDir()
	slash := filepath.ToSlash
	store := filepath.Join(root, "plugins", "obs-shaderfilter", "2.5.0")
	touch(t, filepath.Join(store, "data", "examples", "glow.shader"))
	obsDir := filepath.Join(root, "obs", "33.0.1")
	touch(t, filepath.Join(obsDir, "data", "obs-plugins", "obs-filters", "LUTs", "warm.cube"))
	touch(t, filepath.Join(obsDir, "data", "libobs", "default.effect"))
	media := filepath.Join(root, "media", "logo.png")
	touch(t, media)
	runDir := filepath.Join(root, "run", "default")

	inst := obsruntime.Installed{Version: obsver.MustParse("33.0.1"), Path: obsDir}
	plugins := []plugin.Installed{{ID: "shaderfilter", Module: "obs-shaderfilter", Dir: store}}
	r := newPathRepair(inst, plugins, runDir)
	shader := slash(runDir) + "/plugins/obs-shaderfilter/data/examples/glow.shader"
	lut := slash(obsDir) + "/data/obs-plugins/obs-filters/LUTs/warm.cube"

	for in, want := range map[string]string{
		// plugin folder of an earlier session
		slash(root) + "/run/20260101-120000-abcdef/plugins/obs-shaderfilter/data/examples/glow.shader": shader,
		slash(root) + "/run/20251201-100000-123456/legacy/data/obs-shaderfilter/examples/glow.shader":  shader,
		// installed OBS and ProgramData, with Windows separators
		`C:\Program Files\obs-studio\data\obs-plugins\obs-shaderfilter\examples\glow.shader`: shader,
		"C:/ProgramData/obs-studio/plugins/obs-shaderfilter/data/examples/glow.shader":       shader,
		// a removed OBS version and an installed OBS
		slash(root) + "/obs/32.0.4/data/obs-plugins/obs-filters/LUTs/warm.cube":   lut,
		"C:/Program Files/obs-studio/data/obs-plugins/obs-filters/LUTs/warm.cube": lut,
		"C:/Program Files/obs-studio/data/libobs/default.effect":                  slash(obsDir) + "/data/libobs/default.effect",
		// unchanged: an existing file, a file that exists nowhere, a module
		// that is not loaded, a path that is no file at all
		slash(media): slash(media),
		"C:/Program Files/obs-studio/data/obs-plugins/obs-shaderfilter/examples/missing.shader": "C:/Program Files/obs-studio/data/obs-plugins/obs-shaderfilter/examples/missing.shader",
		"C:/Program Files/obs-studio/data/obs-plugins/other-plugin/x.png":                       "C:/Program Files/obs-studio/data/obs-plugins/other-plugin/x.png",
		"rtmp://example.org/live": "rtmp://example.org/live",
	} {
		got, changed := r.apply(in)
		if got != want || changed != (got != in) {
			t.Errorf("apply(%q) = %q, %v; want %q", in, got, changed, want)
		}
	}

	// The path of the current session is not counted as a change.
	if _, changed := r.apply(shader); changed {
		t.Error("the plugin folder of the session was rewritten to itself")
	}

	// OBS before 33 uses the legacy layout.
	old := newPathRepair(obsruntime.Installed{Version: obsver.MustParse("32.0.4"), Path: obsDir}, plugins, runDir)
	if got, _ := old.apply(shader); got != slash(runDir)+"/legacy/data/obs-shaderfilter/examples/glow.shader" {
		t.Errorf("legacy layout: %q", got)
	}
}

func TestTransformDirRepairsCollections(t *testing.T) {
	root := t.TempDir()
	store := filepath.Join(root, "store")
	touch(t, filepath.Join(store, "data", "a.shader"))
	runDir := filepath.Join(root, "run", "default")
	scenes := filepath.Join(root, "scenes")
	old := filepath.ToSlash(root) + "/run/20260101-120000-abcdef/plugins/obs-shaderfilter/data/a.shader"
	if err := assets.Save(filepath.Join(scenes, "Main.json"), map[string]any{"sources": []any{map[string]any{"settings": map[string]any{"shader_file_name": old}}}}); err != nil {
		t.Fatal(err)
	}
	r := newPathRepair(obsruntime.Installed{Version: obsver.MustParse("33.0.1"), Path: filepath.Join(root, "obs")},
		[]plugin.Installed{{Module: "obs-shaderfilter", Dir: store}}, runDir)
	n, err := assets.TransformDir(scenes, r.apply)
	if err != nil || n != 1 {
		t.Fatalf("n = %d, err = %v", n, err)
	}
	doc, _ := assets.Load(filepath.Join(scenes, "Main.json"))
	if refs := assets.References(doc); len(refs) != 1 || refs[0] != filepath.ToSlash(runDir)+"/plugins/obs-shaderfilter/data/a.shader" {
		t.Errorf("references = %v", refs)
	}
}
