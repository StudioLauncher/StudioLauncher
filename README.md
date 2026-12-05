<p align="center"><img src="docs/assets/logo.png" width="96" height="96" alt=""></p>

# StudioLauncher

[![CI](https://github.com/StudioLauncher/StudioLauncher/actions/workflows/ci.yml/badge.svg)](https://github.com/StudioLauncher/StudioLauncher/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/StudioLauncher/StudioLauncher?include_prereleases&sort=semver)](https://github.com/StudioLauncher/StudioLauncher/releases)
[![License: LGPL-3.0-or-later](https://img.shields.io/badge/license-LGPL--3.0--or--later-blue)](LICENSE)

Launcher and version manager for [OBS Studio](https://obsproject.com) on Windows and Linux.

- **Version management** – keep several OBS versions side by side, update with one click, switch back at any time, remove unused versions.
- **Launch profiles** – start OBS with a chosen OBS profile, scene collection and set of plugins.
- **Plugin catalog** – the plugins Flathub offers for OBS, installed with verified checksums; the newest release compatible with the chosen OBS version is used, other releases can be pinned per profile. Plugins installed by other software, such as the Stream Deck integration on Windows, are picked up automatically.
- **Portable media paths** – an assets folder per user; paths in scene collections are adjusted when a setup moves to another computer.
- **Import/export** – one file per profile, optionally encrypted with a key that is stored on the phone via QR code.
- **Full backup** – everything in one password-protected, self-extracting file, for example to move to a new computer.
- **Guest mode** – visitors use their own profiles and remove all of their data afterwards.
- **Automation** – set up and start from the command line from the first start on: data folder, launch profile, OBS version, plugins and settings, also without window for streaming servers (`studiolauncher --help`).
- **Single executable** – no installation, no administrator rights, all data in one folder. Optionally added to the start menu and desktop. Runs in virtual machines without OpenGL thanks to a built-in software renderer (Windows).

> StudioLauncher is an independent project and is not affiliated with or endorsed by the OBS Project. OBS and OBS Studio are registered trademarks of Wizards of OBS LLC. OBS Studio is downloaded unmodified from its official sources.

## Download

Get the latest version from the [releases page](https://github.com/StudioLauncher/StudioLauncher/releases):

| Platform | File | OBS source |
|---|---|---|
| Windows 10/11 x64 | `StudioLauncher-<version>-windows-x64.exe` | official ZIP releases (portable mode) |
| Linux x86_64 | `StudioLauncher-<version>-linux-x86_64.zip` | official Flatpak from Flathub (Flatpak required) |

Every release contains `SHA256SUMS` and build provenance attestations (`gh attestation verify <file> --repo StudioLauncher/StudioLauncher`).

## Documentation

The documentation is available at **https://studiolauncher.github.io/StudioLauncher/** in English and German:

- [User guide](https://studiolauncher.github.io/StudioLauncher/user-guide/installation/)
- [Automation](https://studiolauncher.github.io/StudioLauncher/user-guide/automation/) and [command line](https://studiolauncher.github.io/StudioLauncher/reference/command-line/)
- [Data directory and file formats](https://studiolauncher.github.io/StudioLauncher/reference/data-directory/)
- [Security design of encrypted exports](https://studiolauncher.github.io/StudioLauncher/security/)
- [Architecture](https://studiolauncher.github.io/StudioLauncher/development/architecture/) and [building from source](https://studiolauncher.github.io/StudioLauncher/development/building/)

## Building from source

Requires Go and a C compiler (MinGW-w64 on Windows, GCC with OpenGL/X11 headers on Linux):

```sh
go mod tidy          # first checkout only, creates go.sum
go build -o dist/studiolauncher ./cmd/studiolauncher
```

Details: [docs/development/building.md](docs/development/building.md).

## Contributing

Contributions are welcome – see [CONTRIBUTING.md](CONTRIBUTING.md). Plugins for the catalog can be proposed with a [catalog request](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml). Security issues: [SECURITY.md](SECURITY.md).

## Deutsch

StudioLauncher ist ein Launcher und eine Versionsverwaltung für OBS Studio unter Windows und Linux: mehrere OBS-Versionen nebeneinander, Startprofile aus OBS-Profil, Szenensammlung und Plugins, Plugin-Katalog mit geprüften Downloads und Versionswahl je Profil, automatische Stream-Deck-Erkennung, portable Medienpfade, verschlüsselter Export mit Schlüssel per QR-Code, selbstentpackende Vollsicherung für den PC-Umzug und ein Gastmodus für fremde Computer. Die Dokumentation gibt es auch auf Deutsch: **https://studiolauncher.github.io/StudioLauncher/de/**.

## License

StudioLauncher is licensed under the [GNU Lesser General Public License v3.0 or later](LICENSE).
