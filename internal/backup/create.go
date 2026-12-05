package backup

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/StudioLauncher/StudioLauncher/internal/archive"
	"github.com/StudioLauncher/StudioLauncher/internal/assets"
)

// File format identifiers.
const (
	FormatName    = "studiolauncher-backup"
	FormatVersion = 1
	// Extension is used for backups without launcher executable.
	Extension = ".slbackup"
)

// Archive paths of the payload.
const (
	manifestName = "backup.json"
	stateName    = "state.json"
	spacePrefix  = "space/"
	obsPrefix    = "obs/"
	pluginPrefix = "plugins/"
	customPrefix = "custom-plugins/"
	versionsName = "versions.json"
)

// scryptWorkFactor is log2 of the scrypt cost for password protected
// backups. Passwords have far less entropy than the generated export keys,
// so the default of age (18) is used; decryption takes about a second.
const scryptWorkFactor = 18

// Manifest describes a backup. It is stored as backup.json in the payload.
type Manifest struct {
	Format        string    `json:"format"`
	FormatVersion int       `json:"format_version"`
	Created       time.Time `json:"created"`
	AppVersion    string    `json:"app_version"`
	// Platform is the operating system the backup was made on (GOOS).
	Platform string `json:"platform"`
	// SourceRoot is the data folder that was backed up.
	SourceRoot string `json:"source_root"`
	// AssetsRoot is the assets folder of the backed up space.
	AssetsRoot string `json:"assets_root"`
	// OBSVersions lists the OBS versions installed at backup time and
	// SelectedVersion the one chosen in the launcher.
	OBSVersions     []string `json:"obs_versions,omitempty"`
	SelectedVersion string   `json:"selected_version,omitempty"`
	// Runtimes is set when the downloaded OBS versions and plugins are
	// part of the backup. RuntimeDirs are their folders relative to the
	// data folder.
	Runtimes    bool     `json:"runtimes,omitempty"`
	RuntimeDirs []string `json:"runtime_dirs,omitempty"`
	Profiles    int      `json:"profiles"`
	Collections int      `json:"collections"`
	Files       int      `json:"files"`
	Bytes       int64    `json:"bytes"`
}

// Options control Create.
type Options struct {
	// Root is the data folder and SpaceDir the space to back up
	// (normally <Root>/spaces/default).
	Root     string
	SpaceDir string
	// StateFile is the launcher settings file to include.
	StateFile string
	// CustomPluginsDir holds the plugins provided by the user. They are
	// always included, because they cannot be downloaded again.
	CustomPluginsDir string
	// Runtimes includes the downloaded OBS versions and plugins. RuntimeDirs
	// are the OBS folders (relative to Root) and VersionsFile the registry
	// of installed versions.
	Runtimes     bool
	RuntimeDirs  []string
	VersionsFile string
	PluginsDir   string

	OBSVersions     []string
	SelectedVersion string
	AppVersion      string
	Profiles        int

	// Password enables encryption. An empty password writes an
	// unencrypted payload.
	Password string
	// Launcher is the launcher executable that is placed in front of the
	// payload. Empty writes a plain backup file.
	Launcher string
	// Progress receives the number of processed and total bytes.
	Progress func(done, total int64)
	// Context cancels the backup between two files.
	Context context.Context
	// MediaFolders are the media folders registered for the space. Their
	// media are not part of the backup; the paths stay as they are.
	MediaFolders []string
	// SkipExternal also leaves all other media outside the assets folder
	// out of the backup.
	SkipExternal bool
}

// Summary reports what a backup contains.
type Summary struct {
	Manifest Manifest
	// Missing lists referenced media that did not exist on disk.
	Missing []string
	// Skipped is the number of media left out with SkipExternal.
	Skipped int
	// Size is the size of the written file.
	Size int64
}

// Create writes a backup to dst. The file is written next to dst first and
// renamed when complete, so an interrupted backup never leaves a file that
// looks complete.
func Create(dst string, o Options) (Summary, error) {
	var sum Summary
	if o.Root == "" || o.SpaceDir == "" {
		return sum, errors.New("backup: root and space are required")
	}
	w := &walker{opt: o, scenes: filepath.Join(o.SpaceDir, "obs-config", "obs-studio", "basic", "scenes")}
	if err := w.plan(); err != nil {
		return sum, err
	}

	tmp := dst + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return sum, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()

	var offset int64
	if o.Launcher != "" {
		n, err := LauncherSize(o.Launcher)
		if err != nil {
			return sum, fmt.Errorf("read launcher: %w", err)
		}
		in, err := os.Open(o.Launcher)
		if err != nil {
			return sum, err
		}
		_, err = io.Copy(f, io.NewSectionReader(in, 0, n))
		_ = in.Close()
		if err != nil {
			return sum, err
		}
		offset = n
	}

	h := sha256.New()
	cw := &countingWriter{w: io.MultiWriter(f, h)}
	var out io.Writer = cw
	var enc io.WriteCloser
	if o.Password != "" {
		r, err := age.NewScryptRecipient(o.Password)
		if err != nil {
			return sum, err
		}
		r.SetWorkFactor(scryptWorkFactor)
		if enc, err = age.Encrypt(cw, r); err != nil {
			return sum, err
		}
		out = enc
	}
	bw := bufio.NewWriterSize(out, 1<<20)
	zw := archive.NewWriter(bw)
	if err := w.write(zw); err != nil {
		return sum, err
	}
	if err := zw.Close(); err != nil {
		return sum, err
	}
	if err := bw.Flush(); err != nil {
		return sum, err
	}
	if enc != nil {
		if err := enc.Close(); err != nil {
			return sum, err
		}
	}

	t := trailer{Version: trailerVersion, Offset: uint64(offset), Length: uint64(cw.n)}
	copy(t.Magic[:], trailerMagic)
	copy(t.Sum[:], h.Sum(nil))
	if o.Password != "" {
		t.Flags |= flagEncrypted
	}
	if _, err := f.Write(t.bytes()); err != nil {
		return sum, err
	}
	if err := f.Sync(); err != nil {
		return sum, err
	}
	if err := f.Close(); err != nil {
		return sum, err
	}
	mode := os.FileMode(0o600)
	if o.Launcher != "" {
		mode = 0o700
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return sum, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return sum, err
	}
	ok = true
	fi, _ := os.Stat(dst)
	if fi != nil {
		sum.Size = fi.Size()
	}
	sum.Manifest, sum.Missing, sum.Skipped = w.manifest, w.missing, len(w.skipped)
	return sum, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// item is one file of the payload.
type item struct {
	src  string
	name string
	size int64
	// scene marks scene collections, whose media paths are rewritten.
	scene bool
}

type walker struct {
	opt      Options
	scenes   string
	items    []item
	external map[string]string // source path -> archive path below assets
	skipped  map[string]bool   // media left out (Options.SkipExternal)
	missing  []string
	manifest Manifest
	total    int64
	done     int64
}

// plan collects the files and the external media before anything is
// written, so that progress can be reported against a known total.
func (w *walker) plan() error {
	o := w.opt
	assetsDir := filepath.Join(o.SpaceDir, "assets")
	w.external = map[string]string{}
	w.skipped = map[string]bool{}
	w.manifest = Manifest{
		Format: FormatName, FormatVersion: FormatVersion, Created: time.Now().UTC(),
		AppVersion: o.AppVersion, Platform: runtime.GOOS, SourceRoot: o.Root,
		AssetsRoot: assetsDir, OBSVersions: o.OBSVersions, SelectedVersion: o.SelectedVersion,
		Profiles: o.Profiles,
	}
	skip := filepath.Join(o.SpaceDir, "xdg", "cache")
	err := w.addTree(o.SpaceDir, spacePrefix, func(p string) bool { return p == skip })
	if err != nil {
		return err
	}
	// External media referenced by scene collections are copied below the
	// assets folder of the backup.
	for _, it := range w.items {
		if !it.scene {
			continue
		}
		w.manifest.Collections++
		doc, err := assets.Load(it.src)
		if err != nil {
			return fmt.Errorf("read scene collection %s: %w", filepath.Base(it.src), err)
		}
		for _, ref := range assets.References(doc) {
			if assets.Within(ref, assetsDir) || inFolders(o.MediaFolders, ref) {
				continue
			}
			src := filepath.FromSlash(ref)
			if _, done := w.external[src]; done || w.skipped[ref] {
				continue
			}
			fi, err := os.Stat(src)
			if err != nil {
				w.missing = append(w.missing, ref)
				continue
			}
			if o.SkipExternal {
				w.skipped[ref] = true
				continue
			}
			h := sha256.Sum256([]byte(ref))
			rel := "external/" + hex.EncodeToString(h[:4]) + "/" + filepath.Base(src)
			w.external[src] = rel
			if fi.IsDir() {
				if err := w.addTree(src, spacePrefix+"assets/"+rel+"/", nil); err != nil {
					return err
				}
			} else {
				w.items = append(w.items, item{src: src, name: spacePrefix + "assets/" + rel, size: fi.Size()})
			}
		}
	}
	if o.CustomPluginsDir != "" {
		if err := w.addTree(o.CustomPluginsDir, customPrefix, nil); err != nil {
			return err
		}
	}
	if o.StateFile != "" {
		if fi, err := os.Stat(o.StateFile); err == nil {
			w.items = append(w.items, item{src: o.StateFile, name: stateName, size: fi.Size()})
		}
	}
	if o.Runtimes {
		w.manifest.Runtimes = true
		for _, d := range o.RuntimeDirs {
			if err := w.addTree(filepath.Join(o.Root, d), obsPrefix+filepath.ToSlash(d)+"/", nil); err != nil {
				return err
			}
			w.manifest.RuntimeDirs = append(w.manifest.RuntimeDirs, filepath.ToSlash(d))
		}
		if o.VersionsFile != "" {
			if fi, err := os.Stat(o.VersionsFile); err == nil {
				w.items = append(w.items, item{src: o.VersionsFile, name: versionsName, size: fi.Size()})
			}
		}
		if o.PluginsDir != "" {
			if err := w.addTree(o.PluginsDir, pluginPrefix, nil); err != nil {
				return err
			}
		}
	}
	for _, it := range w.items {
		w.total += it.size
		w.manifest.Files++
	}
	w.manifest.Bytes = w.total
	return nil
}

// inFolders reports whether ref lies in one of the folders.
func inFolders(folders []string, ref string) bool {
	for _, f := range folders {
		if assets.Within(ref, f) {
			return true
		}
	}
	return false
}

func (w *walker) addTree(dir, prefix string, skip func(string) bool) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == dir {
			return nil
		}
		if err != nil {
			return err
		}
		if skip != nil && skip(p) {
			return filepath.SkipDir
		}
		// Links (for example a junction left behind by a crashed OBS
		// session) are not followed.
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		name := path.Join(prefix, filepath.ToSlash(rel))
		scene := filepath.Dir(p) == w.scenes && strings.EqualFold(filepath.Ext(p), ".json")
		w.items = append(w.items, item{src: p, name: name, size: fi.Size(), scene: scene})
		return nil
	})
}

func (w *walker) write(zw *zip.Writer) error {
	data, err := json.MarshalIndent(w.manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := writeBytes(zw, manifestName, data, time.Now()); err != nil {
		return err
	}
	assetsDir := filepath.Join(w.opt.SpaceDir, "assets")
	toToken := assets.Rebase(assetsDir, assets.Token)
	for _, it := range w.items {
		if ctx := w.opt.Context; ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		if it.scene {
			if err := w.writeScene(zw, it, assetsDir, toToken); err != nil {
				return err
			}
		} else if err := w.writeFile(zw, it); err != nil {
			return err
		}
		w.done += it.size
		if w.opt.Progress != nil {
			w.opt.Progress(w.done, w.total)
		}
	}
	return nil
}

// writeScene stores a scene collection with every media path rewritten to
// assets.Token, so that the restore can point it to the new assets folder.
func (w *walker) writeScene(zw *zip.Writer, it item, assetsDir string, toToken func(string) (string, bool)) error {
	doc, err := assets.Load(it.src)
	if err != nil {
		return err
	}
	assets.Transform(doc, func(s string) (string, bool) {
		if !assets.LooksLikePath(s) {
			return s, false
		}
		if assets.Within(s, assetsDir) {
			return toToken(s)
		}
		if rel, ok := w.external[filepath.FromSlash(s)]; ok {
			return assets.Token + "/" + rel, true
		}
		return s, false
	})
	var buf strings.Builder
	je := json.NewEncoder(&buf)
	je.SetEscapeHTML(false)
	je.SetIndent("", "    ")
	if err := je.Encode(doc); err != nil {
		return err
	}
	fi, err := os.Stat(it.src)
	if err != nil {
		return err
	}
	return writeBytes(zw, it.name, []byte(buf.String()), fi.ModTime())
}

func (w *walker) writeFile(zw *zip.Writer, it item) error {
	f, err := os.Open(it.src)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(fi)
	if err != nil {
		return err
	}
	hdr.Name = it.name
	hdr.Method = archive.Method(it.src, f, fi.Size())
	zf, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(zf, f)
	return err
}

func writeBytes(zw *zip.Writer, name string, data []byte, mod time.Time) error {
	zf, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: mod})
	if err != nil {
		return err
	}
	_, err = zf.Write(data)
	return err
}
