# Plugin catalog

The plugin catalog lists plugins that StudioLauncher can install. Two files in the repository belong to it:

| File | Maintained by | Purpose |
|---|---|---|
| `catalog/sources.json` | humans | which plugins exist and where their releases come from |
| `catalog/plugins.json` | `tools/catalog-gen` | verified releases with URLs and SHA-256 digests |

Together, the OBS ranges of all releases form the compatibility list between plugin versions and OBS versions.

`plugins.json` is embedded into every build, so the launcher works without network access and never depends on project infrastructure. The *Plugin catalog* workflow regenerates it daily and commits it when something changed.

### Versioning

`revision` is an integer that `catalog-gen` increments with every content change. Unless *Settings → Load newer plugin lists* is switched off, the launcher downloads `catalog/plugins.json` from the `main` branch (`https://raw.githubusercontent.com/StudioLauncher/StudioLauncher/main/catalog/plugins.json`) and uses it instead of the embedded copy when its revision is higher. The downloaded copy is cached in `cache/catalog-project.json` and used offline as well. When the file cannot be loaded (no network, private repository) the embedded catalog is used without notice. A catalog with a higher `schema` than the launcher supports is ignored, so older launchers keep working with their embedded catalog.

## plugins.json

```json
{
  "schema": 1,
  "revision": 7,
  "generated": "2026-11-23T04:17:00Z",
  "plugins": [
    {
      "id": "move-transition",
      "name": "Move Transition",
      "module": "move-transition",
      "author": "Exeldro",
      "homepage": "https://github.com/exeldro/obs-move-transition",
      "license": "GPL-2.0",
      "description": { "en": "…", "de": "…" },
      "releases": [
        {
          "version": "3.1.2",
          "published": "2026-10-01T12:00:00Z",
          "obs_min": "30.0.0",
          "obs_max": "",
          "artifacts": [
            {
              "platform": "windows-x64",
              "format": "zip",
              "url": "https://github.com/…/move-transition-3.1.2-windows-x64.zip",
              "sha256": "<64 hex characters>",
              "size": 123456
            },
            {
              "platform": "flatpak",
              "format": "flatpak",
              "flatpak_ref": "com.obsproject.Studio.Plugin.MoveTransition",
              "flatpak_commit": "<64 hex characters>"
            }
          ]
        }
      ]
    }
  ]
}
```

### Rules

- `id` is unique, contains no `/`, `\`, `.` or spaces and never changes once published, because launch profiles store it.
- `module` is the file name of the plugin binary without extension (`move-transition.dll`). It is required for `zip` artifacts. Entries that only offer Flatpak extensions may omit it; the launcher then reads the module names from `lib/obs-plugins/*.so` of the installed extension.
- `obs_min` is inclusive, `obs_max` exclusive. Both are compared without pre-release suffix, so `obs_min: 33.0.0` includes 33.0.0 betas. Artifacts may narrow the range of their release with their own `obs_min`/`obs_max`; a release may contain several artifacts for one platform with different ranges (builds per OBS generation).
- `zip` and `nsis` artifacts require an `https://` URL and a SHA-256 digest. The launcher refuses downloads without digest.
- `flatpak` artifacts require `flatpak_ref`. `flatpak_commit` is the Flathub commit of the build that contains the release (64 hexadecimal characters); a release has at most one Flatpak artifact.
- `version` follows the plugin's own numbering; besides `x.y.z` with optional pre-release suffix, four numbers (`26.9.4.994`) are accepted and compared numerically.
- Entries that violate these rules are dropped when the catalog is loaded.

Platforms: `windows-x64`, `windows-arm64`, `flatpak`.

Formats:

| Format | Content |
|---|---|
| `zip` | ZIP archive with the plugin, see [archive layout detection](#archive-layout-detection). A ZIP archive whose only file is an NSIS installer is read like an `nsis` artifact |
| `nsis` | Windows installer built with NSIS 3 (32 or 64 bit, ANSI or Unicode, non-solid, zlib compression). The launcher never runs it: it reads the install script, takes the files that would be installed below the installation folder (`$INSTDIR`) and treats them like the content of a ZIP archive. Installers that write into the plugin folder OBS reads from ProgramData or AppData (`…\obs-studio\plugins`) are read as if that folder were the installation folder. Files for other places (system folders, the installer's own helpers) and debug symbols (`.pdb`) are left out. Older launchers do not know this format and skip such entries |
| `flatpak` | build of a Flathub extension, see `flatpak_ref` and `flatpak_commit` |

### Choosing a release

For every selected plugin the launcher uses the newest release whose range includes the started OBS version. In the launch profile a specific release can be chosen per plugin; the choice is stored in the profile and used even if the catalog does not list it as compatible, with a warning at start. If no release is listed for the OBS version and none is chosen, the plugin is skipped with a warning (on Linux, an installed extension build is kept instead).

On Linux the launcher deploys the Flathub build of the chosen release with `flatpak update --commit=<flatpak_commit>`. Flathub serves only the newest build directly but keeps the earlier ones, so every release with `flatpak_commit` can be installed again. Without a known commit the newest build on Flathub is installed.

## Plugins installed by other software (Windows)

Some vendors install their OBS plugin system wide into `C:\ProgramData\obs-studio\plugins`, for example the Elgato Stream Deck software (`StreamDeckPlugin`). OBS ignores this folder in portable mode, so StudioLauncher links the plugins found there into its own plugin tree. They are listed under *Plugins on this computer* and loaded by default; each launch profile can switch them off. If the same module is also selected from the catalog, the catalog version is used.

## Archive layout detection

ZIP archives are normalised on installation. The module binary is located by name; the data directory is searched upwards from the binary:

| Layout in the archive | Typical for |
|---|---|
| `obs-plugins/64bit/<m>.dll` + `data/obs-plugins/<m>/` | archives meant to be extracted into the OBS folder |
| `<m>/bin/64bit/<m>.dll` + `<m>/data/` | `ProgramData` layout, OBS 28–32 |
| `<m>/<m>.dll` + `<m>/data/` | layout introduced with OBS 33 |
| `<m>.dll` + `data/` | flat archives |

An artifact can name the directories explicitly instead: `"layout": { "bin": "path/to/bin", "data": "path/to/data" }`.

At launch the plugin is linked into the layout the started OBS version expects: the per-module layout in `OBS_PLUGINS_PATH` for OBS 33 and later, the flat binary directory plus `OBS_PLUGINS_DATA_PATH` before.

## sources.json

```json
{
  "plugins": [
    {
      "id": "move-transition",
      "name": "Move Transition",
      "module": "move-transition",
      "overrides": { "3.0.0": { "obs_max": "33.0.0" }, "2.9.9": { "skip": true } },
      "github": {
        "repo": "exeldro/obs-move-transition",
        "releases": 5
      },
      "flatpak": { "ref": "com.obsproject.Studio.Plugin.MoveTransition" }
    }
  ]
}
```

The generator reads the newest non-pre-release GitHub releases (default 5; releases without usable asset are skipped, at most three times as many are looked at), selects assets with the regular expressions, downloads them, records their digests and verifies that the module binary is found.

For Flatpak extensions the generator records the Flathub builds: `flatpak remote-info --log` lists the newest build and the history of earlier builds. Builds whose version is not known yet are installed into a scratch installation, newest first and up to ten per extension and run, and their version is read with `flatpak info`. Builds whose metadata carries no version are named by their date (`YYYY.M.D`). The AppStream version that `flatpak remote-info` prints may lag behind the newest build; it is used only when the extension cannot be installed. Every build becomes the Flatpak artifact of the release with its version; versions without GitHub release in the catalog get a release of their own. Builds recorded once are kept in later runs, up to 30 versions per plugin, so the catalog accumulates the builds the launcher can return to. Without the flatpak command the Flatpak artifacts of the previous catalog are kept. Failures are reported as warnings in the workflow summary; the previous entry of a plugin is kept if its source is temporarily unavailable.

| Field | Meaning |
|---|---|
| `obs_min`, `obs_max` | OBS range of all releases. Without `obs_min` the generator reads `buildspec.json` of the plugin at the release tag (the OBS version it was built against, as used by the official plugin template) and uses its major and minor version. `github.no_buildspec` disables this. |
| `github.min_version` | releases older than this version are not considered, for example releases that do not contain the module under the name given in `module` |
| `overrides` | per plugin version: `obs_min`, `obs_max` or `skip`. This is where known incompatibilities are recorded. |
| `github.assets` | optional asset rules `{ "platform", "pattern" }` with regular expressions. The format follows from the file name: `.zip` archives, `.exe` NSIS installers. A rule can carry `obs_min`/`obs_max`. With `obs_from_name: true` the first capture group of the pattern is the OBS major version the asset was built for (for example `(?i)-obs(\d+)-windows-x64\.zip$`). Without rules the Windows x64 ZIP archive is detected automatically, see below. |
| `flatpak.ref` | Flathub extension id (branch `stable`) |

Plugins without `module` or without `github` are only offered as Flatpak extensions.

### Automatic detection of Windows archives

Plugin authors name their release archives in many ways (`…-windows.zip`, `…-windows-x64.zip`, `…-windows-x64-portable.zip`, `…-windows-programdata.zip`, `…-windows-OBS33.zip`, `…-obs32-Windows-x64.zip`, `…_Windows_x86_64.zip`). Without asset rules the generator considers ZIP archives whose name contains `windows` (or `win64`) and skips 32 bit and ARM builds, installers, sources, debug symbols and `legacy` duplicates. Plain archives are preferred over `portable` and `programdata` variants; the launcher normalises all layouts.

If archive names carry an OBS major version (`obs32`, `OBS33`), one archive per major version is used. Each covers its major version up to the next one with an archive; the newest is open-ended, so it is the automatic choice for newer OBS versions until the author publishes a new build. An archive without version in the name then covers the OBS versions below the oldest named one.

### Adding a plugin

1. Add an entry to `catalog/sources.json`.
2. Run `make catalog` (or `go run ./tools/catalog-gen`) with a `GITHUB_TOKEN` to avoid API rate limits.
3. Review the diff of `catalog/plugins.json` and commit both files. Without a local run, pushing `sources.json` to `main` starts the *Plugin catalog* workflow, which commits the generated catalog.

## Custom catalogs

Organisations can host their own catalog in the same format and add its URL in **Settings**. Entries of later catalogs replace entries with the same `id` from earlier ones; the order is: embedded (or newer project) catalog, then custom catalogs in the listed order. An unreachable catalog never removes entries of the embedded one.
