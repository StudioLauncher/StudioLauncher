# Installation

StudioLauncher is a single executable. It needs no installation and no administrator rights.

## Windows

1. Download `StudioLauncher-<version>-windows-x64.exe` from the [releases page](https://github.com/StudioLauncher/StudioLauncher/releases).
2. Optionally verify the download against `SHA256SUMS` (PowerShell: `Get-FileHash .\StudioLauncher-*.exe`).
3. Move the file to a folder of your choice and start it.

Windows SmartScreen may warn about an unknown publisher when a release is not code-signed. Choose *More info* → *Run anyway* if the checksum matches.

OBS Studio needs the Microsoft Visual C++ Redistributable (x64). It is usually present already; see [troubleshooting](troubleshooting.md) if OBS does not start.

## Linux

StudioLauncher runs OBS Studio from [Flathub](https://flathub.org/apps/com.obsproject.Studio). Flatpak itself must be installed ([setup instructions per distribution](https://flatpak.org/setup/)).

```sh
unzip StudioLauncher-<version>-linux-x86_64.zip
./StudioLauncher/studiolauncher
```

The archive can also be extracted with the file manager; the program stays executable. The binary requires an X11 or XWayland session and OpenGL, which every desktop installation provides.

## Start menu and desktop

**Help → Add to start menu / desktop...** (top right) registers StudioLauncher with the system:

| | Windows | Linux |
|---|---|---|
| Start menu or application list | shortcut in the user's start menu | `~/.local/share/applications/io.github.studiolauncher.desktop`, icon in `~/.local/share/icons/hicolor/256x256/apps` |
| List of installed apps | entry under *Settings → Apps*; **Uninstall** only removes the entries | – |
| Desktop (optional) | shortcut on the desktop | launcher in the desktop folder |

The entries point to the program file StudioLauncher was started from; no administrator rights are required. When a new version is downloaded and started from its new location, StudioLauncher offers to move the entries to that file. If the new version replaces the old file (same file name), the entries are updated without asking.

## Portable use (USB stick)

On the first start StudioLauncher asks where to keep its data (see [first start](first-start.md)). With **Use StudioLauncher portably** all data – OBS versions, profiles, plugins, assets and settings – goes into a folder `StudioLauncherData` next to the program file. Copy the program file to a USB stick or external drive first and start it from there; the folder is created next to it.

- At every start, a `StudioLauncherData` folder with data next to the program file takes precedence over the data folder of the computer.
- Media paths are adjusted automatically when the drive letter changes.
- Every OBS version needs several hundred megabytes; a fast USB 3 stick or SSD is recommended.
- Close OBS and StudioLauncher before removing the stick.
- **Windows:** sticks formatted with FAT32 or exFAT have no directory links. StudioLauncher then moves the OBS configuration into the OBS version for the duration of the session and back afterwards; if the session ends abnormally, this is repaired at the next start.
- **Linux:** OBS versions are Flatpak installations, which need a Linux file system. Format the stick with ext4 (or another Linux file system) for portable use; on FAT32, exFAT or NTFS the installation fails, and StudioLauncher warns when this location is chosen.

The label next to the name at the top left shows the location in use: **portable** or the name of the computer. Clicking it shows both locations and switches between them (StudioLauncher restarts). This way a portable setup can also be created on a computer that already uses StudioLauncher, and both can be used alternately. To move data between them, use [export and import](import-export.md) or a full backup.

Instead of choosing, an empty file named `studiolauncher.portable` next to the program file selects the portable folder directly; so does the command line option `--portable` (see [automation](automation.md)).

## Removing StudioLauncher

1. If StudioLauncher was registered with the system: on Windows *Settings → Apps → Installed apps → StudioLauncher → Uninstall*, on Linux **Help → Add to start menu / desktop... → Remove entries**.
2. Windows: if StudioLauncher set up the virtual camera, remove it with **Settings → Virtual camera → Remove** (step 1 offers this as well).
3. Delete the program file and the data folder (see [data directory](../reference/data-directory.md)). StudioLauncher writes nothing else to the system.
