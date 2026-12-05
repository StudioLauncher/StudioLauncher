// Package space manages user spaces.
//
// A space bundles everything that belongs to one person using the launcher:
// the OBS configuration directory, the assets directory and the list of
// launch profiles. The computer's regular user owns the space "default".
// Guests get a temporary space each; it can be exported and deleted when
// the guest is done, which leaves no OBS data of the guest on the machine.
//
// Directory structure of a space:
//
//	<space>/space.json      metadata (kind, creation time, last assets root)
//	<space>/profiles.json   launch profiles
//	<space>/obs-config/     OBS configuration root; contains "obs-studio"
//	<space>/assets/         media referenced by scene collections
//	<space>/backups/        configuration snapshots taken before upgrades
//	<space>/xdg/            private XDG data/cache dirs used on Linux
package space

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
)

// Kind distinguishes the owner's space from guest spaces.
type Kind string

const (
	// KindUser is the space of the computer's regular user.
	KindUser Kind = "user"
	// KindGuest is a temporary space for a visitor.
	KindGuest Kind = "guest"
)

// DefaultID is the identifier of the regular user's space.
const DefaultID = "default"

// Meta is persisted in space.json.
type Meta struct {
	Kind    Kind      `json:"kind"`
	Created time.Time `json:"created"`
	// Label is a human readable name, e.g. the file a guest imported.
	Label string `json:"label,omitempty"`
	// AssetsRoot is the absolute assets directory that scene collections
	// referenced at the end of the last launch. It is compared with the
	// current location before every launch (see package assets).
	AssetsRoot string `json:"assets_root,omitempty"`
	// LastOBSVersion is the OBS version that was started last in this
	// space. Starting a newer version triggers a configuration backup.
	LastOBSVersion string `json:"last_obs_version,omitempty"`
	// MediaFolders are folders with media that stay where they are: they
	// are not collected into the assets folder and not packed into exports
	// and backups (see package launch).
	MediaFolders []string `json:"media_folders,omitempty"`
}

// Space is an opened space directory.
type Space struct {
	ID   string
	Root string
	Meta Meta
}

// Profile is a launch profile: the combination of an OBS profile, a scene
// collection and a set of plugins that is started together.
type Profile struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	OBSProfile      string   `json:"obs_profile"`
	SceneCollection string   `json:"scene_collection"`
	Plugins         []string `json:"plugins"`
	// PluginVersions pins plugins (by id) to a release chosen by the user.
	// Plugins without an entry use the newest release that the catalog
	// lists as compatible with the started OBS version.
	PluginVersions map[string]string `json:"plugin_versions,omitempty"`
	// DisabledLocal lists plugins installed system wide by other software
	// (for example the Stream Deck software) that this profile does not
	// load. Such plugins are loaded by default.
	DisabledLocal []string `json:"disabled_local_plugins,omitempty"`
	// OBSVersion pins the profile to an OBS version: selecting the profile
	// selects this version for the start. Empty means the version chosen
	// in the main window.
	OBSVersion string `json:"obs_version,omitempty"`
	// LastOBSVersion is the OBS version the profile was last started with.
	LastOBSVersion string `json:"last_obs_version,omitempty"`
	// StartOBSVersion is the version a profile that is not pinned starts
	// with: the version of its last start, or a newer one installed as an
	// update since then. Selecting the profile selects this version.
	StartOBSVersion string    `json:"start_obs_version,omitempty"`
	Created         time.Time `json:"created"`
	LastUsed        time.Time `json:"last_used,omitzero"`
}

// StartVersion returns the OBS version selecting the profile selects: the
// pinned version, otherwise the remembered one. It is empty for profiles
// that were never started.
func (p Profile) StartVersion() string {
	switch {
	case p.OBSVersion != "":
		return p.OBSVersion
	case p.StartOBSVersion != "":
		return p.StartOBSVersion
	}
	return p.LastOBSVersion
}

// FollowUpdate makes v the start version of every profile in ps that is
// not set to a fixed version, after v was installed as the newest version.
// It reports whether a profile changed.
func FollowUpdate(ps []Profile, v string) bool {
	changed := false
	for i := range ps {
		if ps[i].OBSVersion == "" && ps[i].StartOBSVersion != v {
			ps[i].StartOBSVersion = v
			changed = true
		}
	}
	return changed
}

// LocalEnabled reports whether the system wide plugin id is loaded.
func (p Profile) LocalEnabled(id string) bool {
	for _, d := range p.DisabledLocal {
		if d == id {
			return false
		}
	}
	return true
}

type profilesFile struct {
	Version  int       `json:"version"`
	Profiles []Profile `json:"profiles"`
}

// ConfigDir is the OBS configuration root handed to OBS (portable "config"
// directory on Windows, XDG_CONFIG_HOME on Linux).
func (s Space) ConfigDir() string { return filepath.Join(s.Root, "obs-config") }

// OBS returns the "obs-studio" directory inside ConfigDir.
func (s Space) OBS() obsconfig.Root {
	return obsconfig.Root(filepath.Join(s.ConfigDir(), "obs-studio"))
}

// AssetsDir is the directory for media referenced by scene collections.
func (s Space) AssetsDir() string { return filepath.Join(s.Root, "assets") }

// BackupsDir holds configuration snapshots taken before OBS upgrades.
func (s Space) BackupsDir() string { return filepath.Join(s.Root, "backups") }

// XDGDir is a private directory used as XDG data/cache home on Linux so
// that OBS does not write into the regular user's directories.
func (s Space) XDGDir() string { return filepath.Join(s.Root, "xdg") }

// IsGuest reports whether s is a guest space.
func (s Space) IsGuest() bool { return s.Meta.Kind == KindGuest }

func (s Space) metaFile() string     { return filepath.Join(s.Root, "space.json") }
func (s Space) profilesFile() string { return filepath.Join(s.Root, "profiles.json") }

// SaveMeta persists s.Meta.
func (s Space) SaveMeta() error { return jsonfile.Write(s.metaFile(), s.Meta) }

// LoadProfiles returns the launch profiles of the space.
func (s Space) LoadProfiles() ([]Profile, error) {
	var f profilesFile
	if err := jsonfile.ReadOptional(s.profilesFile(), &f); err != nil {
		return nil, err
	}
	return f.Profiles, nil
}

// SaveProfiles replaces the launch profiles of the space.
func (s Space) SaveProfiles(ps []Profile) error {
	return jsonfile.Write(s.profilesFile(), profilesFile{Version: 1, Profiles: ps})
}

// NewProfile returns a profile with a fresh identifier.
func NewProfile(name, obsProfile, collection string) Profile {
	return Profile{
		ID:              NewID(),
		Name:            name,
		OBSProfile:      obsProfile,
		SceneCollection: collection,
		Plugins:         []string{},
		Created:         time.Now(),
	}
}

func (s Space) ensureDirs() error {
	for _, d := range []string{s.ConfigDir(), string(s.OBS()), s.AssetsDir(), s.XDGDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// Store manages the spaces below one directory.
type Store struct{ Dir string }

// Default opens (and on first use creates) the regular user's space.
func (st Store) Default() (Space, error) {
	sp, err := st.Open(DefaultID)
	if err == nil {
		return sp, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return Space{}, err
	}
	return st.create(DefaultID, Meta{Kind: KindUser, Created: time.Now()})
}

// NewGuest creates a new, empty guest space.
func (st Store) NewGuest(label string) (Space, error) {
	id := "guest-" + time.Now().Format("20060102-150405") + "-" + NewID()[:4]
	return st.create(id, Meta{Kind: KindGuest, Created: time.Now(), Label: label})
}

func (st Store) create(id string, m Meta) (Space, error) {
	sp := Space{ID: id, Root: filepath.Join(st.Dir, id), Meta: m}
	if err := sp.ensureDirs(); err != nil {
		return Space{}, err
	}
	if err := sp.SaveMeta(); err != nil {
		return Space{}, err
	}
	return sp, nil
}

// Open opens an existing space by identifier.
func (st Store) Open(id string) (Space, error) {
	if id == "" || strings.ContainsAny(id, `/\`) || id == "." || id == ".." {
		return Space{}, fmt.Errorf("invalid space id %q", id)
	}
	sp := Space{ID: id, Root: filepath.Join(st.Dir, id)}
	if err := jsonfile.Read(sp.metaFile(), &sp.Meta); err != nil {
		return Space{}, err
	}
	if err := sp.ensureDirs(); err != nil {
		return Space{}, err
	}
	return sp, nil
}

// Guests lists existing guest spaces, oldest first. Guest spaces that still
// exist at startup belong to sessions that were not cleaned up (for example
// after a crash) and are offered for removal.
func (st Store) Guests() ([]Space, error) {
	entries, err := os.ReadDir(st.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Space
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "guest-") {
			continue
		}
		sp, err := st.Open(e.Name())
		if err != nil || !sp.IsGuest() {
			continue
		}
		out = append(out, sp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Meta.Created.Before(out[j].Meta.Created) })
	return out, nil
}

// Remove deletes a guest space and all of its content. The regular user's
// space cannot be removed through this method.
func (st Store) Remove(sp Space) error {
	if !sp.IsGuest() || sp.ID == DefaultID {
		return errors.New("only guest spaces can be removed")
	}
	if filepath.Dir(sp.Root) != filepath.Clean(st.Dir) {
		return fmt.Errorf("space %s is outside of %s", sp.Root, st.Dir)
	}
	return fsutil.RemoveTree(sp.Root)
}

// NewID returns a random 16 character hexadecimal identifier.
func NewID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail on supported platforms.
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
