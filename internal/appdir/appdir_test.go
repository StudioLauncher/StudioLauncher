package appdir

import (
	"os"
	"path/filepath"
	"testing"
)

// withExecutable makes ExecutablePath return a file in a fresh directory
// and points the per-user data directory to another one.
func withExecutable(t *testing.T) (exeDir, localBase string) {
	t.Helper()
	exeDir, localBase = t.TempDir(), t.TempDir()
	t.Setenv(EnvExecutable, filepath.Join(exeDir, "studiolauncher"))
	t.Setenv(EnvHome, "")
	t.Setenv("XDG_DATA_HOME", localBase)
	t.Setenv("LOCALAPPDATA", localBase)
	return exeDir, localBase
}

func writeState(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "state.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolveFirstStart(t *testing.T) {
	_, localBase := withExecutable(t)
	l, err := Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if !l.FirstStart || l.Portable || l.Root != filepath.Join(localBase, DirName) {
		t.Errorf("unexpected layout %+v", l)
	}
	if _, err := os.Stat(l.Root); !os.IsNotExist(err) {
		t.Error("Resolve must not create the data directory")
	}
}

func TestResolvePrefersPortable(t *testing.T) {
	exeDir, localBase := withExecutable(t)
	writeState(t, filepath.Join(localBase, DirName))

	l, _ := Resolve("")
	if l.Portable || l.FirstStart {
		t.Errorf("local data expected, got %+v", l)
	}
	// An empty portable folder does not count.
	if err := os.MkdirAll(filepath.Join(exeDir, PortableDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if l, _ = Resolve(""); l.Portable {
		t.Error("empty portable folder used")
	}
	writeState(t, filepath.Join(exeDir, PortableDirName))
	if l, _ = Resolve(""); !l.Portable || l.Root != filepath.Join(exeDir, PortableDirName) {
		t.Errorf("portable data expected, got %+v", l)
	}
	// An explicit root is marked portable when it is the portable folder.
	if l, _ = Resolve(filepath.Join(exeDir, PortableDirName)); !l.Portable {
		t.Error("explicit portable root not recognised")
	}
	if l, _ = Resolve(filepath.Join(localBase, DirName)); l.Portable {
		t.Error("explicit local root marked portable")
	}
}

func TestResolveMarker(t *testing.T) {
	exeDir, _ := withExecutable(t)
	if err := os.WriteFile(filepath.Join(exeDir, PortableMarker), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if l, _ := Resolve(""); !l.Portable || l.FirstStart {
		t.Errorf("marker ignored: %+v", l)
	}
}

func TestWritable(t *testing.T) {
	root := filepath.Join(t.TempDir(), "new")
	if err := (Layout{Root: root}).Writable(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Error("Writable left the directory behind")
	}
}
