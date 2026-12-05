package launch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/StudioLauncher/StudioLauncher/internal/appdir"
	"github.com/StudioLauncher/StudioLauncher/internal/assets"
)

func TestMediaFoldersAndCollect(t *testing.T) {
	layout := appdir.Layout{Root: t.TempDir()}
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	svc, _ := New(layout)
	sp, err := svc.Spaces.Default()
	if err != nil {
		t.Fatal(err)
	}
	ext := t.TempDir()
	library := filepath.Join(ext, "library")
	touch(t, filepath.Join(library, "intro.mp4"))
	if err := os.WriteFile(filepath.Join(ext, "logo.png"), []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	slash := filepath.ToSlash
	col := filepath.Join(sp.OBS().ScenesDir(), "Show.json")
	if err := assets.Save(col, map[string]any{"name": "Show", "sources": []any{
		map[string]any{"settings": map[string]any{"file": slash(filepath.Join(library, "intro.mp4"))}},
		map[string]any{"settings": map[string]any{"file": slash(filepath.Join(ext, "logo.png"))}},
	}}); err != nil {
		t.Fatal(err)
	}

	// Registration: invalid folders are refused, a parent replaces its
	// children.
	if err := svc.AddMediaFolder(&sp, filepath.Join(ext, "missing")); !errors.Is(err, ErrMediaFolderInvalid) {
		t.Errorf("missing folder: %v", err)
	}
	if err := svc.AddMediaFolder(&sp, sp.Root); !errors.Is(err, ErrMediaFolderAssets) {
		t.Errorf("folder with the assets folder: %v", err)
	}
	if err := svc.AddMediaFolder(&sp, library); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddMediaFolder(&sp, library); !errors.Is(err, ErrMediaFolderNested) {
		t.Errorf("registered twice: %v", err)
	}
	reopened, _ := svc.Spaces.Default()
	if len(reopened.Meta.MediaFolders) != 1 || reopened.Meta.MediaFolders[0] != library {
		t.Errorf("saved media folders = %v", reopened.Meta.MediaFolders)
	}

	// Collecting skips the media folder and reports what was copied.
	st, err := svc.CollectMedia(sp, "Show")
	if err != nil {
		t.Fatal(err)
	}
	if st.Items != 1 || st.Files != 1 || st.Bytes != 5 {
		t.Errorf("stats = %+v", st)
	}
	doc, _ := assets.Load(col)
	refs := strings.Join(assets.References(doc), "\n")
	if !strings.Contains(refs, slash(library)+"/intro.mp4") || !strings.Contains(refs, slash(sp.AssetsDir())+"/collected/") {
		t.Errorf("references after collecting:\n%s", refs)
	}

	// Relocating points the paths to the new place.
	moved := filepath.Join(ext, "moved")
	if err := os.Rename(library, moved); err != nil {
		t.Fatal(err)
	}
	if got := MissingMediaFolders(sp); len(got) != 1 {
		t.Errorf("missing = %v", got)
	}
	n, err := svc.RelocateMediaFolder(&sp, library, moved)
	if err != nil || n != 1 {
		t.Fatalf("relocate: %d, %v", n, err)
	}
	doc, _ = assets.Load(col)
	if refs := strings.Join(assets.References(doc), "\n"); !strings.Contains(refs, slash(moved)+"/intro.mp4") {
		t.Errorf("references after relocating:\n%s", refs)
	}
	if len(sp.Meta.MediaFolders) != 1 || sp.Meta.MediaFolders[0] != moved || len(MissingMediaFolders(sp)) != 0 {
		t.Errorf("media folders = %v", sp.Meta.MediaFolders)
	}

	// A parent folder replaces the registered child.
	if err := svc.AddMediaFolder(&sp, ext); err != nil {
		t.Fatal(err)
	}
	if len(sp.Meta.MediaFolders) != 1 || sp.Meta.MediaFolders[0] != ext {
		t.Errorf("after adding the parent: %v", sp.Meta.MediaFolders)
	}
	if err := svc.RemoveMediaFolder(&sp, ext); err != nil || len(sp.Meta.MediaFolders) != 0 {
		t.Errorf("remove: %v, %v", sp.Meta.MediaFolders, err)
	}
}
