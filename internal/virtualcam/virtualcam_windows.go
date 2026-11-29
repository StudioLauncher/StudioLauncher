package virtualcam

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/StudioLauncher/StudioLauncher/internal/fsutil"
)

// Supported reports whether the virtual camera is handled on this system.
func Supported() bool { return true }

// Dir is the folder the filter is copied to.
func Dir() (string, error) {
	pf, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(pf, "StudioLauncher", "VirtualCam"), nil
}

// FindModules returns the filter modules of the OBS installation at
// obsRoot. The 32-bit module is optional.
func FindModules(obsRoot string) (m64, m32 string, ok bool) {
	m64, err := fsutil.FindFile(obsRoot, Module64, 5)
	if err != nil {
		return "", "", false
	}
	if p := filepath.Join(filepath.Dir(m64), Module32); fileExists(p) {
		m32 = p
	}
	return m64, m32, true
}

// registered returns the module registered for the filter in the 64-bit
// or 32-bit registry view, or "" if none is.
func registered(view uint32) string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Classes\CLSID\`+CLSID+`\InprocServer32`, registry.QUERY_VALUE|view)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("")
	if err != nil {
		return ""
	}
	return v
}

// Check returns the state of the virtual camera for the modules of the
// newest OBS version (see FindModules).
func Check(m64, m32 string) State {
	dir, err := Dir()
	if err != nil {
		return Missing
	}
	r64 := registered(registry.WOW64_64KEY)
	if r64 == "" || !fileExists(r64) {
		return Missing
	}
	if !samePath(filepath.Dir(r64), dir) {
		return Foreign
	}
	if m32 != "" {
		if r32 := registered(registry.WOW64_32KEY); r32 == "" || !samePath(filepath.Dir(r32), dir) || !fileExists(r32) {
			return Missing
		}
	}
	if m64 != "" && (!sameContent(m64, filepath.Join(dir, Module64)) || (m32 != "" && !sameContent(m32, filepath.Join(dir, Module32)))) {
		return Outdated
	}
	return Ready
}

// Install copies the modules into Dir and registers them. It needs
// administrator rights. A copy that is in use by a video application
// cannot be replaced; the registered older copy keeps working then.
func Install(m64, m32 string) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	win, err := windows.GetWindowsDirectory()
	if err != nil {
		return err
	}
	type module struct{ src, name, regsvr string }
	mods := []module{{m64, Module64, filepath.Join(sys, "regsvr32.exe")}}
	if m32 != "" {
		mods = append(mods, module{m32, Module32, filepath.Join(win, "SysWOW64", "regsvr32.exe")})
	}
	var errs []error
	for _, m := range mods {
		dst := filepath.Join(dir, m.name)
		if err := copyFile(m.src, dst); err != nil {
			if !fileExists(dst) {
				errs = append(errs, err)
				continue
			}
			// In use: keep the present copy.
		}
		out, err := exec.Command(m.regsvr, "/s", dst).CombinedOutput() //nolint:gosec // G204: system regsvr32 with our own copy in Program Files
		if err != nil {
			errs = append(errs, fmt.Errorf("register %s: %w %s", m.name, err, bytes.TrimSpace(out)))
		}
	}
	return errors.Join(errs...)
}

// Remove unregisters the filter copied by StudioLauncher and deletes it.
// A filter of another OBS installation is not touched.
func Remove() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	win, err := windows.GetWindowsDirectory()
	if err != nil {
		return err
	}
	var errs []error
	for _, m := range []struct{ name, regsvr string }{
		{Module64, filepath.Join(sys, "regsvr32.exe")},
		{Module32, filepath.Join(win, "SysWOW64", "regsvr32.exe")},
	} {
		p := filepath.Join(dir, m.name)
		if !fileExists(p) {
			continue
		}
		if out, err := exec.Command(m.regsvr, "/u", "/s", p).CombinedOutput(); err != nil { //nolint:gosec // G204: system regsvr32 with our own copy in Program Files
			errs = append(errs, fmt.Errorf("unregister %s: %w %s", m.name, err, bytes.TrimSpace(out)))
		}
	}
	if len(errs) == 0 {
		if err := os.RemoveAll(dir); err != nil {
			errs = append(errs, err)
		}
		_ = os.Remove(filepath.Dir(dir)) // only if empty
	}
	return errors.Join(errs...)
}

// copyFile replaces dst atomically with a copy of src.
func copyFile(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // G304: module of an installed OBS version
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".new"
	out, err := os.Create(tmp) //nolint:gosec // G304: inside our folder in Program Files
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, dst)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

func sameContent(a, b string) bool {
	ha, ea := fileHash(a)
	hb, eb := fileHash(b)
	return ea == nil && eb == nil && ha == hb
}

func fileHash(p string) ([32]byte, error) {
	f, err := os.Open(p) //nolint:gosec // G304: module files
	if err != nil {
		return [32]byte{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return [32]byte{}, err
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }
