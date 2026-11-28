package obsconfig

import (
	"os"
	"path/filepath"
	"strings"
)

// Current returns the profile and scene collection that OBS had active when
// it was last closed. OBS 31 moved these settings from global.ini to
// user.ini; both files are consulted.
func (r Root) Current() (profile, collection string) {
	for _, f := range []string{"user.ini", "global.ini"} {
		p := filepath.Join(string(r), f)
		if profile == "" {
			profile = readIniValue(p, "Basic", "Profile")
		}
		if collection == "" {
			collection = readIniValue(p, "Basic", "SceneCollection")
		}
	}
	return profile, collection
}

// importDirs are the parts of an OBS configuration copied by CopyFrom.
// Logs, crash dumps, caches and machine specific global settings are left
// out on purpose.
var importDirs = []string{
	filepath.Join("basic", "profiles"),
	filepath.Join("basic", "scenes"),
	"plugin_config",
}

// CopyFrom copies profiles, scene collections and plugin settings from src
// into r. Existing entries in r with the same file names are overwritten,
// so this is meant for empty targets (first run).
func (r Root) CopyFrom(src Root) error {
	for _, d := range importDirs {
		from := filepath.Join(string(src), d)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if err := copyTree(from, filepath.Join(string(r), d)); err != nil {
			return err
		}
	}
	return nil
}

// MergeResult reports what MergeFrom did.
type MergeResult struct {
	// Profiles and Collections list the copied entries by folder or file
	// name; Skipped lists entries that already existed in the target and
	// were left untouched.
	Profiles    []string
	Collections []string
	Skipped     []string
}

// MergeFrom copies profiles, scene collections and plugin settings from src
// into r without replacing anything: profiles whose folder and scene
// collections whose file already exist in r are skipped, as are existing
// plugin settings files. It is used to import an installed OBS into a data
// folder that may already contain profiles.
func (r Root) MergeFrom(src Root) (MergeResult, error) {
	var res MergeResult
	profiles := filepath.Join(string(src), "basic", "profiles")
	if entries, err := os.ReadDir(profiles); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dst := filepath.Join(string(r), "basic", "profiles", e.Name())
			if _, err := os.Stat(dst); err == nil {
				res.Skipped = append(res.Skipped, e.Name())
				continue
			}
			if err := copyTree(filepath.Join(profiles, e.Name()), dst); err != nil {
				return res, err
			}
			res.Profiles = append(res.Profiles, e.Name())
		}
	}
	scenes := filepath.Join(string(src), "basic", "scenes")
	if entries, err := os.ReadDir(scenes); err == nil {
		if err := os.MkdirAll(filepath.Join(string(r), "basic", "scenes"), 0o755); err != nil {
			return res, err
		}
		root, err := os.OpenRoot(scenes)
		if err != nil {
			return res, err
		}
		defer root.Close()
		for _, e := range entries {
			if !e.Type().IsRegular() || !strings.EqualFold(filepath.Ext(e.Name()), ".json") {
				continue
			}
			dst := filepath.Join(string(r), "basic", "scenes", e.Name())
			if _, err := os.Stat(dst); err == nil {
				res.Skipped = append(res.Skipped, e.Name())
				continue
			}
			if err := copyFromRoot(root, e.Name(), dst); err != nil {
				return res, err
			}
			res.Collections = append(res.Collections, e.Name())
		}
	}
	cfg := filepath.Join(string(src), "plugin_config")
	if _, err := os.Stat(cfg); err == nil {
		if err := copyTreeKeep(cfg, filepath.Join(string(r), "plugin_config")); err != nil {
			return res, err
		}
	}
	return res, nil
}
