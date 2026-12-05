package launch

import (
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// Files that OBS and its plugins ship (example shaders, LUTs of the colour
// correction filter, effect files) are often chosen in file dialogs, which
// open in the folder of the plugin. The chosen path is stored in the scene
// collection. With the portable OBS versions on Windows that path changes:
//
//   - plugin files are offered in the plugin folder of the session
//     (<data>/run/<space>/plugins/<module>/data/...); earlier versions of
//     the launcher used a new folder for every start,
//   - OBS files lie in the folder of the OBS version (<data>/obs/<version>/
//     data/...), which is removed together with the version,
//   - scene collections taken over from an installed OBS point to its
//     program folder (C:/Program Files/obs-studio/data/...) or to
//     ProgramData.
//
// Before every start, references to files that no longer exist are pointed
// to the same file in the plugin or OBS version that is started, but only
// when the file exists there. Working references are never changed.

// pathRepair maps missing plugin and OBS files to their current location.
type pathRepair struct {
	// obsData is the data folder of the OBS version that is started.
	obsData string
	// runDir is the plugin folder of the session and modern whether the
	// plugins are laid out per module (OBS 33 and newer).
	runDir string
	modern bool
	// plugins maps lower-case module names to the plugins of the session.
	plugins map[string]plugin.Installed
}

func newPathRepair(inst obsruntime.Installed, plugins []plugin.Installed, runDir string) pathRepair {
	r := pathRepair{
		obsData: filepath.Join(inst.Path, "data"),
		runDir:  runDir,
		modern:  inst.Version.AtLeast(plugin.ModernLayoutSince),
		plugins: map[string]plugin.Installed{},
	}
	for _, p := range plugins {
		r.plugins[strings.ToLower(p.Module)] = p
	}
	return r
}

// apply is an assets.Transform function.
func (r pathRepair) apply(s string) (string, bool) {
	out := r.target(s)
	return out, out != s
}

// target returns where the file s is found now, or s.
func (r pathRepair) target(s string) string {
	if !assets.LooksLikePath(s) || exists(s) {
		return s
	}
	p := strings.ReplaceAll(s, `\`, "/")
	if module, rest, ok := pluginFile(p); ok {
		if pl, ok := r.plugins[strings.ToLower(module)]; ok && exists(filepath.Join(pl.DataDir(), filepath.FromSlash(rest))) {
			return r.pluginPath(pl.Module, rest)
		}
		// A file of a module that comes with OBS (obs-filters, ...).
		if obs := filepath.Join(r.obsData, "obs-plugins", module, filepath.FromSlash(rest)); exists(obs) {
			return filepath.ToSlash(obs)
		}
		return s
	}
	if rest, ok := afterSegment(p, "/data/libobs/"); ok {
		if obs := filepath.Join(r.obsData, "libobs", filepath.FromSlash(rest)); exists(obs) {
			return filepath.ToSlash(obs)
		}
	}
	return s
}

// pluginPath is the place of a plugin file in the plugin folder of the
// session (see plugin.Assemble).
func (r pathRepair) pluginPath(module, rest string) string {
	var dir string
	if r.modern {
		dir = filepath.Join(r.runDir, "plugins", module, "data")
	} else {
		dir = filepath.Join(r.runDir, "legacy", "data", module)
	}
	return path.Join(filepath.ToSlash(dir), rest)
}

// pluginFile recognises a file in the data folder of a plugin module, in
// the three layouts OBS uses:
//
//	.../data/obs-plugins/<module>/<rest>    OBS before 32, OBS's own modules
//	.../plugins/<module>/data/<rest>        OBS 32 and newer, ProgramData
//	.../legacy/data/<module>/<rest>         plugin folder of older launcher sessions
func pluginFile(p string) (module, rest string, ok bool) {
	if tail, ok := afterSegment(p, "/data/obs-plugins/"); ok {
		module, rest, _ = strings.Cut(tail, "/")
		return module, rest, module != ""
	}
	if tail, ok := afterSegment(p, "/legacy/data/"); ok {
		module, rest, _ = strings.Cut(tail, "/")
		return module, rest, module != ""
	}
	if tail, ok := afterSegment(p, "/plugins/"); ok {
		module, after, _ := strings.Cut(tail, "/")
		if rest, ok := strings.CutPrefix(after, "data/"); ok && module != "" {
			return module, rest, true
		}
		if after == "data" && module != "" {
			return module, "", true
		}
	}
	return "", "", false
}

// afterSegment returns what follows the last occurrence of seg in p,
// compared without regard to case as on Windows.
func afterSegment(p, seg string) (string, bool) {
	i := strings.LastIndex(strings.ToLower(p), seg)
	if i < 0 {
		return "", false
	}
	return p[i+len(seg):], true
}

func exists(p string) bool {
	_, err := os.Stat(filepath.FromSlash(p))
	return err == nil
}

// repairPaths applies pathRepair to the scene collections of sp. It only
// works for the portable OBS versions on Windows; OBS from Flathub sees
// its own files under fixed paths inside the sandbox.
func (s *Service) repairPaths(sp *space.Space, inst obsruntime.Installed, plugins []plugin.Installed, runDir string) {
	if _, ok := s.Runtimes.Backend.(*obsruntime.ZipBackend); !ok {
		return
	}
	r := newPathRepair(inst, plugins, runDir)
	n, err := assets.TransformDir(sp.OBS().ScenesDir(), r.apply)
	if err != nil {
		slog.Warn("could not update paths to plugin and OBS files", "err", err)
		return
	}
	if n > 0 {
		slog.Info("updated paths to plugin and OBS files", "values", n, "obs", inst.Version.String())
	}
}
