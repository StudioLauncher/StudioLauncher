package plugin

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// CustomIDPrefix marks plugins that the user provides.
const CustomIDPrefix = "custom:"

// Custom is a plugin provided by the user: files placed into a folder of
// the launcher, for plugins that are not in the catalog. StudioLauncher
// cannot verify custom plugins and does not know which OBS versions they
// support. Instead it loads them with every OBS version and records, from
// the OBS log of each session, whether OBS actually loaded them (Results).
// That record is what the user interface shows when the OBS version
// changes.
//
// Layout below the custom plugin store:
//
//	<id>/plugin.json   name, origin, load results
//	<id>/files/        the plugin files, in any of the layouts OBS uses
type Custom struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	// Origin describes where the files came from (for example an imported
	// OBS installation); informational.
	Origin string `json:"origin,omitempty"`
	// Results maps OBS versions to whether OBS loaded every module of the
	// plugin in the last session with that version.
	Results map[string]bool `json:"results,omitempty"`

	// Dir is the folder of the plugin; it is not persisted.
	Dir string `json:"-"`
}

// FilesDir is the folder the user places the plugin files into.
func (c Custom) FilesDir() string { return filepath.Join(c.Dir, "files") }

// Key is the identifier used in launch profiles.
func (c Custom) Key() string { return CustomIDPrefix + c.ID }

// Modules returns the OBS modules found in the plugin files, prepared for
// the launch plugin tree.
func (c Custom) Modules(platform string) ([]Installed, error) {
	found, err := FindModules(c.FilesDir(), platform)
	if err != nil {
		return nil, err
	}
	var out []Installed
	for _, name := range SortedModules(found) {
		bin, data, err := DetectLayout(c.FilesDir(), name, BinaryExtension(platform))
		if err != nil {
			return nil, err
		}
		if data == "" {
			// No data folder: point to one that does not exist, so that the
			// plugin tree gets an empty one.
			data = filepath.Join(c.Dir, ".no-data")
		}
		out = append(out, Installed{
			ID: c.Key(), Name: c.Name, Module: name, Platform: platform,
			Dir: c.Dir, Bin: bin, Data: data,
		})
	}
	return out, nil
}

// Result reports what is known about the plugin and OBS version v: whether
// it was used with v at all, and if so whether OBS loaded it.
func (c Custom) Result(v obsver.Version) (known, loaded bool) {
	loaded, known = c.Results[v.String()]
	return known, loaded
}

// LastLoaded returns the newest OBS version that loaded the plugin, or "".
func (c Custom) LastLoaded() string {
	var best obsver.Version
	for s, ok := range c.Results {
		if v, err := obsver.Parse(s); ok && err == nil && best.Less(v) {
			best = v
		}
	}
	return best.String()
}

// CustomStore manages the custom plugins below Root.
type CustomStore struct{ Root string }

func (s CustomStore) metaFile(dir string) string { return filepath.Join(dir, "plugin.json") }

// List returns all custom plugins, sorted by name.
func (s CustomStore) List() ([]Custom, error) {
	entries, err := os.ReadDir(s.Root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Custom
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if c, err := s.Get(e.Name()); err == nil {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// Get returns the custom plugin with the given id (without prefix).
func (s CustomStore) Get(id string) (Custom, error) {
	if id == "" || strings.ContainsAny(id, `/\.`) {
		return Custom{}, fmt.Errorf("invalid custom plugin id %q", id)
	}
	dir := filepath.Join(s.Root, id)
	var c Custom
	if err := jsonfile.Read(s.metaFile(dir), &c); err != nil {
		return Custom{}, err
	}
	c.ID, c.Dir = id, dir
	return c, nil
}

// Create adds an empty custom plugin named name.
func (s CustomStore) Create(name, origin string) (Custom, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Custom{}, errors.New("a custom plugin needs a name")
	}
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return Custom{}, err
	}
	id := slug(name) + "-" + hex.EncodeToString(b[:])
	c := Custom{ID: id, Name: name, Created: time.Now().UTC(), Origin: origin, Dir: filepath.Join(s.Root, id)}
	if err := os.MkdirAll(c.FilesDir(), 0o755); err != nil {
		return Custom{}, err
	}
	return c, s.save(c)
}

func (s CustomStore) save(c Custom) error { return jsonfile.Write(s.metaFile(c.Dir), c) }

// Rename changes the display name.
func (s CustomStore) Rename(id, name string) error {
	c, err := s.Get(id)
	if err != nil {
		return err
	}
	if name = strings.TrimSpace(name); name == "" {
		return errors.New("a custom plugin needs a name")
	}
	c.Name = name
	return s.save(c)
}

// Remove deletes a custom plugin and its files.
func (s CustomStore) Remove(id string) error {
	c, err := s.Get(id)
	if err != nil {
		return err
	}
	return fsutil.RemoveTree(c.Dir)
}

// Record stores whether OBS version v loaded the plugin.
func (s CustomStore) Record(id string, v obsver.Version, loaded bool) error {
	c, err := s.Get(id)
	if err != nil {
		return err
	}
	if c.Results == nil {
		c.Results = map[string]bool{}
	}
	c.Results[v.String()] = loaded
	return s.save(c)
}

// slug turns a name into a short folder name.
func slug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if b.Len() >= 32 {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "plugin"
	}
	return out
}
