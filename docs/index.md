# StudioLauncher

StudioLauncher is a launcher and version manager for [OBS Studio](https://obsproject.com). It keeps several OBS versions side by side, starts OBS with a chosen combination of OBS profile, scene collection and plugins, and moves complete setups between computers.

!!! note "Independent project"
    StudioLauncher is not affiliated with or endorsed by the OBS Project. OBS Studio is downloaded unmodified from the official sources (GitHub releases on Windows, Flathub on Linux).

## Features

- **Version management** – install any OBS version since 30.0, switch back at any time, get a notice when a newer version is available and remove versions that are no longer used.
- **Launch profiles** – a launch profile combines an OBS profile, a scene collection and a set of plugins. Plugins that are not part of the profile are not loaded.
- **Plugin catalog** – plugins are installed from a curated catalog with verified checksums. The installation layout required by the selected OBS version is applied automatically.
- **Assets folder** – media used in scenes is kept in a dedicated folder; file paths are adjusted automatically when a profile is used on another computer.
- **Import and export** – a profile, its scene collections and media are packed into one file, optionally encrypted with a key that is stored on the user's phone as QR code.
- **Guest mode** – visitors use their own profiles on a shared computer and remove all of their data afterwards.
- **Portable** – a single executable for Windows and Linux. All data lives in one folder.
- **Automation** – set up and start from the command line from the first start on, also without window, for example on streaming servers.

## Platform support

| Platform | OBS source | Notes |
|---|---|---|
| Windows 10/11 (x64) | Official ZIP archives from GitHub, portable mode | Full feature set |
| Linux (x86_64) | Official Flatpak from Flathub | Requires Flatpak; plugins as Flathub extensions |
| macOS | – | Not supported |

## Getting started

1. Download the latest release from the [releases page](https://github.com/StudioLauncher/StudioLauncher/releases).
2. Follow the [installation guide](user-guide/installation.md).
3. Read [first start](user-guide/first-start.md) for a short tour.
