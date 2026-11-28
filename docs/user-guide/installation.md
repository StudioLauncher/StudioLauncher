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
| Start menu or application list | shortcut in the user's start menu | `~/.local/share/applications/io.github.studiolauncher.desktop` |
| List of installed apps | entry under *Settings → Apps*; **Uninstall** only removes the entries | – |
| Desktop (optional) | shortcut on the desktop | launcher in the desktop folder |

The entries point to the program file StudioLauncher was started from; no administrator rights are required. When a new version is downloaded and started from its new location, StudioLauncher offers to move the entries to that file. If the new version replaces the old file (same file name), the entries are updated without asking.

## Portable use (USB stick)

Create an empty file named `studiolauncher.portable` next to the executable. StudioLauncher then stores all data in a folder `StudioLauncherData` next to the executable instead of the user profile. Media paths are adjusted automatically when the drive letter changes.

## Removing StudioLauncher

1. If StudioLauncher was registered with the system: on Windows *Settings → Apps → Installed apps → StudioLauncher → Uninstall*, on Linux **Help → Add to start menu / desktop... → Remove entries**.
2. Delete the program file and the data folder (see [data directory](../reference/data-directory.md)). StudioLauncher writes nothing else to the system.
