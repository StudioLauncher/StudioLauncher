# Launch profiles

A launch profile describes *what* is started:

| Setting | Meaning |
|---|---|
| Name | Display name in the launcher |
| OBS profile | Encoder, output, audio, video and stream settings (OBS menu *Profile*) |
| Scene collection | Scenes and sources OBS opens on start (OBS menu *Scene Collection*) |
| OBS version | *Last start (x.y.z)* (default): the version the profile was last started with, or a newer version installed as an update since then. Or a fixed OBS version. Selecting the profile selects this version at the bottom; a version chosen there afterwards applies to the next start and is then remembered |
| Plugins | Third-party plugins that are loaded for this profile |

Several launch profiles can share an OBS profile or a scene collection. Deleting a launch profile keeps the OBS profile and scene collection.

If the fixed version of a profile is not installed, *OBS version* shows it as *not installed* and the version selector at the bottom as *(will be downloaded)*; **Start OBS** downloads it first and then starts the profile. Starting such a profile with another version asks for confirmation first.

## Creating OBS profiles and scene collections

The **+** buttons next to *OBS profile* and *Scene collection* create new, empty entries. OBS fills in its defaults on the first start and creates a default scene. Existing profiles and collections created inside OBS appear in the lists automatically.

## Where OBS stores its settings

All OBS settings of the regular user live in the user's own *space* inside the StudioLauncher data folder, independent of the OBS version. Switching between OBS versions therefore keeps all profiles and collections. See [data directory](../reference/data-directory.md).

## Upgrading OBS and going back

A newer OBS version may convert settings into a format that older versions do not fully understand, or may not work with a plugin that is important to you. When a launch profile starts for the first time with a newer OBS version than last time, StudioLauncher therefore keeps the previous state as a separate launch profile:

1. The OBS profile and the scene collection are copied, with `-Backup-OBS-<old version>` appended to their names (for example `Untitled-Backup-OBS-31.0.2`).
2. A new launch profile `<name>-Backup-OBS-<old version>` (for example `Standard-Backup-OBS-31.0.2`) uses these copies, the same plugins and plugin versions, and is fixed to the old OBS version.
3. A notice after the start names the new profile.

If the new version does not work, select the backup profile and click **Start OBS**; the old OBS version is selected automatically. The original profile continues with the new version. Once the new version works, the backup profile can be deleted; its OBS profile and scene collection copies are kept and can be removed in OBS (*Profile → Remove*, *Scene Collection → Remove*).

No backup profile is created for profiles that are already fixed to an OBS version, for profiles that were never started, or when a profile with the same name exists. Removing the old OBS version under **Remove versions** warns about launch profiles that still use it.

In addition, StudioLauncher copies all OBS profiles and scene collections of the space into the `backups` folder before a newer OBS version starts for the first time (the five most recent copies are kept). To restore one manually, close OBS, copy the `basic` folder of the desired backup over `obs-config/obs-studio/basic` and start the older version.
