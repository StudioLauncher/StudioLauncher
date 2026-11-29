# Security

This page describes what StudioLauncher protects, how, and where its limits are. Vulnerabilities should be reported privately as described in [SECURITY.md](https://github.com/StudioLauncher/StudioLauncher/blob/main/SECURITY.md).

## Encrypted exports

### Goal

An exported profile can contain stream keys and account tokens. The file is often transported over untrusted channels (USB sticks, e-mail, cloud storage) and stored on shared computers. Opening it must require **the file and a key that lives somewhere else** – typically on the owner's phone – and nobody else, including the StudioLauncher project, must be able to recover the key.

### Design

- On export, StudioLauncher generates **120 random bits** with the operating system's cryptographic random number generator.
- The bits are encoded with the RFC 4648 base32 alphabet into 24 characters. Four checksum characters (20 bits of SHA-256 over a domain tag and the key) are appended, so typing errors are detected before decryption. The key is shown in seven groups of four characters, e.g. `K7QF-2MXA-…`.
- The key is shown once, as text and as QR code. The QR code contains plain text ("StudioLauncher", the file name and the key), so any camera app can read and copy it without a special app. StudioLauncher never writes the key to disk or to the log.
- The archive is encrypted with [age](https://age-encryption.org) using a scrypt recipient with the 24 key characters as passphrase. age provides authenticated encryption (ChaCha20-Poly1305 in 64 KiB chunks); a modified file is rejected.
- The scrypt work factor is 2<sup>15</sup>. Key stretching is not what protects a 120 bit random key – exhaustive search is infeasible regardless – so a low work factor keeps decryption fast on slow guest computers.

### Why not a TOTP authenticator?

Authenticator apps produce six-digit codes from a secret that never leaves the phone. To check such a code, the verifying side needs the same secret; without a server it would have to be stored in the file itself, and a six-digit code alone has only 20 bits and can be guessed offline in seconds. A TOTP code therefore cannot serve as decryption key for an offline file. Storing a high-entropy key on the phone (via QR code) achieves the intended "file plus phone" property without these weaknesses.

### Unencrypted exports

Unencrypted exports are plain ZIP files. StudioLauncher asks for explicit confirmation and explains that stream keys and passwords become readable.

## Full backups

Full backups are protected with a password chosen by the user instead of a generated key, because they are typically restored by the same person on a new computer. The payload is encrypted with age using a scrypt recipient with the age default work factor of 2<sup>18</sup>, which makes guessing passwords expensive; StudioLauncher requires at least 8 characters. A SHA-256 checksum in the file trailer detects damage before anything is written; age additionally authenticates the content. On restore, archive paths are checked against path traversal, and OBS versions are only written into the OBS folders of the data folder. Data that a restore replaces is moved aside, never deleted. Unencrypted backups require explicit confirmation.

## Downloads

| Download | Integrity check |
|---|---|
| OBS for Windows | HTTPS from GitHub; SHA-256 from the GitHub release asset digest or, for older releases, from the checksum list in the official release notes |
| OBS for Linux | Flatpak verifies Flathub's signed OSTree commits |
| Plugins (ZIP) | HTTPS only; SHA-256 from the catalog is mandatory. The catalog generator downloads each artifact once, records its digest and verifies its layout |
| Plugins (installer, for example SE.Live) | as ZIP archives. The installer is never executed; only the files for the OBS folder are read out of it, with limits on size and paths that cannot leave the plugin folder |
| Plugins (Flatpak) | Verified by Flatpak |
| Plugin catalog | embedded in the program; a newer revision is read over HTTPS from the project repository on GitHub. Its artifacts carry the same mandatory checksums |
| Visual C++ Redistributable (Windows) | HTTPS from Microsoft's permanent link `aka.ms/vc14/vc_redist.x64.exe`; redirects only to `microsoft.com` hosts. Before it runs, the file is locked against changes and must carry a valid Authenticode signature by *Microsoft Corporation*; it is started directly with administrator rights, so the Windows prompt shows Microsoft as verified publisher |
| Software renderer (Windows) | Mesa from mesa-dist-win is downloaded by the build workflow, verified against a pinned SHA-256 and embedded into the program |

Archives are extracted with protection against path traversal ("zip slip") and size limits; symbolic links in archives are ignored.

## Guest mode clean-up

Removing a guest space deletes the guest's OBS configuration (including stream keys), scene collections, assets and the private data and cache folders OBS used during the session. On Linux, `~/.var/app/com.obsproject.Studio` is removed as well if it was created by the guest session.

Limits: StudioLauncher cannot remove data written outside its control, such as files a guest saved elsewhere (recordings in a folder chosen in OBS), drivers or system components installed separately, web browser sessions opened from OBS docks, or data recovered with forensic tools from the storage medium. Deletion uses the regular file system functions.

## Process isolation

StudioLauncher runs with the permissions of the current user. It needs no administrator rights and does not change system settings. Only one instance may use a data directory at a time (operating system file lock).

On Windows, OBS is started with administrator rights by default so that it can raise its GPU priority (**Settings → Start OBS with administrator rights**). The launcher stays unelevated:

1. It asks Windows to start its own program file with administrator rights (`ShellExecuteEx`, verb `runas`); Windows shows the user account control prompt.
2. The command line of this helper contains the OBS command: program, arguments, working directory and the environment variables that differ from the launcher's environment (JSON, Base64 encoded). It is passed on the command line instead of a file so that no other program can change it between writing and reading.
3. The helper starts OBS with these settings, waits for it and exits with its exit code. It opens no window, reads no other input and does nothing else.

The helper also sets up the virtual camera of OBS when it is missing or outdated, so that no second prompt is needed: it copies `obs-virtualcam-module64.dll` and `…32.dll` of the newest installed OBS version to `%ProgramFiles%\StudioLauncher\VirtualCam`, a folder only administrators can change, and registers them with `regsvr32`, as the OBS installer does for its own folder. The registration is machine-wide and loaded by video applications of all users. **Settings → Virtual camera → Remove** and removing StudioLauncher from the list of apps undo it; a camera registered by a regular OBS installation is never changed.

If the user declines the prompt, OBS starts without administrator rights. If the launcher itself already runs with administrator rights, OBS is started directly. Programs started with administrator rights can change the whole system, so OBS plugins then also run with these rights; only use plugins from trusted sources (the catalog verifies the SHA-256 digest of every download). The setting can be turned off.
