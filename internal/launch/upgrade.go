package launch

import (
	"log/slog"
	"time"

	"github.com/StudioLauncher/StudioLauncher/internal/obsver"
	"github.com/StudioLauncher/StudioLauncher/internal/space"
)

// BackupName returns the name of the launch profile, OBS profile or scene
// collection copy that keeps the settings used with OBS version last.
func BackupName(name string, last obsver.Version) string {
	return name + "-Backup-OBS-" + last.Display()
}

// lastVersion returns the OBS version prof was last started with. Profiles
// from launcher versions that did not record it fall back to the version
// last used in the space; profiles that were never started have none.
func lastVersion(sp *space.Space, prof space.Profile) (obsver.Version, bool) {
	s := prof.LastOBSVersion
	if s == "" {
		if prof.LastUsed.IsZero() {
			return obsver.Version{}, false
		}
		s = sp.Meta.LastOBSVersion
	}
	v, err := obsver.Parse(s)
	return v, err == nil
}

// backupProfileBeforeUpgrade keeps the settings of prof before it is
// started with a newer OBS version than last time: the OBS profile and the
// scene collection are copied, and a launch profile that uses the copies
// with the previous OBS version is added. If the new version does not work,
// the user starts the copy instead of restoring files by hand. Profiles
// that are pinned to an OBS version are not copied again.
func backupProfileBeforeUpgrade(sp *space.Space, prof space.Profile, v obsver.Version) []Notice {
	if prof.OBSVersion != "" {
		return nil
	}
	last, ok := lastVersion(sp, prof)
	if !ok || !last.Less(v) {
		return nil
	}
	ps, err := sp.LoadProfiles()
	if err != nil {
		slog.Warn("could not read launch profiles", "err", err)
		return nil
	}
	name := BackupName(prof.Name, last)
	for _, p := range ps {
		if p.Name == name {
			return nil
		}
	}
	fail := func(err error) []Notice {
		slog.Warn("could not keep the previous profile settings", "profile", prof.Name, "from", last.String(), "err", err)
		return []Notice{notice("notice.upgrade.backupfailed",
			"The settings of {{.Profile}} for OBS {{.Old}} could not be kept as a separate launch profile; a snapshot is in the backups folder.",
			map[string]any{"Profile": prof.Name, "Old": last.Display()})}
	}

	root := sp.OBS()
	obsProfile := BackupName(prof.OBSProfile, last)
	if _, exists := root.FindProfile(obsProfile); !exists {
		if _, err := root.DuplicateProfile(prof.OBSProfile, obsProfile); err != nil {
			return fail(err)
		}
	}
	collection := BackupName(prof.SceneCollection, last)
	if _, exists := root.FindSceneCollection(collection); !exists {
		if _, err := root.DuplicateSceneCollection(prof.SceneCollection, collection); err != nil {
			return fail(err)
		}
	}

	cp := space.NewProfile(name, obsProfile, collection)
	cp.Plugins = append([]string{}, prof.Plugins...)
	if len(prof.PluginVersions) > 0 {
		cp.PluginVersions = make(map[string]string, len(prof.PluginVersions))
		for k, val := range prof.PluginVersions {
			cp.PluginVersions[k] = val
		}
	}
	cp.DisabledLocal = append([]string(nil), prof.DisabledLocal...)
	cp.OBSVersion = last.String()
	cp.LastOBSVersion = last.String()
	cp.StartOBSVersion = last.String()
	cp.Created = time.Now()
	if err := sp.SaveProfiles(append(ps, cp)); err != nil {
		return fail(err)
	}
	slog.Info("previous profile settings kept", "profile", prof.Name, "backup", name)
	return []Notice{notice("notice.upgrade.backup",
		"OBS {{.New}} is started for the first time with {{.Profile}}. The previous settings are kept in the launch profile {{.Backup}}, which starts OBS {{.Old}}.",
		map[string]any{"Profile": prof.Name, "Backup": name, "New": v.Display(), "Old": last.Display()})}
}
