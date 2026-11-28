package launch

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/obsruntime"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
	"github.com/StudioLauncher/StudioLauncher/internal/sysobs"
)

// coreModules returns the OBS core module names: the built-in list plus
// the modules shipped with the OBS versions installed in the launcher.
func (s *Service) coreModules() map[string]bool {
	var extra []string
	if s.Runtimes != nil {
		if _, ok := s.Runtimes.Backend.(*obsruntime.ZipBackend); ok {
			list, _ := s.Runtimes.List()
			for _, inst := range list {
				entries, _ := os.ReadDir(filepath.Join(inst.Path, "obs-plugins", "64bit"))
				for _, e := range entries {
					if name, ok := strings.CutSuffix(strings.ToLower(e.Name()), ".dll"); ok {
						extra = append(extra, name)
					}
				}
			}
		}
	}
	return sysobs.CoreModules(extra...)
}

// SystemPlugins lists the third-party plugins of an installed OBS and how
// they are taken over.
func (s *Service) SystemPlugins(inst sysobs.Installation) []sysobs.Plugin {
	if s.Runtimes == nil {
		return nil
	}
	return inst.Plugins(s.Catalog(), s.Runtimes.Backend.PluginPlatform(), s.coreModules())
}

// SystemImportOptions control ImportSystem.
type SystemImportOptions struct {
	Installation sysobs.Installation
	// Plugins takes over the plugins (catalog plugins are selected, others
	// become custom plugins).
	Plugins bool
	// CollectMedia copies media referenced from outside the assets folder
	// into it and rewrites the paths in the imported scene collections.
	CollectMedia bool
}

// SystemImportResult reports what ImportSystem did.
type SystemImportResult struct {
	Profile space.Profile
	Merge   obsconfig.MergeResult
	// CatalogPlugins and CustomPlugins are the names of the taken over
	// plugins.
	CatalogPlugins []string
	CustomPlugins  []string
	// Media is the number of copied media files and folders.
	Media int
}

// ImportSystem takes over an installed OBS: its profiles, scene
// collections and plugin settings (existing ones in sp are kept), its
// plugins, and creates a launch profile for the OBS profile and scene
// collection that were active last.
func (s *Service) ImportSystem(sp space.Space, o SystemImportOptions) (SystemImportResult, error) {
	var res SystemImportResult
	src := o.Installation.Config
	root := sp.OBS()
	merge, err := root.MergeFrom(src)
	if err != nil {
		return res, err
	}
	res.Merge = merge

	profName, colName := src.Current()
	if _, ok := root.FindProfile(profName); !ok {
		if ps, _ := root.Profiles(); len(ps) > 0 {
			profName = ps[0].Name
		}
	}
	if _, ok := root.FindSceneCollection(colName); !ok {
		if cs, _ := root.SceneCollections(); len(cs) > 0 {
			colName = cs[0].Name
		}
	}
	if profName == "" || colName == "" {
		return res, fmt.Errorf("the OBS configuration in %s contains no profile or scene collection", src)
	}

	profiles, err := sp.LoadProfiles()
	if err != nil {
		return res, err
	}
	name := profName
	for taken(profiles, name) {
		name += " (Import)"
	}
	lp := space.NewProfile(name, profName, colName)

	if o.Plugins && s.Runtimes != nil {
		platform := s.Runtimes.Backend.PluginPlatform()
		for _, p := range s.SystemPlugins(o.Installation) {
			switch p.Group {
			case sysobs.GroupCatalog:
				lp.Plugins = append(lp.Plugins, p.CatalogID)
				res.CatalogPlugins = append(res.CatalogPlugins, p.Name())
			case sysobs.GroupCustom:
				c, err := s.customFor(p, platform, o.Installation)
				if err != nil {
					return res, fmt.Errorf("take over plugin %s: %w", p.Module, err)
				}
				lp.Plugins = append(lp.Plugins, c.Key())
				res.CustomPlugins = append(res.CustomPlugins, c.Name)
			}
		}
	}

	if o.CollectMedia {
		for _, file := range merge.Collections {
			n, err := collectMediaFile(sp, filepath.Join(root.ScenesDir(), file))
			if err != nil {
				return res, fmt.Errorf("copy media of %s: %w", file, err)
			}
			res.Media += n
		}
	}

	if err := sp.SaveProfiles(append(profiles, lp)); err != nil {
		return res, err
	}
	res.Profile = lp
	slog.Info("imported installed OBS", "config", string(src), "profiles", len(merge.Profiles), "collections", len(merge.Collections),
		"skipped", len(merge.Skipped), "catalog_plugins", len(res.CatalogPlugins), "custom_plugins", len(res.CustomPlugins), "media", res.Media)
	return res, nil
}

func taken(ps []space.Profile, name string) bool {
	for _, p := range ps {
		if strings.EqualFold(p.Name, name) {
			return true
		}
	}
	return false
}

// customFor returns the custom plugin for a plugin of an installed OBS:
// an existing custom plugin that provides the module, or a new one with
// the plugin's files. When the OBS log shows that the module was loaded,
// that is recorded for the OBS version of the installation.
func (s *Service) customFor(p sysobs.Plugin, platform string, inst sysobs.Installation) (plugin.Custom, error) {
	if list, err := s.Custom.List(); err == nil {
		for _, c := range list {
			mods, _ := c.Modules(platform)
			for _, m := range mods {
				if strings.EqualFold(m.Module, p.Module) {
					return c, nil
				}
			}
		}
	}
	c, err := s.Custom.Create(p.Module, p.Source)
	if err != nil {
		return c, err
	}
	for from, rel := range p.Files {
		dst := filepath.Join(c.FilesDir(), rel)
		fi, err := os.Stat(from)
		if err != nil {
			continue
		}
		if fi.IsDir() {
			err = fsutil.CopyDir(from, dst)
		} else {
			err = fsutil.CopyFile(from, dst)
		}
		if err != nil {
			_ = s.Custom.Remove(c.ID)
			return c, err
		}
	}
	if v, err := obsver.Parse(inst.Version); err == nil && p.Loaded {
		_ = s.Custom.Record(c.ID, v, true)
	}
	return s.Custom.Get(c.ID)
}
