package launch

import (
	"testing"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

func TestBackupProfileBeforeUpgrade(t *testing.T) {
	st := space.Store{Dir: t.TempDir()}
	sp, err := st.Default()
	if err != nil {
		t.Fatal(err)
	}
	root := sp.OBS()
	if _, err := root.EnsureProfile("Main"); err != nil {
		t.Fatal(err)
	}
	if _, err := root.EnsureSceneCollection("Show"); err != nil {
		t.Fatal(err)
	}
	prof := space.NewProfile("Standard", "Main", "Show")
	prof.Plugins = []string{"move"}
	prof.PluginVersions = map[string]string{"move": "3.1.0"}
	prof.LastOBSVersion = "31.0.2"
	prof.LastUsed = time.Now()
	if err := sp.SaveProfiles([]space.Profile{prof}); err != nil {
		t.Fatal(err)
	}

	// Same version: nothing to keep.
	if n := backupProfileBeforeUpgrade(&sp, prof, obsver.MustParse("31.0.2")); n != nil {
		t.Fatalf("unexpected notices: %v", n)
	}
	n := backupProfileBeforeUpgrade(&sp, prof, obsver.MustParse("32.0.1"))
	if len(n) != 1 || n[0].Key != "notice.upgrade.backup" {
		t.Fatalf("expected a backup notice, got %v", n)
	}
	ps, _ := sp.LoadProfiles()
	if len(ps) != 2 {
		t.Fatalf("expected two launch profiles, got %d", len(ps))
	}
	cp := ps[1]
	if cp.Name != "Standard-Backup-OBS-31.0.2" || cp.OBSVersion != "31.0.2" ||
		cp.OBSProfile != "Main-Backup-OBS-31.0.2" || cp.SceneCollection != "Show-Backup-OBS-31.0.2" {
		t.Errorf("unexpected backup profile: %+v", cp)
	}
	if cp.PluginVersions["move"] != "3.1.0" || len(cp.Plugins) != 1 || cp.ID == prof.ID {
		t.Errorf("plugins not copied: %+v", cp)
	}
	if _, ok := root.FindProfile(cp.OBSProfile); !ok {
		t.Error("OBS profile not copied")
	}
	if _, ok := root.FindSceneCollection(cp.SceneCollection); !ok {
		t.Error("scene collection not copied")
	}
	// The copy is not made twice, and pinned profiles are not copied.
	if n := backupProfileBeforeUpgrade(&sp, prof, obsver.MustParse("32.0.1")); n != nil {
		t.Errorf("backup made twice: %v", n)
	}
	if n := backupProfileBeforeUpgrade(&sp, cp, obsver.MustParse("32.0.1")); n != nil {
		t.Errorf("pinned profile copied: %v", n)
	}
	// A profile that was never started has nothing to keep.
	fresh := space.NewProfile("New", "Main", "Show")
	if n := backupProfileBeforeUpgrade(&sp, fresh, obsver.MustParse("32.0.1")); n != nil {
		t.Errorf("unused profile copied: %v", n)
	}
}
