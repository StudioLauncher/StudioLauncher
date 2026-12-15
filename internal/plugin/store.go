package plugin

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/archive"
	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/nsis"
	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
)

// Installed describes a plugin in the local store.
type Installed struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Module      string    `json:"module"`
	Version     string    `json:"version"`
	Platform    string    `json:"platform"`
	OBSMin      string    `json:"obs_min,omitempty"`
	OBSMax      string    `json:"obs_max,omitempty"`
	SHA256      string    `json:"sha256"`
	InstalledAt time.Time `json:"installed_at"`
	// Dir is the store directory; it is not persisted.
	Dir string `json:"-"`
	// Bin and Data override the store layout for plugins outside the
	// store (see LocalPlugins).
	Bin  string `json:"-"`
	Data string `json:"-"`
}

// BinDir is the directory containing the module binary.
func (p Installed) BinDir() string {
	if p.Bin != "" {
		return p.Bin
	}
	return filepath.Join(p.Dir, "bin")
}

// DataDir is the directory with locale files and resources.
func (p Installed) DataDir() string {
	if p.Data != "" {
		return p.Data
	}
	return filepath.Join(p.Dir, "data")
}

// Compatible reports whether the plugin may be loaded by OBS version v.
func (p Installed) Compatible(v obsver.Version) bool { return v.InRange(p.OBSMin, p.OBSMax) }

// Store is the local plugin directory.
type Store struct {
	Root      string
	Downloads string
	HTTP      *http.Client
	UserAgent string
}

// BinaryExtension returns the module file extension for a platform.
func BinaryExtension(platform string) string {
	switch platform {
	case PlatformWindowsX64, PlatformWindowsARM64:
		return ".dll"
	default:
		return ".so"
	}
}

// variant names the store directory of an artifact below <id>/<version>.
// Artifacts restricted to an OBS range get their own directory, because
// some authors publish one build of the same version per OBS generation.
func variant(a Artifact) string {
	if a.OBSMin == "" && a.OBSMax == "" {
		return a.Platform
	}
	clean := func(v string) string { return strings.NewReplacer("/", "", "\\", "", ".", "_").Replace(v) }
	return a.Platform + "+obs" + clean(a.OBSMin) + "-" + clean(a.OBSMax)
}

func (s Store) dir(id, version string, a Artifact) string {
	return filepath.Join(s.Root, id, version, variant(a))
}

// List returns all installed plugins for platform, newest version first.
func (s Store) List(platform string) ([]Installed, error) {
	pattern := filepath.Join(s.Root, "*", "*", "*", "plugin.json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	var out []Installed
	for _, m := range matches {
		var p Installed
		if err := jsonfile.Read(m, &p); err != nil {
			continue
		}
		if p.Platform != platform {
			continue
		}
		p.Dir = filepath.Dir(m)
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		vi, _ := obsver.Parse(out[i].Version)
		vj, _ := obsver.Parse(out[j].Version)
		return vj.Less(vi)
	})
	return out, nil
}

// Resolve returns the newest installed version of id that is compatible
// with obs.
func (s Store) Resolve(id, platform string, obs obsver.Version) (Installed, bool) {
	list, _ := s.List(platform)
	for _, p := range list {
		if p.ID == id && p.Compatible(obs) {
			return p, true
		}
	}
	return Installed{}, false
}

// ResolveVersion returns an installed build of the given version of id,
// preferring one that is compatible with obs.
func (s Store) ResolveVersion(id, platform, version string, obs obsver.Version) (Installed, bool) {
	list, _ := s.List(platform)
	var fallback *Installed
	for i, p := range list {
		if p.ID != id || p.Version != version {
			continue
		}
		if p.Compatible(obs) {
			return p, true
		}
		if fallback == nil {
			fallback = &list[i]
		}
	}
	if fallback != nil {
		return *fallback, true
	}
	return Installed{}, false
}

// Install downloads, verifies and normalises the archive of c. Installing an
// already present version is a no-op.
func (s Store) Install(ctx context.Context, c Candidate, progress download.Progress) (Installed, error) {
	a := c.Artifact
	if a.Format != FormatZip && a.Format != FormatNSIS {
		return Installed{}, fmt.Errorf("plugin %s: format %q cannot be installed into the store", c.Entry.ID, a.Format)
	}
	if len(a.SHA256) != 64 {
		return Installed{}, fmt.Errorf("plugin %s: refusing download without sha256", c.Entry.ID)
	}
	final := s.dir(c.Entry.ID, c.Release.Version, a)
	if _, err := os.Stat(filepath.Join(final, "plugin.json")); err == nil {
		var p Installed
		if err := jsonfile.Read(filepath.Join(final, "plugin.json"), &p); err == nil {
			p.Dir = final
			return p, nil
		}
	}

	if err := os.MkdirAll(s.Downloads, 0o755); err != nil {
		return Installed{}, err
	}
	archivePath := filepath.Join(s.Downloads, fmt.Sprintf("plugin-%s-%s-%s%s", c.Entry.ID, c.Release.Version, variant(a), path.Ext(a.URL)))
	sum, err := download.File(ctx, a.URL, archivePath, download.Options{
		Client: s.HTTP, UserAgent: s.UserAgent, SHA256: a.SHA256, Progress: progress,
	})
	if err != nil {
		return Installed{}, err
	}
	defer os.Remove(archivePath)

	tmp, err := os.MkdirTemp(s.Root, ".install-*")
	if err != nil {
		return Installed{}, err
	}
	defer func() { _ = fsutil.RemoveTree(tmp) }()
	extracted := filepath.Join(tmp, "x")
	if err := Unpack(a.Format, archivePath, extracted); err != nil {
		return Installed{}, fmt.Errorf("plugin %s %s: %w", c.Entry.ID, c.Release.Version, err)
	}

	ext := BinaryExtension(a.Platform)
	var binDir, dataDir string
	if a.Layout != nil {
		binDir, dataDir, err = ExplicitLayout(extracted, *a.Layout, c.Entry.Module, ext)
	} else {
		binDir, dataDir, err = DetectLayout(extracted, c.Entry.Module, ext)
	}
	if err != nil {
		return Installed{}, fmt.Errorf("plugin %s %s: %w", c.Entry.ID, c.Release.Version, err)
	}

	staged := filepath.Join(tmp, "staged")
	if err := fsutil.CopyDir(binDir, filepath.Join(staged, "bin")); err != nil {
		return Installed{}, err
	}
	if dataDir != "" {
		if err := fsutil.CopyDir(dataDir, filepath.Join(staged, "data")); err != nil {
			return Installed{}, err
		}
	} else if err := os.MkdirAll(filepath.Join(staged, "data"), 0o755); err != nil {
		return Installed{}, err
	}

	obsMin, obsMax := c.Range()
	p := Installed{
		ID:          c.Entry.ID,
		Name:        c.Entry.Name,
		Module:      c.Entry.Module,
		Version:     c.Release.Version,
		Platform:    a.Platform,
		OBSMin:      obsMin,
		OBSMax:      obsMax,
		SHA256:      sum,
		InstalledAt: time.Now(),
	}
	if err := jsonfile.Write(filepath.Join(staged, "plugin.json"), p); err != nil {
		return Installed{}, err
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		return Installed{}, err
	}
	if err := fsutil.RemoveTree(final); err != nil {
		return Installed{}, err
	}
	if err := os.Rename(staged, final); err != nil {
		return Installed{}, err
	}
	p.Dir = final
	return p, nil
}

// Unpack extracts a downloaded artifact of format into dir: a ZIP archive
// completely, an NSIS installer with the files it would install into the
// OBS folder. Debug symbols (.pdb), which are large and not needed to run,
// are left out of installers. A ZIP archive whose only file is an NSIS
// installer is unpacked like that installer.
func Unpack(format, file, dir string) error {
	if format == FormatNSIS {
		return unpackNSIS(file, dir)
	}
	if err := archive.ExtractZip(file, dir); err != nil {
		return err
	}
	inner, ok, err := soleInstaller(dir)
	if err != nil || !ok {
		return err
	}
	// The installer is moved out of dir before its files are written
	// there.
	tmp := dir + ".installer.exe"
	if err := os.Rename(inner, tmp); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err := fsutil.RemoveTree(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return unpackNSIS(tmp, dir)
}

// soleInstaller returns the path of the only file below dir if that file is
// an NSIS installer (.exe).
func soleInstaller(dir string) (string, bool, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		if len(files) > 1 {
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil || len(files) != 1 || !strings.EqualFold(filepath.Ext(files[0]), ".exe") {
		return "", false, err
	}
	in, err := nsis.Open(files[0])
	if err != nil {
		// Another kind of program; the archive is used as it is.
		return "", false, nil
	}
	_ = in.Close()
	return files[0], true, nil
}

func unpackNSIS(file, dir string) error {
	in, err := nsis.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	n, err := in.Extract(dir, func(rel string) bool { return !strings.EqualFold(path.Ext(rel), ".pdb") })
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("the installer contains no files for the OBS folder")
	}
	return nil
}

// Remove deletes one installed plugin version.
func (s Store) Remove(p Installed) error {
	if p.Dir == "" {
		return errors.New("plugin has no directory")
	}
	rel, err := filepath.Rel(s.Root, p.Dir)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("plugin directory %s is outside the store", p.Dir)
	}
	if err := fsutil.RemoveTree(p.Dir); err != nil {
		return err
	}
	// Remove empty parent directories (<id>/<version>, <id>).
	for d := filepath.Dir(p.Dir); d != filepath.Clean(s.Root); d = filepath.Dir(d) {
		if err := os.Remove(d); err != nil && !errors.Is(err, fs.ErrNotExist) {
			break
		}
	}
	return nil
}
