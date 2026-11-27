// Package obsconfig reads and prepares an OBS Studio configuration directory.
//
// The launcher does not interpret OBS settings in depth. It only needs to
//
//   - list the OBS profiles (basic/profiles/<dir>/basic.ini) and scene
//     collections (basic/scenes/<file>.json) that exist,
//   - create an empty profile or scene collection when the user asks for a
//     new one, because OBS ignores --profile/--collection arguments that name
//     something that does not exist yet, and
//   - adjust the plugin manager state (OBS 32 and later).
//
// The type Root represents the "obs-studio" directory, i.e. the directory
// OBS itself calls its configuration directory.
package obsconfig

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Root is the path of an "obs-studio" configuration directory.
type Root string

// ProfilesDir returns the directory that contains one sub directory per
// OBS profile.
func (r Root) ProfilesDir() string { return filepath.Join(string(r), "basic", "profiles") }

// ScenesDir returns the directory that contains the scene collection files.
func (r Root) ScenesDir() string { return filepath.Join(string(r), "basic", "scenes") }

// Profile is an OBS profile (encoder, output and stream settings).
type Profile struct {
	Name string // display name from basic.ini
	Dir  string // absolute directory path
}

// SceneCollection is an OBS scene collection file.
type SceneCollection struct {
	Name string // display name stored inside the JSON document
	File string // absolute path of the JSON file
}

// Profiles lists the OBS profiles sorted by name.
func (r Root) Profiles() ([]Profile, error) {
	entries, err := os.ReadDir(r.ProfilesDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Profile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(r.ProfilesDir(), e.Name())
		name := readIniValue(filepath.Join(dir, "basic.ini"), "General", "Name")
		if name == "" {
			name = e.Name()
		}
		out = append(out, Profile{Name: name, Dir: dir})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// SceneCollections lists the scene collections sorted by name. Backup files
// written by OBS (*.bak, *.json.bak) are ignored.
func (r Root) SceneCollections() ([]SceneCollection, error) {
	entries, err := os.ReadDir(r.ScenesDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []SceneCollection
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".json") {
			continue
		}
		file := filepath.Join(r.ScenesDir(), e.Name())
		name := readCollectionName(file)
		if name == "" {
			name = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		}
		out = append(out, SceneCollection{Name: name, File: file})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// FindProfile returns the profile with the given display name.
func (r Root) FindProfile(name string) (Profile, bool) {
	ps, _ := r.Profiles()
	for _, p := range ps {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

// FindSceneCollection returns the collection with the given display name.
func (r Root) FindSceneCollection(name string) (SceneCollection, bool) {
	cs, _ := r.SceneCollections()
	for _, c := range cs {
		if c.Name == name {
			return c, true
		}
	}
	return SceneCollection{}, false
}

// EnsureProfile returns the profile named name and creates an empty one if it
// does not exist. OBS fills in defaults for every missing setting on first
// load, so a basic.ini that only carries the name is sufficient.
func (r Root) EnsureProfile(name string) (Profile, error) {
	if p, ok := r.FindProfile(name); ok {
		return p, nil
	}
	dir := uniquePath(filepath.Join(r.ProfilesDir(), SanitizeFileName(name)), "")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Profile{}, err
	}
	ini := fmt.Sprintf("[General]\nName=%s\n", name)
	if err := os.WriteFile(filepath.Join(dir, "basic.ini"), []byte(ini), 0o644); err != nil {
		return Profile{}, err
	}
	return Profile{Name: name, Dir: dir}, nil
}

// EnsureSceneCollection returns the collection named name and creates an
// empty one if it does not exist. OBS creates its default scene when a
// collection contains no scenes.
func (r Root) EnsureSceneCollection(name string) (SceneCollection, error) {
	if c, ok := r.FindSceneCollection(name); ok {
		return c, nil
	}
	if err := os.MkdirAll(r.ScenesDir(), 0o755); err != nil {
		return SceneCollection{}, err
	}
	file := uniquePath(filepath.Join(r.ScenesDir(), SanitizeFileName(name)), ".json")
	doc := map[string]any{
		"name":                  name,
		"current_scene":         "",
		"current_program_scene": "",
		"scene_order":           []any{},
		"sources":               []any{},
		"groups":                []any{},
		"transitions":           []any{},
	}
	data, err := json.MarshalIndent(doc, "", "    ")
	if err != nil {
		return SceneCollection{}, err
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return SceneCollection{}, err
	}
	return SceneCollection{Name: name, File: file}, nil
}

// Exists reports whether the root contains any OBS data.
func (r Root) Exists() bool {
	fi, err := os.Stat(filepath.Join(string(r), "basic")) //nolint:gosec // G703: r is a configuration directory chosen by the application, not untrusted input
	return err == nil && fi.IsDir()
}

// SanitizeFileName converts a display name into a file name that is valid on
// Windows and Linux. OBS applies a similar transformation; the exact result
// does not matter because names are always read from the files themselves.
func SanitizeFileName(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch {
		case strings.ContainsRune(`<>:"/\|?*`, r), r < 0x20:
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	s := strings.TrimRight(b.String(), ". ")
	if s == "" {
		s = "Untitled"
	}
	return s
}

func uniquePath(base, ext string) string {
	p := base + ext
	for i := 2; ; i++ {
		if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
			return p
		}
		p = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
}

func readCollectionName(file string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	// Only the top-level "name" member is needed. Decoding into a struct
	// with a single field skips the (potentially large) rest of the
	// document without allocating it.
	var doc struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(f).Decode(&doc); err != nil {
		return ""
	}
	return doc.Name
}

// readIniValue returns key from section in an OBS ini file. OBS writes these
// files with a UTF-8 byte order mark, which is stripped.
func readIniValue(file, section, key string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	current := ""
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			line = strings.TrimPrefix(line, "\ufeff")
			first = false
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = line[1 : len(line)-1]
			continue
		}
		if current != section {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
