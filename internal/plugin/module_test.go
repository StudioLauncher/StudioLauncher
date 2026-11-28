package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// buildLibrary compiles a shared library with the C compiler, if one is
// available, and skips the test otherwise.
func buildLibrary(t *testing.T, dir, name, source string) string {
	t.Helper()
	cc, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("no C compiler")
	}
	ext := ".so"
	if runtime.GOOS == "windows" {
		ext = ".dll"
	}
	src := filepath.Join(dir, name+".c")
	if err := os.WriteFile(src, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, name+ext)
	args := []string{"-shared", "-o", out, src}
	if runtime.GOOS != "windows" {
		args = append([]string{"-fPIC"}, args...)
	}
	if b, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
		t.Skipf("C compiler failed: %v\n%s", err, b)
	}
	return out
}

func TestFindModules(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "foo", "bin", "64bit")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	export := ""
	if runtime.GOOS == "windows" {
		export = "__declspec(dllexport) "
	}
	buildLibrary(t, dir, "foo", export+"int obs_module_load(void) { return 1; }\n")
	buildLibrary(t, dir, "helper", export+"int helper(void) { return 2; }\n")
	if err := os.WriteFile(filepath.Join(dir, "broken.so"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := PlatformFlatpak
	if runtime.GOOS == "windows" {
		platform = PlatformWindowsX64
	}
	mods, err := FindModules(root, platform)
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) != 1 || mods["foo"] == "" {
		t.Errorf("modules = %v", mods)
	}
}

func TestPEExports(t *testing.T) {
	// Mesa's opengl32.dll is used when it is around (developer machines
	// that built the software renderer payload); CI covers the format with
	// TestFindModules on Windows.
	p := os.Getenv("STUDIOLAUNCHER_TEST_DLL")
	if p == "" {
		t.Skip("STUDIOLAUNCHER_TEST_DLL not set")
	}
	names, err := exportedSymbols(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Error("no exports found")
	}
	t.Logf("%d exports, first %q", len(names), names[0])
}
