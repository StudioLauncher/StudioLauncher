package backup

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
	"github.com/StudioLauncher/StudioLauncher/internal/state"
)

// ErrWrongPassword is returned when an encrypted backup cannot be opened
// with the given password.
var ErrWrongPassword = errors.New("the password is wrong")

// ErrPasswordRequired is returned when an encrypted backup is opened
// without password.
var ErrPasswordRequired = errors.New("the backup is protected with a password")

// Archive is an opened backup.
type Archive struct {
	Manifest Manifest
	Info     Info

	zr      *zip.ReadCloser
	tmpFile string
}

// Open checks and opens the backup at path. Encrypted payloads are
// decrypted into a temporary file in tmpDir, which Close removes.
func Open(path, password, tmpDir string) (*Archive, error) {
	info, err := Inspect(path)
	if err != nil {
		return nil, err
	}
	if info.Encrypted && password == "" {
		return nil, ErrPasswordRequired
	}
	if err := Verify(path, info); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(tmpDir, "restore-*.zip")
	if err != nil {
		return nil, err
	}
	a := &Archive{Info: info, tmpFile: tmp.Name()}
	fail := func(err error) (*Archive, error) {
		_ = tmp.Close()
		_ = os.Remove(a.tmpFile)
		return nil, err
	}
	src, err := os.Open(path)
	if err != nil {
		return fail(err)
	}
	defer src.Close()
	var payload io.Reader = io.NewSectionReader(src, info.Offset, info.Length)
	if info.Encrypted {
		id, err := age.NewScryptIdentity(password)
		if err != nil {
			return fail(err)
		}
		payload, err = age.Decrypt(payload, id)
		if err != nil {
			var nomatch *age.NoIdentityMatchError
			if errors.As(err, &nomatch) {
				return fail(ErrWrongPassword)
			}
			return fail(fmt.Errorf("decrypt: %w", err))
		}
	}
	if _, err := io.Copy(tmp, payload); err != nil {
		return fail(fmt.Errorf("decrypt: %w", err))
	}
	if err := tmp.Close(); err != nil {
		return fail(err)
	}
	if a.zr, err = zip.OpenReader(a.tmpFile); err != nil {
		_ = os.Remove(a.tmpFile)
		return nil, fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	if err := a.readManifest(); err != nil {
		_ = a.Close()
		return nil, err
	}
	return a, nil
}

// Close releases the archive and removes temporary files.
func (a *Archive) Close() error {
	var err error
	if a.zr != nil {
		err = a.zr.Close()
	}
	if a.tmpFile != "" {
		_ = os.Remove(a.tmpFile)
	}
	return err
}

func (a *Archive) readManifest() error {
	for _, f := range a.zr.File {
		if f.Name != manifestName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()
		if err := json.NewDecoder(io.LimitReader(rc, 1<<20)).Decode(&a.Manifest); err != nil {
			return fmt.Errorf("%w: %w", ErrDamaged, err)
		}
		if a.Manifest.Format != FormatName {
			return ErrNoBackup
		}
		if a.Manifest.FormatVersion > FormatVersion {
			return fmt.Errorf("the backup was made with a newer version of StudioLauncher (format %d)", a.Manifest.FormatVersion)
		}
		return nil
	}
	return ErrNoBackup
}

// RuntimesUsable reports whether the OBS versions in the backup can be
// restored on this computer: they must be part of the backup and made for
// this operating system.
func (a *Archive) RuntimesUsable() bool {
	return a.Manifest.Runtimes && a.Manifest.Platform == runtime.GOOS
}

// runtimeDir reports whether name lies in one of the OBS folders listed in
// the manifest. Those folders must be below "obs/" of the data folder, so a
// crafted backup cannot write anywhere else.
func (a *Archive) runtimeDir(name string) bool {
	for _, d := range a.Manifest.RuntimeDirs {
		if strings.HasPrefix(d, "obs/") && strings.HasPrefix(name, d+"/") {
			return true
		}
	}
	return false
}

// RestoreOptions control Restore.
type RestoreOptions struct {
	// Root is the data folder to restore into and SpaceDir the space that
	// receives the backup (normally <Root>/spaces/default).
	Root     string
	SpaceDir string
	// StateFile receives the launcher settings.
	StateFile string
	// CustomPluginsDir receives the custom plugins; existing ones are kept.
	CustomPluginsDir string
	// Runtimes restores the OBS versions and plugins if the backup
	// contains usable ones. VersionsFile and PluginsDir are their targets.
	Runtimes     bool
	VersionsFile string
	PluginsDir   string
	Progress     func(done, total int64)
}

// Result reports what Restore did.
type Result struct {
	// MovedAside is the folder that received the data that was replaced,
	// or "" if there was none.
	MovedAside string
	// MissingVersions are OBS versions recorded in the backup that are
	// not installed after the restore.
	MissingVersions []string
	// RestoredVersions are OBS versions restored from the backup.
	RestoredVersions []string
}

// Restore writes the backup into the data folder. Existing data that is
// replaced (the space and the settings) is moved to
// <Root>/restore-backups/<time> first, so a restore never destroys data.
// OBS versions and plugins are added; existing installations are kept.
func (a *Archive) Restore(o RestoreOptions) (Result, error) {
	var res Result
	total := int64(0)
	for _, f := range a.zr.File {
		total += int64(f.UncompressedSize64)
	}
	done := int64(0)
	progress := func(n int64) {
		done += n
		if o.Progress != nil {
			o.Progress(done, total)
		}
	}

	aside := filepath.Join(o.Root, "restore-backups", time.Now().Format("20060102-150405"))
	moved := false
	moveAside := func(p string) error {
		if _, err := os.Lstat(p); err != nil {
			return nil
		}
		rel, err := filepath.Rel(o.Root, p)
		if err != nil || !filepath.IsLocal(rel) {
			rel = filepath.Base(p)
		}
		dst := filepath.Join(aside, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		moved = true
		return os.Rename(p, dst)
	}
	if err := moveAside(o.SpaceDir); err != nil {
		return res, err
	}
	if err := moveAside(o.StateFile); err != nil {
		return res, err
	}
	if moved {
		res.MovedAside = aside
	}

	assetsDir := filepath.Join(o.SpaceDir, "assets")
	fromToken := assets.Rebase(assets.Token, assetsDir)
	scenes := spacePrefix + "obs-config/obs-studio/basic/scenes/"
	runtimes := o.Runtimes && a.RuntimesUsable()
	var versionsData []byte

	for _, f := range a.zr.File {
		name := f.Name
		var dst string
		switch {
		case strings.HasPrefix(name, spacePrefix):
			dst = o.SpaceDir
			name = strings.TrimPrefix(name, spacePrefix)
		case name == stateName:
			dst, name = filepath.Dir(o.StateFile), filepath.Base(o.StateFile)
		case o.CustomPluginsDir != "" && strings.HasPrefix(name, customPrefix):
			dst = o.CustomPluginsDir
			name = strings.TrimPrefix(name, customPrefix)
		case runtimes && strings.HasPrefix(name, obsPrefix):
			// obs/<folder relative to the data folder>/...
			dst = o.Root
			name = strings.TrimPrefix(name, obsPrefix)
			if !a.runtimeDir(name) {
				continue
			}
		case runtimes && strings.HasPrefix(name, pluginPrefix):
			dst = o.PluginsDir
			name = strings.TrimPrefix(name, pluginPrefix)
		case runtimes && name == versionsName:
			data, err := readAll(f)
			if err != nil {
				return res, err
			}
			versionsData = data
			continue
		default:
			continue
		}
		target, err := localJoin(dst, name)
		if err != nil {
			return res, err
		}
		if strings.HasPrefix(f.Name, obsPrefix) || strings.HasPrefix(f.Name, pluginPrefix) || strings.HasPrefix(f.Name, customPrefix) {
			// Existing installations and custom plugins stay untouched.
			if _, err := os.Stat(target); err == nil {
				progress(int64(f.UncompressedSize64))
				continue
			}
		}
		if strings.HasPrefix(f.Name, scenes) && strings.EqualFold(filepath.Ext(name), ".json") {
			err = extractScene(f, target, fromToken)
		} else {
			err = extractFile(f, target)
		}
		if err != nil {
			return res, fmt.Errorf("restore %s: %w", f.Name, err)
		}
		progress(int64(f.UncompressedSize64))
	}

	if err := fixSpaceMeta(o.SpaceDir, assetsDir); err != nil {
		return res, err
	}
	if err := fixState(o.StateFile); err != nil {
		return res, err
	}
	restored := map[string]bool{}
	if versionsData != nil {
		vs, err := mergeVersions(o.VersionsFile, versionsData, a.Manifest.SourceRoot, o.Root)
		if err != nil {
			return res, err
		}
		for _, v := range vs {
			restored[v] = true
			res.RestoredVersions = append(res.RestoredVersions, v)
		}
	}
	installed := installedVersions(o.VersionsFile)
	for _, v := range a.Manifest.OBSVersions {
		if !installed[v] {
			res.MissingVersions = append(res.MissingVersions, v)
		}
	}
	return res, nil
}

func readAll(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, 16<<20))
}

// localJoin joins an archive path to root and rejects paths that would
// leave it.
func localJoin(root, name string) (string, error) {
	rel := filepath.FromSlash(name)
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("invalid path %q in backup", name)
	}
	return filepath.Join(root, rel), nil
}

func extractFile(f *zip.File, dst string) error {
	if f.FileInfo().IsDir() {
		return os.MkdirAll(dst, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	mode := os.FileMode(0o644)
	if f.Mode()&0o111 != 0 {
		mode = 0o755
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if !f.Modified.IsZero() {
		_ = os.Chtimes(dst, f.Modified, f.Modified)
	}
	return nil
}

func extractScene(f *zip.File, dst string, fromToken func(string) (string, bool)) error {
	if err := extractFile(f, dst); err != nil {
		return err
	}
	doc, err := assets.Load(dst)
	if err != nil {
		return err
	}
	if assets.Transform(doc, fromToken) > 0 {
		return assets.Save(dst, doc)
	}
	return nil
}

// fixSpaceMeta records the new assets folder, so that the launcher does
// not rebase the already rewritten paths a second time.
func fixSpaceMeta(spaceDir, assetsDir string) error {
	p := filepath.Join(spaceDir, "space.json")
	var meta map[string]any
	if err := jsonfile.Read(p, &meta); err != nil {
		return fmt.Errorf("backup contains no space description: %w", err)
	}
	meta["assets_root"] = assetsDir
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return err
	}
	return jsonfile.Write(p, meta)
}

// fixState drops settings that describe the old computer.
func fixState(p string) error {
	st, err := state.Load(p)
	if err != nil {
		return err
	}
	st.SoftwareFallback = false
	st.IntegrationDismissed = ""
	st.WindowWidth, st.WindowHeight = 0, 0
	return state.Save(p, st)
}

type versionEntry map[string]any

type versionsFile struct {
	Version   int            `json:"version"`
	Installed []versionEntry `json:"installed"`
}

// mergeVersions adds the OBS versions of the backup to the registry at
// path, with installation paths moved from the old to the new data folder.
// Entries whose folder does not exist after the restore are skipped.
func mergeVersions(path string, data []byte, oldRoot, newRoot string) ([]string, error) {
	var in, cur versionsFile
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, err
	}
	if err := jsonfile.ReadOptional(path, &cur); err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, e := range cur.Installed {
		have[fmt.Sprint(e["backend"], "/", e["version"])] = true
	}
	var added []string
	for _, e := range in.Installed {
		key := fmt.Sprint(e["backend"], "/", e["version"])
		p, _ := e["path"].(string)
		rel, err := filepath.Rel(oldRoot, p)
		if have[key] || err != nil || !filepath.IsLocal(rel) {
			continue
		}
		np := filepath.Join(newRoot, rel)
		if _, err := os.Stat(np); err != nil {
			continue
		}
		e["path"] = np
		delete(e, "last_used")
		cur.Installed = append(cur.Installed, e)
		have[key] = true
		if v, ok := e["version"].(string); ok {
			added = append(added, v)
		}
	}
	cur.Version = 1
	return added, jsonfile.Write(path, cur)
}

func installedVersions(path string) map[string]bool {
	var cur versionsFile
	out := map[string]bool{}
	if jsonfile.ReadOptional(path, &cur) != nil {
		return out
	}
	for _, e := range cur.Installed {
		if v, ok := e["version"].(string); ok {
			out[v] = true
		}
	}
	return out
}
