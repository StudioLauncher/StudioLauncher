// Package bundle exports and imports launch profiles as single files.
//
// A bundle is a ZIP archive, optionally encrypted with age (see crypt.go):
//
//	manifest.json                             format, profile, plugin ids
//	obs-studio/basic/profiles/<dir>/...       the OBS profile
//	obs-studio/basic/scenes/<file>.json       one or more scene collections
//	assets/...                                the space's assets directory
//	assets/external/<hash>/<name>             media referenced from elsewhere
//
// All media paths inside the scene collections are rewritten to the
// placeholder assets.Token on export and to the importing space's assets
// directory on import, so that collections work on every computer. Media
// in the media folders registered for the space (space.Meta.MediaFolders)
// are not packed; their paths stay as they are and the folders are listed
// in the manifest, so that the importing space registers them as well.
// With ExportOptions.SkipExternal the same applies to all other media
// outside the assets directory.
//
// Plugins are referenced by catalog id only; the importing launcher
// downloads them itself. This keeps bundles small and ensures binaries are
// always verified against the catalog checksums.
package bundle

import (
	"archive/zip"
	"bufio"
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
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/archive"
	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// File format identifiers.
const (
	FormatName    = "studiolauncher-profile"
	FormatVersion = 1
	// Extension is used for encrypted and unencrypted bundles alike; the
	// content is detected from the file header.
	Extension = ".slprofile"
)

// Manifest describes a bundle.
type Manifest struct {
	Format        string          `json:"format"`
	FormatVersion int             `json:"format_version"`
	Created       time.Time       `json:"created"`
	AppVersion    string          `json:"app_version"`
	OBSVersion    string          `json:"obs_version,omitempty"`
	Profile       ManifestProfile `json:"profile"`
	// MediaFolders are the registered media folders that the exported
	// scene collections use; their media are not part of the bundle.
	MediaFolders []string `json:"media_folders,omitempty"`
}

// ManifestProfile is the exported launch profile.
type ManifestProfile struct {
	Name            string   `json:"name"`
	OBSProfile      string   `json:"obs_profile"`
	ProfileDir      string   `json:"profile_dir"`
	SceneCollection string   `json:"scene_collection"`
	Collections     []string `json:"collections"`
	Plugins         []string `json:"plugins"`
}

// ExportOptions controls Export.
type ExportOptions struct {
	Space   space.Space
	Profile space.Profile
	// Collections lists additional scene collections (display names) to
	// include. The profile's own collection is always included.
	Collections []string
	OBSVersion  string
	AppVersion  string
	// Key enables encryption. A nil key writes an unencrypted ZIP file.
	Key *Key
	// SkipExternal leaves media outside the assets directory out of the
	// bundle; their paths stay as they are.
	SkipExternal bool
}

// Summary reports what an export contained.
type Summary struct {
	Collections   int
	AssetFiles    int
	ExternalFiles int
	// Missing lists referenced media that did not exist on disk.
	Missing []string
	// MediaFolders are the registered media folders the collections use
	// and Skipped the number of other media left out (SkipExternal); both
	// are referenced but not packed.
	MediaFolders []string
	Skipped      int
}

// Export writes the bundle to w.
func Export(w io.Writer, opt ExportOptions) (Summary, error) {
	var sum Summary
	root := opt.Space.OBS()
	prof, ok := root.FindProfile(opt.Profile.OBSProfile)
	if !ok {
		return sum, fmt.Errorf("OBS profile %q not found", opt.Profile.OBSProfile)
	}
	names := uniqueStrings(append([]string{opt.Profile.SceneCollection}, opt.Collections...))

	out := w
	var enc io.WriteCloser
	if opt.Key != nil {
		var err error
		if enc, err = encryptWriter(w, *opt.Key); err != nil {
			return sum, err
		}
		out = enc
	}
	bw := bufio.NewWriterSize(out, 1<<20)
	zw := archive.NewWriter(bw)

	m := Manifest{
		Format: FormatName, FormatVersion: FormatVersion, Created: time.Now().UTC(),
		AppVersion: opt.AppVersion, OBSVersion: opt.OBSVersion,
		Profile: ManifestProfile{
			Name: opt.Profile.Name, OBSProfile: prof.Name, ProfileDir: filepath.Base(prof.Dir),
			SceneCollection: opt.Profile.SceneCollection, Collections: names, Plugins: opt.Profile.Plugins,
		},
	}
	if err := addTree(zw, prof.Dir, "obs-studio/basic/profiles/"+filepath.Base(prof.Dir)); err != nil {
		return sum, err
	}

	assetsDir := opt.Space.AssetsDir()
	external := map[string]string{} // source path -> bundle path
	folders := map[string]bool{}    // registered media folders in use
	skipped := map[string]bool{}    // media left out (SkipExternal)
	toToken := assets.Rebase(assetsDir, assets.Token)
	for _, name := range names {
		col, ok := root.FindSceneCollection(name)
		if !ok {
			return sum, fmt.Errorf("scene collection %q not found", name)
		}
		doc, err := assets.Load(col.File)
		if err != nil {
			return sum, err
		}
		assets.Transform(doc, func(s string) (string, bool) {
			if !assets.LooksLikePath(s) {
				return s, false
			}
			if assets.Within(s, assetsDir) {
				return toToken(s)
			}
			if f := mediaFolder(opt.Space.Meta.MediaFolders, s); f != "" {
				folders[f] = true
				return s, false
			}
			src := filepath.FromSlash(s)
			if _, err := os.Stat(src); err != nil {
				sum.Missing = append(sum.Missing, s)
				return s, false
			}
			if opt.SkipExternal {
				skipped[s] = true
				return s, false
			}
			if _, done := external[src]; !done {
				h := sha256.Sum256([]byte(s))
				external[src] = "external/" + hex.EncodeToString(h[:4]) + "/" + filepath.Base(src)
			}
			return assets.Token + "/" + external[src], true
		})
		var buf strings.Builder
		je := json.NewEncoder(&buf)
		je.SetEscapeHTML(false)
		je.SetIndent("", "    ")
		if err := je.Encode(doc); err != nil {
			return sum, err
		}
		if err := writeBytes(zw, "obs-studio/basic/scenes/"+filepath.Base(col.File), []byte(buf.String())); err != nil {
			return sum, err
		}
		sum.Collections++
	}

	for _, f := range opt.Space.Meta.MediaFolders {
		if folders[f] {
			sum.MediaFolders = append(sum.MediaFolders, f)
		}
	}
	sum.Skipped = len(skipped)
	m.MediaFolders = sum.MediaFolders
	// The manifest is written once the media folders in use are known.
	if err := writeJSON(zw, "manifest.json", m); err != nil {
		return sum, err
	}

	n, err := countFiles(assetsDir)
	if err != nil {
		return sum, err
	}
	sum.AssetFiles = n
	if err := addTree(zw, assetsDir, "assets"); err != nil {
		return sum, err
	}
	for src, dst := range external {
		fi, err := os.Stat(src)
		if err != nil {
			continue
		}
		if fi.IsDir() {
			err = addTree(zw, src, "assets/"+dst)
		} else {
			err = addFile(zw, src, "assets/"+dst)
		}
		if err != nil {
			return sum, err
		}
		sum.ExternalFiles++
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
	return sum, nil
}

func writeJSON(zw *zip.Writer, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeBytes(zw, name, data)
}

func writeBytes(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func addFile(zw *zip.Writer, src, name string) error {
	f, err := os.Open(src)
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
	hdr.Name = name
	hdr.Method = archive.Method(src, f, fi.Size())
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

func addTree(zw *zip.Writer, srcDir, prefix string) error {
	return filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		return addFile(zw, p, path.Join(prefix, filepath.ToSlash(rel)))
	})
}

func countFiles(dir string) (int, error) {
	n := 0
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			n++
		}
		return nil
	})
	return n, err
}

// mediaFolder returns the media folder of folders that contains ref, or "".
func mediaFolder(folders []string, ref string) string {
	for _, f := range folders {
		if assets.Within(ref, f) {
			return f
		}
	}
	return ""
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
