# Import and export

**Import / Export** packs a launch profile into a single `.slprofile` file and adds such files to the current space.

## What an export contains

- the OBS profile of the launch profile (including stream service settings and keys),
- the scene collection of the launch profile and, optionally, further scene collections,
- the complete assets folder and every media file referenced from elsewhere,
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
