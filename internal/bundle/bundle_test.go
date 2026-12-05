package bundle

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/assets"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

func TestKeyRoundTrip(t *testing.T) {
	k, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	s := k.String()
	if len(s) != 28+6 || strings.Count(s, "-") != 6 {
		t.Fatalf("unexpected display form %q", s)
	}
	parsed, err := ParseKey(strings.ToLower(strings.ReplaceAll(s, "-", " ")))
	if err != nil {
		t.Fatal(err)
	}
	if parsed != k {
		t.Fatal("parsed key differs")
	}
}

func TestKeyDetectsTypos(t *testing.T) {
	k, _ := NewKey()
	s := []byte(k.String())
	// Change one character of the body to another valid base32 letter.
	if s[0] == 'A' {
		s[0] = 'B'
	} else {
		s[0] = 'A'
	}
	if _, err := ParseKey(string(s)); !errors.Is(err, ErrKeyChecksum) {
		t.Fatalf("expected checksum error, got %v", err)
	}
	if _, err := ParseKey("ABC"); !errors.Is(err, ErrKeyFormat) {
		t.Fatalf("expected format error, got %v", err)
	}
}

// fixture creates a user space with one profile, one collection that
// references an asset inside the space and one external file.
func fixture(t *testing.T) (space.Space, space.Profile, string) {
	t.Helper()
	st := space.Store{Dir: t.TempDir()}
	sp, err := st.Default()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sp.OBS().EnsureProfile("Main"); err != nil {
		t.Fatal(err)
	}
	logo := filepath.Join(sp.AssetsDir(), "img", "logo.png")
	if err := os.MkdirAll(filepath.Dir(logo), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logo, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(t.TempDir(), "intro.mp4")
	if err := os.WriteFile(external, []byte("mp4"), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := sp.OBS().EnsureSceneCollection("Show")
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := assets.Load(col.File)
	doc.(map[string]any)["sources"] = []any{
		map[string]any{"name": "Logo", "settings": map[string]any{"file": filepath.ToSlash(logo)}},
		map[string]any{"name": "Intro", "settings": map[string]any{"local_file": filepath.ToSlash(external)}},
		map[string]any{"name": "Gone", "settings": map[string]any{"file": "/does/not/exist.png"}},
	}
	if err := assets.Save(col.File, doc); err != nil {
		t.Fatal(err)
	}
	p := space.NewProfile("Stream", "Main", "Show")
	p.Plugins = []string{"move-transition"}
	return sp, p, external
}

func roundTrip(t *testing.T, key *Key) {
	sp, prof, _ := fixture(t)
	var buf bytes.Buffer
	sum, err := Export(&buf, ExportOptions{Space: sp, Profile: prof, AppVersion: "test", Key: key})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Collections != 1 || sum.AssetFiles != 1 || sum.ExternalFiles != 1 || len(sum.Missing) != 1 {
		t.Fatalf("summary = %+v", sum)
	}
	file := filepath.Join(t.TempDir(), "export"+Extension)
	if err := os.WriteFile(file, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	enc, err := Probe(file)
	if err != nil || enc != (key != nil) {
		t.Fatalf("Probe = %v, %v", enc, err)
	}

	guests := space.Store{Dir: t.TempDir()}
	guest, err := guests.NewGuest("export")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import(file, key, guest)
	if err != nil {
		t.Fatal(err)
	}
	if res.Profile.OBSProfile != "Main" || res.Profile.SceneCollection != "Show" || res.Profile.Plugins[0] != "move-transition" {
		t.Fatalf("profile = %+v", res.Profile)
	}
	col, ok := guest.OBS().FindSceneCollection("Show")
	if !ok {
		t.Fatal("collection missing after import")
	}
	doc, _ := assets.Load(col.File)
	refs := assets.References(doc)
	wantLogo := filepath.ToSlash(filepath.Join(guest.AssetsDir(), "img", "logo.png"))
	found := map[string]bool{}
	for _, r := range refs {
		found[r] = true
		if assets.Within(r, guest.AssetsDir()) {
			if _, err := os.Stat(filepath.FromSlash(r)); err != nil {
				t.Errorf("referenced file missing after import: %s", r)
			}
		}
	}
	if !found[wantLogo] {
		t.Errorf("logo not rebased: %v", refs)
	}
	if !found["/does/not/exist.png"] {
		t.Errorf("missing file reference should be kept unchanged: %v", refs)
	}
	if len(res.Missing) != 1 || res.Missing[0] != "/does/not/exist.png" || len(res.MediaFolders) != 0 {
		t.Errorf("missing = %v, media folders = %v", res.Missing, res.MediaFolders)
	}

	// A second import into the same space must not overwrite anything.
	res2, err := Import(file, key, guest)
	if err != nil {
		t.Fatal(err)
	}
	if !res2.Renamed || res2.Profile.OBSProfile != "Main (Import)" || res2.Profile.SceneCollection != "Show (Import)" {
		t.Fatalf("second import = %+v", res2.Profile)
	}
	if res2.AssetsRoot == guest.AssetsDir() {
		t.Fatal("second import must use a separate assets directory")
	}
}

func TestRoundTripPlain(t *testing.T) { roundTrip(t, nil) }

func TestRoundTripEncrypted(t *testing.T) {
	k, _ := NewKey()
	roundTrip(t, &k)
}

func TestWrongKey(t *testing.T) {
	sp, prof, _ := fixture(t)
	k1, _ := NewKey()
	k2, _ := NewKey()
	file := filepath.Join(t.TempDir(), "x"+Extension)
	f, _ := os.Create(file)
	if _, err := Export(f, ExportOptions{Space: sp, Profile: prof, Key: &k1}); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	guest, _ := space.Store{Dir: t.TempDir()}.NewGuest("x")
	if _, err := Import(file, &k2, guest); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("expected ErrWrongKey, got %v", err)
	}
	if _, err := Import(file, nil, guest); !errors.Is(err, ErrKeyRequired) {
		t.Fatalf("expected ErrKeyRequired, got %v", err)
	}
}

func TestMediaFoldersAndSkipExternal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		register bool
		skip     bool
	}{{"media folder", true, false}, {"skip external", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			sp, prof, external := fixture(t)
			folder := filepath.Dir(external)
			if tc.register {
				sp.Meta.MediaFolders = []string{folder}
			}
			var buf bytes.Buffer
			sum, err := Export(&buf, ExportOptions{Space: sp, Profile: prof, SkipExternal: tc.skip})
			if err != nil {
				t.Fatal(err)
			}
			if sum.ExternalFiles != 0 || (tc.register && (len(sum.MediaFolders) != 1 || sum.Skipped != 0)) || (tc.skip && sum.Skipped != 1) {
				t.Fatalf("summary = %+v", sum)
			}
			file := filepath.Join(t.TempDir(), "export"+Extension)
			if err := os.WriteFile(file, buf.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			guest, _ := space.Store{Dir: t.TempDir()}.NewGuest("x")
			res, err := Import(file, nil, guest)
			if err != nil {
				t.Fatal(err)
			}
			col, _ := guest.OBS().FindSceneCollection("Show")
			doc, _ := assets.Load(col.File)
			if refs := strings.Join(assets.References(doc), "\n"); !strings.Contains(refs, filepath.ToSlash(external)) {
				t.Errorf("the path into the media folder changed: %s", refs)
			}
			reopened, err := space.Store{Dir: filepath.Dir(guest.Root)}.Open(guest.ID)
			if err != nil {
				t.Fatal(err)
			}
			if tc.register && (len(res.MediaFolders) != 1 || len(reopened.Meta.MediaFolders) != 1 || reopened.Meta.MediaFolders[0] != folder) {
				t.Errorf("media folders: result %v, space %v", res.MediaFolders, reopened.Meta.MediaFolders)
			}
			if tc.skip && len(reopened.Meta.MediaFolders) != 0 {
				t.Errorf("media folders registered without media folders: %v", reopened.Meta.MediaFolders)
			}
		})
	}
}
