# Backup file format

A full backup consists of up to three parts:

```text
[launcher executable] [payload] [trailer]
```

| Part | Content |
|---|---|
| launcher executable | the StudioLauncher program file; only in self-extracting backups. Windows and Linux ignore data appended to an executable, so the file still runs. |
| payload | a ZIP archive, optionally encrypted with [age](https://age-encryption.org) (scrypt passphrase recipient, work factor 18) |
| trailer | 64 bytes at the end of the file, little endian |

## Trailer

| Offset | Size | Content |
|---|---|---|
| 0 | 8 | magic `SLBACKUP` |
| 8 | 4 | trailer version, currently 1 |
| 12 | 4 | flags; bit 0: payload is encrypted |
| 16 | 8 | offset of the payload from the start of the file |
| 24 | 8 | length of the payload |
| 32 | 32 | SHA-256 of the payload |

A `.slbackup` file has the payload at offset 0. The launcher checks at start whether its own file ends with a trailer and then shows the restore wizard (`--skip-restore` starts normally instead).

## Payload

```text
backup.json                                 manifest
state.json                                  launcher settings
space/space.json                            the regular user's space
space/profiles.json                         launch profiles
space/obs-config/obs-studio/...             OBS configuration
space/assets/...                            assets folder
space/assets/external/<hash>/<name>         media referenced from outside the assets folder
space/xdg/...                               Linux data folder of OBS (without cache)
obs/<folder>/...                            OBS versions (optional, Windows)
versions.json                               registry of the included OBS versions (optional)
plugins/...                                 downloaded plugins (optional)
custom-plugins/...                          custom plugins (always; they cannot be downloaded again)
```

Media paths in scene collections are stored with the placeholder `${STUDIOLAUNCHER_ASSETS}` for the assets folder, as in [profile exports](bundle-format.md), and rewritten to the new assets folder on restore. Media in the [media folders](../user-guide/assets.md#media-folders) listed in `space/space.json` (`media_folders`) are not included, nor, if the backup was made with *Leave out media outside the assets folder*, other media outside the assets folder; their paths stay as they are. Entries are compressed as in profile exports.

`backup.json`:

```json
{
  "format": "studiolauncher-backup",
  "format_version": 1,
  "created": "2026-11-28T18:00:00Z",
  "app_version": "1.2.0",
  "platform": "windows",
  "source_root": "C:\\Users\\Anna\\AppData\\Local\\StudioLauncher",
  "assets_root": "C:\\Users\\Anna\\AppData\\Local\\StudioLauncher\\spaces\\default\\assets",
  "obs_versions": ["32.0.2", "31.1.2"],
  "selected_version": "32.0.2",
  "runtimes": true,
  "runtime_dirs": ["obs/windows-x64"],
  "profiles": 4,
  "collections": 6,
  "files": 812,
  "bytes": 1234567890
}
```

OBS versions are only restored on the operating system they were backed up on, and only into the folders listed in `runtime_dirs` below `obs/`. Installation paths in `versions.json` are moved to the new data folder.

## Emergency access

The payload of an encrypted backup can be decrypted with the standalone `age` tool after cutting it out of the file, for example with Python:

```python
import struct
data = open("backup.exe", "rb").read()
_, _, flags, offset, length = struct.unpack("<8sIIQQ", data[-64:-32])
open("payload.age", "wb").write(data[offset:offset + length])
```

`age -d payload.age > payload.zip` then asks for the password.
