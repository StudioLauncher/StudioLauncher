package obsruntime

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeFlathub simulates one plugin extension in one OBS installation:
// Flathub's newest build is head, older builds can be deployed by commit.
type fakeFlathub struct {
	head      string
	versions  map[string]string // commit -> version in the build metadata
	deployed  string            // "" = not installed
	offline   bool
	updates   int
	installed int
}

func (f *fakeFlathub) run(_ context.Context, _ []string, args ...string) ([]byte, error) {
	switch args[1] {
	case "install":
		if f.offline {
			return nil, errors.New("network unreachable")
		}
		f.deployed = f.head
		f.installed++
	case "update":
		if f.offline {
			return nil, errors.New("network unreachable")
		}
		f.updates++
		f.deployed = f.head
		for _, a := range args {
			if c, ok := strings.CutPrefix(a, "--commit="); ok {
				if _, known := f.versions[c]; !known {
					return nil, errors.New("commit not found")
				}
				f.deployed = c
			}
		}
	case "info":
		if f.deployed == "" {
			return nil, errors.New("not installed")
		}
		if args[2] == "--show-commit" {
			return []byte(f.deployed + "\n"), nil
		}
		out := "        ID: com.obsproject.Studio.Plugin.Test\n"
		if v := f.versions[f.deployed]; v != "" {
			out += "   Version: " + v + "\n"
		}
		return []byte(out), nil
	}
	return nil, nil
}

const testRef = "com.obsproject.Studio.Plugin.Test"

func newExtTest(t *testing.T) (*FlatpakBackend, *fakeFlathub, Installed) {
	f := &fakeFlathub{head: "c2", versions: map[string]string{"c1": "1.0.0", "c2": "1.1.0"}}
	return &FlatpakBackend{Dir: t.TempDir(), Run: f.run}, f, Installed{Path: t.TempDir()}
}

func TestDeployExtensionCatalogBuilds(t *testing.T) {
	ctx := context.Background()
	b, f, inst := newExtTest(t)

	// The newest catalog release is on Flathub: installing it is enough.
	got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.1.0", Commits: []string{"c2"}})
	if err != nil || got.Version != "1.1.0" || f.installed != 1 || f.updates != 0 {
		t.Fatalf("install: %+v, %v (installs %d, updates %d)", got, err, f.installed, f.updates)
	}

	// The profile pins 1.0.0: its catalog build is deployed.
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0", Commits: []string{"c1"}, Pinned: true})
	if err != nil || got.Version != "1.0.0" || f.deployed != "c1" {
		t.Fatalf("pin: %+v, %v (deployed %s)", got, err, f.deployed)
	}
	// Starting again needs no flatpak update.
	n := f.updates
	if _, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0", Commits: []string{"c1"}, Pinned: true}); err != nil || f.updates != n {
		t.Fatalf("pin again: %v, %d updates", err, f.updates-n)
	}
	if vs := b.extensionVersions(testRef); strings.Join(vs, ",") != "1.1.0,1.0.0" {
		t.Fatalf("recorded versions: %v", vs)
	}

	// A catalog without commits: the recorded build of the version is used.
	if got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.1.0"}); err != nil || got.Commit != "c2" {
		t.Fatalf("recorded build: %+v, %v", got, err)
	}
}

func TestDeployExtensionKeepsBuildOnFailure(t *testing.T) {
	ctx := context.Background()
	b, f, inst := newExtTest(t)
	if _, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.1.0", Commits: []string{"c2"}}); err != nil {
		t.Fatal(err)
	}

	// Offline: the installed build stays and is reported.
	f.offline = true
	got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0", Commits: []string{"c1"}, Pinned: true})
	if !errors.Is(err, ErrExtensionNotUpdated) || got.Commit != "c2" || f.deployed != "c2" {
		t.Fatalf("offline pin: %+v, %v", got, err)
	}
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef})
	if !errors.Is(err, ErrExtensionNotUpdated) || got.Version != "1.1.0" {
		t.Fatalf("offline update: %+v, %v", got, err)
	}

	// No compatible release in the catalog: the installed build is kept ...
	f.offline, f.head = false, "c3"
	f.versions["c3"] = "2.0.0"
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Keep: true})
	if err != nil || got.Commit != "c2" || f.deployed != "c2" {
		t.Fatalf("keep: %+v, %v", got, err)
	}
	// ... and nothing is installed into an installation without it.
	other := Installed{Path: t.TempDir()}
	f.deployed = ""
	if _, err := b.deployExtension(ctx, other, ExtensionRequest{Ref: testRef, Keep: true}); !errors.Is(err, ErrExtensionMissing) || f.installed != 1 {
		t.Fatalf("keep without build: %v", err)
	}
}

func TestDeployExtensionUnknownBuilds(t *testing.T) {
	ctx := context.Background()
	b, f, inst := newExtTest(t)

	// A pinned version without known build: the newest build is used and
	// the mismatch reported.
	got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "0.9.0", Pinned: true})
	if !errors.Is(err, ErrExtensionVersionUnknown) || got.Version != "1.1.0" {
		t.Fatalf("unknown pin: %+v, %v", got, err)
	}

	// A build without version in its metadata is named after the catalog
	// release it was deployed for.
	f.versions["c1"] = ""
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0", Commits: []string{"c1"}})
	if err != nil || got.Version != "1.0.0" {
		t.Fatalf("unnamed build: %+v, %v", got, err)
	}
	if got, _ := b.deployedExtension(ctx, inst.Path, testRef); got.Version != "1.0.0" {
		t.Fatalf("recorded name: %+v", got)
	}
}
