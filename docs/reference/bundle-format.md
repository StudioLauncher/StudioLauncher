# Profile file format (`.slprofile`)

A profile file is a ZIP archive. Encrypted profile files are the same ZIP archive encrypted with [age](https://age-encryption.org/v1). The content is recognised from the first bytes (`PK\x03\x04` for ZIP, `age-encryption.org/` for age); the file extension is the same for both.

## Archive content

```text
manifest.json
obs-studio/basic/profiles/<profile dir>/...     the OBS profile (basic.ini, service.json, ...)
obs-studio/basic/scenes/<file>.json             one or more scene collections
assets/...                                      the assets folder of the exporting space
assets/external/<hash>/<name>                   media referenced from outside the assets folder
```

## manifest.json

```json
{
  "format": "studiolauncher-profile",
  "format_version": 1,
  "created": "2026-11-27T19:30:00Z",
  "app_version": "1.0.0",
  "obs_version": "33.0.1",
  "profile": {
    "name": "Talk show",
    "obs_profile": "Main",
    "profile_dir": "Main",
    "scene_collection": "Show",
    "collections": ["Show", "Intermission"],
    "plugins": ["move-transition"]
  }
}
```

| Field | Meaning |
|---|---|
| `format`, `format_version` | Identify the format. Importers reject newer format versions. |
| `obs_version` | OBS version last selected when exporting (informational) |
| `profile.profile_dir` | Directory name of the OBS profile inside the archive |
| `profile.collections` | Display names of all included scene collections |
| `profile.plugins` | Catalog ids; plugins are downloaded and verified on import |

## Path placeholder

Inside the scene collections every path into the assets folder, and every external media path, is replaced by the placeholder `${STUDIOLAUNCHER_ASSETS}` followed by the relative path, always with forward slashes:

```json
{ "file": "${STUDIOLAUNCHER_ASSETS}/img/logo.png" }
```

The importer replaces the placeholder with the absolute path of its own assets folder. References to files that did not exist at export time are kept unchanged.

## Encryption

Encrypted files use a single age scrypt recipient. The passphrase is the 24 character body of the export key (the key without its last four checksum characters and without dashes), see [security](../security.md). In an emergency a file can therefore be decrypted with the reference `age` tool:

```sh
age --decrypt --output profile.zip profile.slprofile
# passphrase: the first 24 characters of the key, upper case, without dashes
```

## Import limits

Importers enforce limits on the number of entries (100 000), the total extracted size (32 GiB) and the size of metadata files (64 MiB), reject entries that would be written outside the target directories and ignore unknown entries.
