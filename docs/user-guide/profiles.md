# Launch profiles

A launch profile describes *what* is started:

| Setting | Meaning |
|---|---|
| Name | Display name in the launcher |
| OBS profile | Encoder, output, audio, video and stream settings (OBS menu *Profile*) |
| Scene collection | Scenes and sources OBS opens on start (OBS menu *Scene Collection*) |
| Plugins | Third-party plugins that are loaded for this profile |

Several launch profiles can share an OBS profile or a scene collection. Deleting a launch profile keeps the OBS profile and scene collection.

## Creating OBS profiles and scene collections

The **+** buttons next to *OBS profile* and *Scene collection* create new, empty entries. OBS fills in its defaults on the first start and creates a default scene. Existing profiles and collections created inside OBS appear in the lists automatically.

## Where OBS stores its settings

All OBS settings of the regular user live in the user's own *space* inside the StudioLauncher data folder, independent of the OBS version. Switching between OBS versions therefore keeps all profiles and collections. See [data directory](../reference/data-directory.md).

!!! warning "Downgrades"
    A newer OBS version may convert settings into a format that older versions do not fully understand. Before a newer OBS version starts for the first time, StudioLauncher therefore copies all OBS profiles and scene collections into the `backups` folder of the space (the five most recent copies are kept). To go back, close OBS, copy the `basic` folder of the desired backup over `obs-config/obs-studio/basic` and start the older version.
