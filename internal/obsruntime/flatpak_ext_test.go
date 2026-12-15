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

func TestDeployExtensionUpdatesAndGoesBack(t *testing.T) {
	ctx := context.Background()
	f := &fakeFlathub{head: "c1", versions: map[string]string{"c1": "1.0.0", "c2": "1.1.0"}}
	b := &FlatpakBackend{Dir: t.TempDir(), Run: f.run}
	inst := Installed{Path: t.TempDir()}

	// First start: the newest build is installed and recorded.
	got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Expect: "1.0.0"})
	if err != nil || got.Version != "1.0.0" || f.installed != 1 {
		t.Fatalf("install: %+v, %v (installs %d)", got, err, f.installed)
	}

	// Flathub publishes 1.1.0; the automatic selection updates to it.
	f.head = "c2"
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Expect: "1.1.0"})
	if err != nil || got.Version != "1.1.0" || f.deployed != "c2" {
		t.Fatalf("update: %+v, %v (deployed %s)", got, err, f.deployed)
	}
	if vs := b.extensionVersions(testRef); strings.Join(vs, ",") != "1.1.0,1.0.0" {
		t.Fatalf("recorded versions: %v", vs)
	}

	// The profile pins 1.0.0: the recorded build is deployed again.
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0", Expect: "1.1.0"})
	if err != nil || got.Version != "1.0.0" || f.deployed != "c1" {
		t.Fatalf("pin: %+v, %v (deployed %s)", got, err, f.deployed)
	}
	// A second start with the pin changes nothing.
	n := f.updates
	if _, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0"}); err != nil || f.updates != n {
		t.Fatalf("pin again: %v, %d updates", err, f.updates-n)
	}
}

func TestDeployExtensionKeepsBuildOnFailure(t *testing.T) {
	ctx := context.Background()
	f := &fakeFlathub{head: "c1", versions: map[string]string{"c1": "1.0.0", "c2": "1.1.0"}}
	b := &FlatpakBackend{Dir: t.TempDir(), Run: f.run}
	inst := Installed{Path: t.TempDir()}
	if _, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef}); err != nil {
		t.Fatal(err)
	}

	// Offline: the installed build stays and is reported.
	f.offline, f.head = true, "c2"
	got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef})
	if !errors.Is(err, ErrExtensionNotUpdated) || got.Commit != "c1" {
		t.Fatalf("offline update: %+v, %v", got, err)
	}

	// Online again and updated; then the pinned old build cannot be
	// deployed: the current build stays instead of jumping elsewhere.
	f.offline = false
	if _, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef}); err != nil || f.deployed != "c2" {
		t.Fatalf("update: %v", err)
	}
	f.offline = true
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "1.0.0"})
	if !errors.Is(err, ErrExtensionNotUpdated) || got.Version != "1.1.0" || f.deployed != "c2" {
		t.Fatalf("offline pin: %+v, %v", got, err)
	}

	// No compatible build in the catalog: the installed build is kept.
	f.offline, f.head = false, "c3"
	f.versions["c3"] = "2.0.0"
	got, err = b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Keep: true})
	if err != nil || got.Commit != "c2" || f.deployed != "c2" {
		t.Fatalf("keep: %+v, %v", got, err)
	}
	// ... and nothing is installed into an installation without it.
	other := Installed{Path: t.TempDir()}
	f2 := &fakeFlathub{head: "c3", versions: f.versions}
	b.Run = f2.run
	if _, err := b.deployExtension(ctx, other, ExtensionRequest{Ref: testRef, Keep: true}); !errors.Is(err, ErrExtensionMissing) || f2.installed != 0 {
		t.Fatalf("keep without build: %v", err)
	}
}

func TestDeployExtensionUnknownPin(t *testing.T) {
	ctx := context.Background()
	// The build metadata carries no version: the catalog names it.
	f := &fakeFlathub{head: "c1", versions: map[string]string{"c1": ""}}
	b := &FlatpakBackend{Dir: t.TempDir(), Run: f.run}
	inst := Installed{Path: t.TempDir()}

	got, err := b.deployExtension(ctx, inst, ExtensionRequest{Ref: testRef, Version: "0.9.0", Expect: "1.0.0"})
	if !errors.Is(err, ErrExtensionVersionUnknown) || got.Version != "1.0.0" {
		t.Fatalf("unknown pin: %+v, %v", got, err)
	}
	// The name given by the catalog is kept for this build.
	if got, _ := b.deployedExtension(ctx, inst.Path, testRef); got.Version != "1.0.0" {
		t.Fatalf("recorded version: %+v", got)
	}
}
