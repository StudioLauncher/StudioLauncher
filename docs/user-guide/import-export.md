# Import and export

**Import / Export** packs a launch profile into a single `.slprofile` file and adds such files to the current space.

## What an export contains

- the OBS profile of the launch profile (including stream service settings and keys),
- the scene collection of the launch profile and, optionally, further scene collections,
- the complete assets folder and every media file referenced from elsewhere, except media in [media folders](assets.md#media-folders); with **Leave out media outside the assets folder**, media from elsewhere stay out as well and their paths stay unchanged,
- the list of plugins (plugins themselves are downloaded again on import, verified against the catalog).

## Encrypted export (recommended)

1. Choose **Export profile…**, select additional scene collections if needed and keep **Encrypted (recommended)**.
2. Choose where to save the file.
3. A QR code and a key such as `K7QF-2MXA-…` are shown. Scan the QR code with your phone's camera and save the text it shows, for example in a note or a password manager.
4. Confirm **I have saved the key on my phone** and click **Export**.

The key is shown only once and is not stored anywhere by StudioLauncher. Without the key the file cannot be opened. Details are described on the [security page](../security.md).

## Unencrypted export

An unencrypted export can be opened by anyone who has the file, including stream keys and passwords in the OBS profile. StudioLauncher asks for an explicit confirmation before writing it. Use it only for files that stay in a safe place.

## Import

**Import profile…** asks for the file and, for encrypted files, for the key. Typing errors in the key are detected before decryption; capital letters and dashes are optional.

Existing OBS profiles and scene collections are never overwritten. If a name is taken, the imported item gets the suffix *(Import)*. Imported media go into the assets folder; if it already contains files, they are placed in a separate sub folder `assets/imported/…`.

The media folders of the exporting computer are registered as media folders. StudioLauncher reports media folders and media that do not exist on this computer; set the folders to their place under **Media folders...** in the assets section.

## Taking over an installed OBS

**Import / Export → Take over installed OBS...** takes over an OBS Studio installed the regular way (Windows installer, package manager or Flathub on Linux):

- **Profiles, scene collections and plugin settings** are copied. What already exists in StudioLauncher stays unchanged; the installed OBS itself is not modified.
- A **launch profile** with the OBS profile and scene collection used last is created.
- **Plugins**: plugins from the catalog are selected in the launch profile and downloaded verified. Other plugins become [custom plugins](plugins.md#custom-plugins), including their helper libraries and data. If OBS loaded a plugin last time, that is recorded for its version. Plugins in `C:\ProgramData\obs-studio\plugins` (for example from the Stream Deck software) are loaded by StudioLauncher anyway. Plugins from distribution packages cannot be taken over because they are built for the system OBS; if the catalog has them, they are selected from there.
- **Media**: scenes store media with absolute paths such as `C:\Users\Anna\Videos\intro.mp4`. They stay where they are and keep working on this computer; exports and full backups include them. *Copy media into the assets folder* (off by default) copies them into the assets folder (`assets/collected/...`) and points the scenes to them; with large collections this can be many gigabytes. Folders with large collections can be registered as [media folders](assets.md#media-folders) instead.
- **OBS version**: the version of the installed OBS is offered and downloaded after the take-over, if StudioLauncher offers it.

The first start offers the same take-over.

## Full backup (moving to a new computer)

**Import / Export → Create full backup...** saves everything at once: all launch profiles, OBS profiles, scene collections, the assets folder, media that scenes use from outside the assets folder, custom plugins and the launcher settings. Guest spaces are not included. Media in [media folders](assets.md#media-folders) are not included; the list of media folders is.

| Option | Meaning |
|---|---|
| **Protect with a password** (default) | The backup is encrypted with the password (at least 8 characters). Without the password it cannot be restored; it is not stored anywhere. |
| **Without password and encryption** | Only after explicit confirmation; anyone with access to the file can read stream keys and passwords. |
| **Self-extracting** (default) | The backup file contains StudioLauncher itself (`.exe` on Windows, `.run` on Linux). Without this option a `.slbackup` file is written. |
| **Leave out media outside the assets folder** | Keeps the backup small. The paths stay as they are; transfer the media separately and set their folders to the new place as media folders. |
| **Include OBS versions and plugins** (Windows only) | Makes the backup several hundred megabytes larger per OBS version. Without it, OBS versions are downloaded again when restoring. On Linux, OBS and plugins always come from Flathub again. |

A checksum in the file detects damaged or incomplete backups before anything is written.

### Restoring on a new computer

1. Copy the self-extracting backup to the new computer and start it. On Linux, make the file executable first (`chmod +x StudioLauncher-Backup-….run`).
2. Enter the password.
3. Choose whether StudioLauncher is installed (Windows: `%LOCALAPPDATA%\Programs\StudioLauncher`, Linux: `~/.local/bin`) and added to the start menu, and which OBS versions are downloaded afterwards.
4. **Restore**. StudioLauncher then starts and downloads the selected OBS versions.

A `.slbackup` file or a backup made on another operating system is restored in a running StudioLauncher with **Import / Export → Restore backup...**; StudioLauncher restarts afterwards. A Windows backup can be restored on Linux this way (without the OBS versions).

Existing profiles and settings at the target are not deleted but moved to `restore-backups/<date>` in the data folder. OBS versions and plugins that are already installed are kept.

If the program file is signed, appending the backup invalidates the signature; Windows SmartScreen may therefore warn about the self-extracting file.
