package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

// DetectLayout locates the module binary and the data directory of a plugin
// inside an extracted archive.
//
// Plugin authors package their releases in several historical layouts:
//
//	obs-plugins/64bit/<m>.dll + data/obs-plugins/<m>/     (OBS install dir)
//	<m>/bin/64bit/<m>.dll     + <m>/data/                 (ProgramData, OBS 28-32)
//	<m>/<m>.dll               + <m>/data/                 (OBS 33 and later)
//	<m>.dll                   + data/                     (flat)
//
// The binary is located first by file name. The data directory is then
// searched for on the path from the binary upwards to the archive root,
// checking the conventional names at each level. A plugin without a data
// directory is valid.
func DetectLayout(root, module, binExt string) (binDir, dataDir string, err error) {
	bin, err := fsutil.FindFile(root, module+binExt, 6)
	if err != nil {
		return "", "", fmt.Errorf("module binary %s%s not found in archive", module, binExt)
	}
	binDir = filepath.Dir(bin)

	root = filepath.Clean(root)
	for dir := binDir; ; dir = filepath.Dir(dir) {
		candidates := []string{
			filepath.Join(dir, "data", "obs-plugins", module),
			filepath.Join(dir, "share", "obs", "obs-plugins", module),
			filepath.Join(dir, module, "data"),
		}
		// A plain "data" directory belongs to the plugin unless it is the
		// OBS-style data root that contains an "obs-plugins" folder.
		plain := filepath.Join(dir, "data")
		if !isDir(filepath.Join(plain, "obs-plugins")) {
			candidates = append(candidates, plain)
		}
		for _, c := range candidates {
			if isDir(c) {
				return binDir, c, nil
			}
		}
		if dir == root || !strings.HasPrefix(dir, root) || filepath.Dir(dir) == dir {
			break
		}
	}
	return binDir, "", nil
}

// ExplicitLayout resolves a catalog-provided layout against the extraction
// root and verifies that the module binary exists.
func ExplicitLayout(root string, l Layout, module, binExt string) (binDir, dataDir string, err error) {
	resolve := func(rel string) (string, error) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if r, err := filepath.Rel(root, p); err != nil || !filepath.IsLocal(r) && r != "." {
			return "", fmt.Errorf("layout path %q escapes archive", rel)
		}
		return p, nil
	}
	if binDir, err = resolve(l.Bin); err != nil {
		return "", "", err
	}
	if _, err := os.Stat(filepath.Join(binDir, module+binExt)); err != nil {
		return "", "", fmt.Errorf("module binary %s%s not found in %s", module, binExt, l.Bin)
	}
	if l.Data != "" {
		if dataDir, err = resolve(l.Data); err != nil {
			return "", "", err
		}
		if !isDir(dataDir) {
			return "", "", fmt.Errorf("data directory %s not found", l.Data)
		}
	}
	return binDir, dataDir, nil
}

func isDir(p string) bool {
	fi, err := os.Stat(p) //nolint:gosec // G703: only tests whether a path inside an extracted archive is a folder
	return err == nil && fi.IsDir()
}
