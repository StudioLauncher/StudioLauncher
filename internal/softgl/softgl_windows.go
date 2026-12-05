//go:build windows

package softgl

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

func supported() bool { return hasPayload }

// exeName is the file name of the relocated executable.
const exeName = "StudioLauncher.exe"

// Prepare creates (or reuses) the directory with Mesa and a copy of exe below
// root and returns the path of the copy. The directory name depends on the
// payload and on the executable, so a launcher update gets a fresh copy;
// directories of older versions are removed.
func Prepare(root, exe string) (string, error) {
	if !hasPayload {
		return "", errors.New("this build contains no software renderer")
	}
	fi, err := os.Stat(exe)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%s|%d|%d", payloadID, fi.Size(), fi.ModTime().UnixNano())
	key := hex.EncodeToString(h.Sum(nil))[:16]
	base := filepath.Join(root, "softgl")
	dir := filepath.Join(base, key)
	target := filepath.Join(dir, exeName)
	if _, err := os.Stat(filepath.Join(dir, ".complete")); err == nil {
		return target, nil
	}

	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	// Remove copies of previous versions; they are no longer used.
	if entries, err := os.ReadDir(base); err == nil {
		for _, e := range entries {
			if e.Name() != key {
				_ = fsutil.RemoveTree(filepath.Join(base, e.Name()))
			}
		}
	}
	tmp, err := os.MkdirTemp(base, ".prepare-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = fsutil.RemoveTree(tmp) }()

	err = fs.WalkDir(payload, "payload", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := path.Base(p)
		switch {
		case strings.HasSuffix(name, ".zst"):
			return extractZstd(p, filepath.Join(tmp, strings.TrimSuffix(name, ".zst")))
		case strings.HasSuffix(name, ".txt"):
			data, err := payload.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(tmp, name), data, 0o644)
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("unpack software renderer: %w", err)
	}
	if err := fsutil.LinkOrCopy(exe, filepath.Join(tmp, exeName)); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, ".complete"), nil, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dir); err != nil {
		return "", err
	}
	return target, nil
}

// maxWindow is the largest Zstandard window tools/softgl-pack uses; it
// bounds the memory for unpacking.
const maxWindow = 64 << 20

func extractZstd(name, dst string) error {
	f, err := payload.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	r, err := zstd.NewReader(bufio.NewReader(f), zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(maxWindow))
	if err != nil {
		return err
	}
	defer r.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// Relaunch starts the relocated copy with the current arguments. The copy
// selects the llvmpipe renderer and knows the original executable, which
// it reports through appdir.ExecutablePath. The caller exits afterwards.
func Relaunch(copyPath, originalExe string) error {
	cmd := exec.Command(copyPath, os.Args[1:]...) //nolint:gosec // G702: the launcher restarts its own copy with its own arguments
	cmd.Dir = filepath.Dir(originalExe)
	cmd.Env = append(os.Environ(),
		EnvActive+"=1",
		appdir.EnvExecutable+"="+originalExe,
		// llvmpipe needs no further dependencies; GLonD3D12 would also
		// require dxil.dll.
		"GALLIUM_DRIVER=llvmpipe",
	)
	return cmd.Start()
}
