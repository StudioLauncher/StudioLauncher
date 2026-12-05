package bundle

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/obsconfig"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// Limits protect against malformed or malicious bundles.
const (
	maxEntries      = 100_000
	maxTotalBytes   = 32 << 30 // 32 GiB of extracted data
	maxMetadataSize = 64 << 20 // manifest, ini and JSON files
)

// ErrNotBundle is returned for files that are not StudioLauncher bundles.
var ErrNotBundle = errors.New("the file is not a StudioLauncher profile")

// ErrKeyRequired is returned when an encrypted bundle is opened without key.
var ErrKeyRequired = errors.New("the file is encrypted; a key is required")

// Probe reports whether the bundle at p is encrypted.
func Probe(p string) (encrypted bool, err error) {
	f, err := os.Open(p)
	if err != nil {
		return false, err
	}
	defer f.Close()
	head := make([]byte, 32)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	switch {
	case IsEncrypted(head):
		return true, nil
	case bytes.HasPrefix(head, []byte("PK\x03\x04")):
		return false, nil
	default:
		return false, ErrNotBundle
	}
}

// ImportResult describes an imported bundle.
type ImportResult struct {
	Manifest Manifest
	Profile  space.Profile
	// Renamed is set when names were changed to avoid conflicts.
	Renamed bool
	// AssetsRoot is the directory the bundle's assets were placed in.
	AssetsRoot string
	// MediaFolders are the media folders the bundle refers to without
	// containing them; they are registered in the target space.
	// MissingFolders are those of them that do not exist here.
	MediaFolders   []string
	MissingFolders []string
	// Missing are referenced media that do not exist on this computer,
	// outside the media folders.
	Missing []string
}

// Import adds the bundle at p to target and creates a launch profile for
// it. Existing OBS profiles and scene collections with the same names are
// never overwritten; the imported ones are renamed instead.
func Import(p string, key *Key, target space.Space) (ImportResult, error) {
	var res ImportResult
	encrypted, err := Probe(p)
	if err != nil {
		return res, err
	}
	zipPath := p
	if encrypted {
		if key == nil {
			return res, ErrKeyRequired
		}
		tmp, err := decryptToTemp(p, *key, target.Root)
		if err != nil {
			return res, err
		}
		defer os.Remove(tmp)
		zipPath = tmp
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return res, ErrNotBundle
	}
	defer zr.Close()
	if len(zr.File) > maxEntries {
		return res, fmt.Errorf("bundle contains too many files")
	}

	m, err := readManifest(&zr.Reader)
	if err != nil {
		return res, err
	}
	res.Manifest = m

	obsRoot := target.OBS()
	// Resolve names that are free in the target.
	profName := freeName(m.Profile.OBSProfile, func(n string) bool { _, ok := obsRoot.FindProfile(n); return ok })
	res.Renamed = profName != m.Profile.OBSProfile
	profDir := freeDir(filepath.Join(obsRoot.ProfilesDir(), obsconfig.SanitizeFileName(profName)))

	// Media go directly into the assets directory of an empty space (the
	// usual guest case) and into a dedicated sub directory otherwise, so
	// that an import never overwrites the user's own files.
	assetsRoot := target.AssetsDir()
	if n, _ := countFiles(assetsRoot); n > 0 {
		slug := obsconfig.SanitizeFileName(m.Profile.Name)
		assetsRoot = freeDir(filepath.Join(target.AssetsDir(), "imported", slug+"-"+time.Now().Format("20060102-150405")))
	}
	res.AssetsRoot = assetsRoot
	fromToken := assets.Rebase(assets.Token, assetsRoot)

	collectionNames := map[string]string{} // original -> new
	refs := map[string]bool{}              // media paths of the imported collections
	var total int64
	profilePrefix := "obs-studio/basic/profiles/" + m.Profile.ProfileDir + "/"

	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, `\`, "/")
		if f.FileInfo().IsDir() || name == "manifest.json" {
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > maxTotalBytes {
			return res, fmt.Errorf("bundle exceeds the size limit")
		}
		switch {
		case strings.HasPrefix(name, profilePrefix):
			rel := strings.TrimPrefix(name, profilePrefix)
			dst, err := localJoin(profDir, rel)
			if err != nil {
				return res, err
			}
			if err := extractTo(f, dst); err != nil {
				return res, err
			}
		case strings.HasPrefix(name, "obs-studio/basic/scenes/") && path.Ext(name) == ".json" && path.Dir(name) == "obs-studio/basic/scenes":
			newName, err := importCollection(f, obsRoot, fromToken, refs)
			if err != nil {
				return res, err
			}
			orig, _ := readCollectionDisplayName(f)
			collectionNames[orig] = newName
			if newName != orig {
				res.Renamed = true
			}
		case strings.HasPrefix(name, "assets/"):
			dst, err := localJoin(assetsRoot, strings.TrimPrefix(name, "assets/"))
			if err != nil {
				return res, err
			}
			if err := extractTo(f, dst); err != nil {
				return res, err
			}
		default:
			// Unknown entries are ignored for forward compatibility.
		}
	}

	if profName != m.Profile.OBSProfile {
		if err := obsconfig.SetProfileName(filepath.Join(profDir, "basic.ini"), profName); err != nil {
			return res, err
		}
	}

	// The media folders of the exporting space are registered here, so
	// that they can be pointed to their place on this computer.
	if err := registerMediaFolders(&target, m.MediaFolders); err != nil {
		return res, err
	}
	res.MediaFolders = m.MediaFolders
	for _, f := range m.MediaFolders {
		if fi, err := os.Stat(filepath.FromSlash(f)); err != nil || !fi.IsDir() {
			res.MissingFolders = append(res.MissingFolders, f)
		}
	}
	// Checked after all entries are extracted, the media of the bundle
	// included.
	for ref := range refs {
		if _, err := os.Stat(filepath.FromSlash(ref)); err != nil && !within(m.MediaFolders, ref) {
			res.Missing = append(res.Missing, ref)
		}
	}
	sort.Strings(res.Missing)

	start := collectionNames[m.Profile.SceneCollection]
	if start == "" {
		start = m.Profile.SceneCollection
	}
	lp := space.NewProfile(m.Profile.Name, profName, start)
	lp.Plugins = append([]string{}, m.Profile.Plugins...)
	ps, err := target.LoadProfiles()
	if err != nil {
		return res, err
	}
	if err := target.SaveProfiles(append(ps, lp)); err != nil {
		return res, err
	}
	res.Profile = lp
	return res, nil
}

func decryptToTemp(p string, key Key, dir string) (string, error) {
	in, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer in.Close()
	r, err := decryptReader(in, key)
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".import-*.zip")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(tmp, io.LimitReader(r, maxTotalBytes)); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", fmt.Errorf("decrypt: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

func readManifest(zr *zip.Reader) (Manifest, error) {
	var m Manifest
	for _, f := range zr.File {
		if f.Name != "manifest.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return m, err
		}
		defer rc.Close()
		if err := json.NewDecoder(io.LimitReader(rc, maxMetadataSize)).Decode(&m); err != nil {
			return m, ErrNotBundle
		}
		if m.Format != FormatName {
			return m, ErrNotBundle
		}
		if m.FormatVersion > FormatVersion {
			return m, fmt.Errorf("the file was created by a newer StudioLauncher (format %d)", m.FormatVersion)
		}
		if m.Profile.ProfileDir == "" || strings.ContainsAny(m.Profile.ProfileDir, `/\`) || m.Profile.ProfileDir == ".." {
			return m, ErrNotBundle
		}
		return m, nil
	}
	return m, ErrNotBundle
}

// registerMediaFolders adds the media folders to the space. Folders that
// overlap the assets directory or are covered by a registered folder are
// skipped.
func registerMediaFolders(sp *space.Space, folders []string) error {
	added := false
	for _, f := range folders {
		if !assets.LooksLikePath(f) || assets.Within(f, sp.AssetsDir()) || assets.Within(sp.AssetsDir(), f) || within(sp.Meta.MediaFolders, f) {
			continue
		}
		sp.Meta.MediaFolders = append(sp.Meta.MediaFolders, f)
		added = true
	}
	if !added {
		return nil
	}
	return sp.SaveMeta()
}

// within reports whether p lies in one of the folders.
func within(folders []string, p string) bool {
	for _, f := range folders {
		if assets.Within(p, f) {
			return true
		}
	}
	return false
}

func importCollection(f *zip.File, root obsconfig.Root, fromToken func(string) (string, bool), refs map[string]bool) (string, error) {
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(rc, maxMetadataSize))
	if closeErr := rc.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return "", fmt.Errorf("scene collection %s: %w", path.Base(f.Name), err)
	}
	obj, ok := doc.(map[string]any)
	if !ok {
		return "", fmt.Errorf("scene collection %s: unexpected structure", path.Base(f.Name))
	}
	orig, _ := obj["name"].(string)
	if orig == "" {
		orig = strings.TrimSuffix(path.Base(f.Name), ".json")
	}
	name := freeName(orig, func(n string) bool { _, ok := root.FindSceneCollection(n); return ok })
	obj["name"] = name
	assets.Transform(doc, fromToken)
	for _, ref := range assets.References(doc) {
		refs[ref] = true
	}

	if err := os.MkdirAll(root.ScenesDir(), 0o755); err != nil {
		return "", err
	}
	file := freeFile(filepath.Join(root.ScenesDir(), obsconfig.SanitizeFileName(name)), ".json")
	return name, assets.Save(file, doc)
}

func readCollectionDisplayName(f *zip.File) (string, error) {
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	var doc struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(rc, maxMetadataSize)).Decode(&doc); err != nil {
		return "", err
	}
	if doc.Name == "" {
		return strings.TrimSuffix(path.Base(f.Name), ".json"), nil
	}
	return doc.Name, nil
}

func localJoin(root, rel string) (string, error) {
	local := filepath.FromSlash(path.Clean(rel))
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("bundle entry %q escapes the target directory", rel)
	}
	return filepath.Join(root, local), nil
}

func extractTo(f *zip.File, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(rc, maxTotalBytes)); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

var importSuffix = regexp.MustCompile(` \(Import( \d+)?\)$`)

// freeName returns name, or "name (Import)", "name (Import 2)", ... if the
// name is taken.
func freeName(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	base := importSuffix.ReplaceAllString(name, "")
	candidate := base + " (Import)"
	for i := 2; taken(candidate); i++ {
		candidate = fmt.Sprintf("%s (Import %d)", base, i)
	}
	return candidate
}

func freeDir(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	for i := 2; ; i++ {
		c := fmt.Sprintf("%s (%d)", p, i)
		if _, err := os.Stat(c); os.IsNotExist(err) {
			return c
		}
	}
}

func freeFile(base, ext string) string {
	p := base + ext
	for i := 2; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
		p = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
}
