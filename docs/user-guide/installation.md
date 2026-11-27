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
tar -xzf StudioLauncher-<version>-linux-x86_64.tar.gz
./StudioLauncher/studiolauncher
```

The binary requires an X11 or XWayland session and OpenGL, which every desktop installation provides.

## Portable use (USB stick)

Create an empty file named `studiolauncher.portable` next to the executable. StudioLauncher then stores all data in a folder `StudioLauncherData` next to the executable instead of the user profile. Media paths are adjusted automatically when the drive letter changes.

## Removing StudioLauncher

Delete the executable and the data folder (see [data directory](../reference/data-directory.md)). Nothing else is written to the system by StudioLauncher.
