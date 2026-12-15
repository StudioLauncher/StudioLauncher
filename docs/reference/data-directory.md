# Data directory

All persistent data is stored below one root directory.

## Location

The root is determined in this order:

1. the [command line](command-line.md#data-folder): `--data-dir <path>`, `--portable` (the folder of step 3, whether it holds data or not) or `--local` (the folder of step 4, likewise),
2. the environment variable `STUDIOLAUNCHER_HOME`,
3. `StudioLauncherData` next to the executable, if it contains launcher data (`state.json` or `versions.json`) or a file `studiolauncher.portable` exists next to the executable,
4. the per-user default, if it contains launcher data:

| Platform | Default |
|---|---|
| Windows | `%LOCALAPPDATA%\StudioLauncher` |
| Linux | `$XDG_DATA_HOME/StudioLauncher`, i.e. `~/.local/share/StudioLauncher` |

The local, non-roaming application data folder is used on Windows because OBS installations are several hundred megabytes large.

If neither 3 nor 4 contains data and none of the options is given, StudioLauncher starts for the first time and asks which of the two to use. Until then nothing is written to either location; the log of this step goes to `StudioLauncher-setup` in the temporary folder. The chosen folder is created with a `state.json` right away, so the next start finds it.

The folder in use is shown next to the name at the top left of the main window. Switching restarts StudioLauncher with `--data-dir` pointing to the other folder; restarts after restoring a backup also pass the folder in use. A folder passed this way counts as portable when it is the `StudioLauncherData` folder next to the executable.

On drives without directory links (FAT32, exFAT), the Windows version moves `spaces/<space>/obs-config` into `obs/…/<version>/config` for the duration of an OBS session instead of creating a junction. A file `.studiolauncher-moved` in the moved folder records its home relative to the version folder; the next start or the removal of the version moves it back.

## Layout

```text
StudioLauncher/
├── state.json                 selections, window size, settings
├── versions.json              installed OBS versions with install and last-use time
├── launcher.lock              prevents two instances on the same root
├── obs/
│   ├── windows-x64/<version>/ portable OBS from the official ZIP (Windows)
│   └── flatpak/
│       ├── <version>/         private Flatpak installation (Linux), with the plugin extensions
│       └── extensions.json    plugin extension builds installed on this computer, with their versions
├── custom-plugins/<id>/       custom plugins: plugin.json (name, load results per OBS version), files/
├── obs-module/<hash>/         StudioLauncher module for OBS (Tools menu entry)
├── plugins/<id>/<version>/<platform>/
│   ├── bin/                   module binary and its libraries
│   ├── data/                  locale files and resources
│   └── plugin.json            origin, checksum, supported OBS range
├── spaces/
│   ├── default/               the computer's regular user
│   │   ├── space.json
│   │   ├── profiles.json      launch profiles
│   │   ├── obs-config/obs-studio/   OBS configuration (profiles, scene collections, plugin settings)
│   │   ├── assets/            media referenced by scene collections
│   │   ├── backups/           configuration snapshots taken before OBS upgrades
│   │   └── xdg/               private data and cache folders for OBS on Linux
│   └── guest-<date>-<id>/     temporary guest spaces, same structure
├── run/<space>/               working folder of the running OBS session (Windows: its plugins); same place for every session of a space, removed afterwards
├── cache/                     release lists, plugin catalogs, Flathub commit index
├── downloads/                 partial downloads
├── restore-backups/<time>/    profiles and settings replaced by a restored backup
├── softgl/<key>/              Windows only, when needed: Mesa software renderer and launcher copy
└── logs/                      studiolauncher.log, .1, .2
```

## How OBS is pointed to a space

=== "Windows"

    OBS in portable mode reads its configuration from `<OBS folder>\config`. For the duration of a session StudioLauncher makes this a directory junction to `obs-config` of the active space and removes the junction afterwards. Junctions are used because they do not require administrator rights. Removing an OBS version never follows the junction.

=== "Linux"

    OBS is started inside the Flatpak sandbox with `XDG_CONFIG_HOME` set to `obs-config` of the active space and with `XDG_DATA_HOME`/`XDG_CACHE_HOME` set to the space's `xdg` folder. The space is made accessible to the sandbox with `--filesystem`.

## Files that are safe to delete

`cache/`, `downloads/`, `run/` and `softgl/` can be deleted while StudioLauncher is closed. Deleting `obs/` or `plugins/` removes downloads, which are fetched again when needed. `spaces/` holds user data and should only be deleted after exporting important profiles.
