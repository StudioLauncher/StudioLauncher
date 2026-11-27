# Plugin catalog

The plugin catalog lists plugins that StudioLauncher can install. Two files in the repository belong to it:

| File | Maintained by | Purpose |
|---|---|---|
| `catalog/sources.json` | humans | which plugins exist and where their releases come from |
| `catalog/plugins.json` | `tools/catalog-gen` | verified releases with URLs and SHA-256 digests |

`plugins.json` is embedded into every build; it is the launcher's only default catalog, so the launcher never depends on project infrastructure. The *Plugin catalog* workflow regenerates it weekly and opens a pull request when something changed; merged changes reach users with the next release. The Pages workflow additionally publishes the file at `https://studiolauncher.github.io/StudioLauncher/catalog/plugins.json`, which users can add as an extra catalog to receive entries between releases.

## plugins.json

```json
{
  "schema": 1,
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
              "flatpak_ref": "com.obsproject.Studio.Plugin.MoveTransition"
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
- `module` is the file name of the plugin binary without extension (`move-transition.dll`).
- `obs_min` is inclusive, `obs_max` exclusive. Both are compared without pre-release suffix, so `obs_min: 33.0.0` includes 33.0.0 betas. Artifacts may narrow the range of their release with their own `obs_min`/`obs_max`.
- `zip` artifacts require an `https://` URL and a SHA-256 digest. The launcher refuses downloads without digest.
- Entries that violate these rules are dropped when the catalog is loaded.

Platforms: `windows-x64`, `windows-arm64`, `flatpak`.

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
      "obs_min": "30.0.0",
      "overrides": { "3.0.0": { "obs_max": "33.0.0" }, "2.9.9": { "skip": true } },
      "github": {
        "repo": "exeldro/obs-move-transition",
        "releases": 3,
        "assets": [ { "platform": "windows-x64", "pattern": "(?i)windows.*\\.zip$" } ]
      },
      "flatpak": { "ref": "com.obsproject.Studio.Plugin.MoveTransition" }
    }
  ]
}
```

The generator reads the newest non-pre-release GitHub releases, selects assets with the regular expressions, downloads them, records their digests and verifies that the module binary is found. Flatpak references are checked with `flatpak remote-info`. Failures are reported as warnings in the workflow summary; the previous entry of a plugin is kept if its source is temporarily unavailable.

### Adding a plugin

1. Add an entry to `catalog/sources.json`.
2. Run `make catalog` (or `go run ./tools/catalog-gen`) with a `GITHUB_TOKEN` to avoid API rate limits.
3. Review the diff of `catalog/plugins.json` and open a pull request.

## Custom catalogs

Organisations can host their own catalog in the same format and add its URL in **Settings**. Entries of later catalogs replace entries with the same `id` from earlier ones; the order is: embedded catalog, then custom catalogs in the listed order. An unreachable catalog never removes entries of the embedded one.
