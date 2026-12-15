# Architecture

StudioLauncher is a single Go program. The user interface uses [Fyne](https://fyne.io); everything else is plain Go with a small set of established libraries:

| Library | Purpose |
|---|---|
| `fyne.io/fyne/v2` | GUI toolkit, translations (go-i18n), system tray |
| `filippo.io/age` | encryption of exported profiles |
| `github.com/skip2/go-qrcode` | QR code for the export key |
| `github.com/Masterminds/semver/v3` | version comparison |

Downloads, archives, JSON and processes use the standard library.

## Packages

```text
cmd/studiolauncher     entry point: data directory, logging, instance lock, window or command line
catalog                embedded plugin catalog (plugins.json) and its URL
internal/
  appdir               resolution of the data root and its layout
  jsonfile             atomic JSON files
  obsver               OBS version parsing/comparison (beta10 > beta5)
  ghrelease            GitHub releases API client with ETag cache
  download             HTTP download with progress and SHA-256 verification
  archive              safe ZIP/tar.gz extraction, ZIP writing with a method per file
  fsutil               link-safe recursive delete, junctions, hard-link trees
  obsconfig            OBS configuration: profiles, scene collections, plugin manager state
  flatpakinfo          parsing of `flatpak info` and `flatpak remote-info` output
  obsruntime           install/remove/start OBS versions (ZipBackend, FlatpakBackend), Flatpak plugin builds
  plugin               catalog model, plugin store, per-launch plugin tree
  assets               discovery and rebasing of media paths in scene collections
  space                user and guest spaces, launch profiles
  bundle               export/import of profiles, export key, age encryption
  backup               full backups, self-extracting container, restore
  launch               application service used by the UI and the command line (setup, start, catalog, maintenance)
  state                launcher settings and selections
  softgl               Windows software OpenGL fallback (embedded Mesa, relaunch)
  integration          start menu, desktop shortcut, Windows app list entry
  sysobs               detection of regularly installed OBS and its plugins
  obsplugin            embedded StudioLauncher module for OBS (Tools menu entry)
  elevate              start OBS with administrator rights on Windows (UAC helper)
  vcredist             check for and install the Visual C++ runtime OBS needs (Windows)
  nsis                 read the plugin files out of NSIS installers without running them
  virtualcam           virtual camera: register the filter on Windows, check v4l2loopback on Linux
  branding             logo for windows, tray and desktop entry (icon files from tools/icongen)
  cli                  command line: options, --set, --list, work without window (--headless)
  legal                license texts of the third-party code in the build (from tools/notices)
  logging, instance, buildinfo
  ui                   Fyne user interface
tools/
  nextversion          next release version from Git tags (release workflow)
  changelog            release notes from CHANGELOG.md and its update after a release (release workflow)
  notices              license texts of the linked third-party code for internal/legal (build workflow)
  catalog-gen          generates catalog/plugins.json from catalog/sources.json (GitHub releases, Flathub builds)
  softgl-pack          compresses the Mesa DLLs for internal/softgl (build workflow)
  icongen              derives the icon files from internal/branding/icon.png
  winres               Windows resources (program icon, version) as .syso (build workflow)
```

Dependencies point downwards only: `ui` and `cli` → `launch` → domain packages → helpers. No package besides `ui` imports Fyne, so the whole core, including the command line, is tested without a display or C compiler. `cmd/studiolauncher` connects both front ends; it passes the few things the command line needs from the user interface (translated texts) to `cli`.

## Start sequence

```text
UI "Start OBS"
 └─ launch.Service.Start
     ├─ obsconfig: ensure OBS profile and scene collection exist
     ├─ assets: rebase media paths if the assets folder moved
     ├─ newer OBS version than last time: backup launch profile with copies of
     │  OBS profile and scene collection, fixed to the previous version
     ├─ backup configuration if a newer OBS version starts for the first time
     ├─ plugin: resolve plugins for OBS version and platform, download if needed
     ├─ obsruntime.Backend.Prepare
     │    Windows: junction <obs>/config -> space/obs-config, plugin tree in run/<id>,
     │             obs64.exe --portable --disable-updater --profile --collection
     │    Linux:   flatpak extensions + plugin manager state,
     │             flatpak run --command=env … XDG_CONFIG_HOME=… obs …
     ├─ start process (Windows: via elevate helper unless disabled),
     │  record last use of version and profile (including OBS version)
     └─ wait in background; afterwards remove junction and run/<id>
```

## Design decisions

**Portable mode plus junction (Windows).** OBS supports a portable configuration next to its binaries but no configurable configuration directory. A directory junction redirects that location into the active space for the duration of one session. Junctions, unlike symbolic links, do not require administrator rights or Developer Mode. `fsutil.RemoveTree` never descends into links, so deleting an OBS version cannot delete user data; a test covers this. FAT32 and exFAT, the usual formats of USB sticks, support no junctions; there the configuration directory is renamed into the OBS installation for the session and back afterwards (`obsruntime.attachConfig`, `RecoverConfig`). Removing a version first moves such a directory back.

**One setup path for window and command line.** Preparing a launch profile from the command line (`launch.Service.Setup`) selects or creates the profile, applies OBS version and plugins and installs what is missing. The window runs it in a progress dialog after it has opened (`ui.Startup`), the command line without window in `cli.Headless`; both then start OBS through `launch.Service.Start`, so the behaviour cannot drift apart. Everything is checked before the profile is saved, so a mistyped plugin id changes nothing. Without window the launcher stays until OBS exits, as it must undo the session changes (junction, plugin tree), and forwards the exit code of OBS for service managers. Release builds for Windows are GUI programs; `cmd/studiolauncher` attaches to the console of the starting process only for output of the command line, because a window attached to a console would close with it.

**Choosing the data folder before opening it.** On the first start no data folder exists, and the user chooses between the per-user folder and a portable folder next to the program file. `main` keeps logging in a temporary folder and holds no lock until then; `ui.RunFirstStart` receives an opener that creates the folder, moves logging, takes the instance lock and returns the service, and continues in the same window.

**One Flatpak installation per version (Linux).** Flatpak deploys one commit per application and installation. Separate installations (selected with `FLATPAK_USER_DIR`) keep versions independent at the cost of disk space for duplicated runtimes. The `Version` shown by `flatpak remote-info` comes from the remote's AppStream data and always names the newest release, so it cannot identify historic builds. Builds are therefore assigned to OBS releases by date (GitHub publication time windows, one `remote-info --log` call for the whole list) and verified after installation with `flatpak info`, which reads the version of the deployed build. All flatpak queries run with `LC_ALL=C` because field names in its output are translated.

**Plugin trees per launch.** Plugins are stored once in a normalised layout and hard-linked into a temporary directory in the layout the started OBS version expects: per module in `OBS_PLUGINS_PATH` for OBS 33 and later, flat binaries plus `OBS_PLUGINS_DATA_PATH` before. Plugins not selected in a launch profile are therefore not visible to OBS, and the OBS installation stays untouched. OBS from Flathub ignores `OBS_PLUGINS_PATH`; there, plugins that are not Flatpak extensions (custom plugins, the StudioLauncher module) are linked into `obs-studio/plugins/<module>/bin/64bit` of the space's configuration, the user plugin folder that Flatpak OBS reads below `XDG_CONFIG_HOME` in all versions. These folders carry a marker file and are removed after the session and at the next start.

**Software rendering by relaunch (Windows).** Fyne renders with OpenGL 2.1, and its OpenGL binding imports `opengl32.dll` statically. Windows resolves that import before any Go code runs and searches the directory of the executable first. A Direct3D-based renderer would require a different GUI toolkit; instead, Windows builds embed Mesa's `opengl32.dll` and `libgallium_wgl.dll` (llvmpipe, about 24 MB compressed). When Fyne reports that it cannot create a window, the launcher records the fallback in `state.json`, unpacks Mesa together with a hard link (or copy) of its own executable into `softgl/<key>/` and starts that copy with `GALLIUM_DRIVER=llvmpipe`. The copy learns the original executable from `STUDIOLAUNCHER_EXE`, so portable mode and desktop integration keep referring to the file the user started. The key covers the payload and the executable's size and modification time, so updates produce a fresh copy. OBS does not inherit these variables.

**Compatibility list in the catalog.** Which plugin release works with which OBS version is recorded as OBS ranges per release and artifact. The generator derives the lower bound from the plugin's `buildspec.json`; curated overrides in `sources.json` add known incompatibilities. The launcher picks the newest compatible release automatically and lets a launch profile pin any listed release. The catalog carries a revision, so a launcher only replaces its embedded copy by a downloaded one that is actually newer.

**System wide plugins (Windows).** OBS skips `ProgramData\obs-studio\plugins` in portable mode. Plugins that other software installs there, such as the Stream Deck integration, are therefore detected by the launcher and linked into the per-launch plugin tree like store plugins.

**Custom plugins without compatibility data.** Plugins the user provides cannot be verified. OBS modules are recognised by their exported `obs_module_load` (ELF dynamic symbols, PE export table), so helper libraries next to them do not matter. Instead of guessing compatibility, the launcher loads selected custom plugins with every OBS version and reads the "Loaded Modules" list at the end of OBS' start-up log after the session; the result is stored per OBS version and shown when the version changes.

**OBS module in C without OBS headers.** The StudioLauncher module (`obs-plugin/`) exports the four functions OBS requires and resolves `obs_frontend_add_tools_menu_item` at run time. It reports the libobs API of OBS 27, so one build loads in every later OBS version, and it does not use Qt, whose binary interface changes between OBS generations. Its configuration (translated menu text, assets folder) comes from environment variables set by the launcher.

**Spaces.** All OBS configuration of a person lives in a space. Guest mode is a second space, which makes complete removal a single directory deletion.

**Path rebasing instead of relative paths.** OBS stores absolute paths. Instead of patching OBS, scene collections are rewritten when the assets folder moves and on export/import. Documents are processed generically with `json.Number`, so no OBS schema knowledge is required and values round-trip exactly.

**Self-extracting backups by appending.** A full backup is the launcher executable followed by the payload and a fixed-size trailer. Executables tolerate appended data, so no separate installer or extractor is needed: the launcher checks the end of its own file at start. The same container without executable is the `.slbackup` file, which any launcher can import, also on another operating system.

**No custom crypto.** Exports use the age format. The only project-specific part is the key encoding (base32 plus checksum), which carries no cryptographic responsibility.

## Testing

- Unit tests cover every core package, including archive traversal, link-safe deletion, layout detection, plugin trees for both OBS layouts, path rebasing, export/import round trips with and without encryption, Flatpak output parsing and the complete start sequence with a fake backend.
- `internal/ui/translations` checks that every UI string has a translation in every language file, without building the GUI.
- CI runs the tests on Linux and Windows and builds release binaries for both platforms.
