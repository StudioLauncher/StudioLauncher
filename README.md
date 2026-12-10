<p align="center"><img src="docs/assets/logo.png" width="96" height="96" alt=""></p>

# StudioLauncher

**English** | [Deutsch](README.de.md)

[![CI](https://github.com/StudioLauncher/StudioLauncher/actions/workflows/ci.yml/badge.svg)](https://github.com/StudioLauncher/StudioLauncher/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/StudioLauncher/StudioLauncher?include_prereleases&sort=semver)](https://github.com/StudioLauncher/StudioLauncher/releases)
[![License: LGPL-3.0-or-later](https://img.shields.io/badge/license-LGPL--3.0--or--later-blue)](LICENSE)
[![AI Autonomy Level 3 of 5 (semi-autonomous engineer)](https://img.shields.io/badge/AI%20Autonomy-Level%203%20of%205%20(semi--autonomous--engineer)-blue)](https://blog.jread.com/posts/ai-levels-of-autonomy-in-software-engineering/)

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

## Motivation

OBS checks for new versions by itself and offers to install them; on Linux the Flatpak is updated together with the system. An update can break things a setup depends on: a plugin that no longer loads, a feature that behaves differently. Going back to the previous version is not intended in a regular installation. A portable OBS makes it possible, but requires knowing where to get the right version, how to keep configuration and plugins apart and how to switch between them.

The idea for a tool that takes care of this has been on my mind for years. What was missing was time and programming routine, above all in building programs with a graphical user interface. I pitched the idea to other developers, but they did not find the time either.

Meanwhile streams were missed: updates broke features, streams were cancelled or did not work as intended – frustrating for streamers and their communities alike. StudioLauncher is meant to make an OBS update a decision that can be undone.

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

## Use of AI

As described under [Motivation](#motivation), time and routine in building graphical programs were what kept the project from happening. StudioLauncher is therefore developed with an AI coding assistant (Claude by Anthropic); commits it wrote name it as author or co-author.

The work follows strict rules: I set the requirements, the design decisions and the conventions for code, user interface, security and documentation, and they apply to every change. Every change is reviewed and tested by me and pushed by hand. The only exception are the updates of the plugin catalog, which a workflow of the project generates from the plugin releases without AI. CI runs the project's own tests and checks for both platforms, and I test releases on my own virtual machines with Windows and Linux before publishing them.

Using StudioLauncher does not involve any AI, neither locally nor through an online service. The program only connects to the download sources of OBS, the plugins, the plugin catalog and, on Windows, the Visual C++ runtime.

## License

StudioLauncher is licensed under the [GNU Lesser General Public License v3.0 or later](LICENSE).

Third-party components and their licenses are listed in the [documentation](https://studiolauncher.github.io/StudioLauncher/legal/); the program shows their complete license texts under *About → Third-party licenses*.
