# Changelog

All notable changes are recorded here. Each [GitHub release](https://github.com/StudioLauncher/StudioLauncher/releases) takes its release notes from the section of its version; pre-releases take them from *Unreleased*. Add entries under *Unreleased* together with the change. When a stable version is released, the release workflow moves them into a section of the version (see [Releasing](docs/development/releasing.md)).

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org).

## [Unreleased]

### Added

- Linux: the version of a Flathub plugin extension can be chosen per launch profile, as on Windows. The plugin catalog now records which Flathub build contains which plugin version, and StudioLauncher installs the build of the chosen version with Flatpak; the builds installed on a computer are recorded as well. A launch profile can thus always return to an earlier version.
- Plugin catalog: the Flathub builds of every plugin extension are recorded with their version (`flatpak_commit`) and kept over time. The catalog is regenerated daily.
- Windows: plugins published as NSIS installer inside a ZIP archive, such as Teleport, are installed from the catalog.

### Fixed

- Linux: the plugin list showed the newest GitHub release of a plugin as Flatpak version, although Flathub often publishes it later. The list now shows the version that is on Flathub, and starting a profile installs exactly that build. Until now, an extension installed once was never updated, so OBS could run an older version than the one shown.
- Linux: when the catalog lists no build of an extension for the selected OBS version, the installed build is kept and loaded instead of skipping the plugin.
- Windows: plugin installers built with a 64-bit NSIS, and Unicode installers that use variables in their target folders, are read correctly. Installers that write into the plugin folder of OBS in ProgramData or AppData are supported.

## [0.3.1] - 2026-12-06

### Added

- Third-party licenses: the license texts of all third-party code contained in the program are shown with **Third-party licenses** in *About* and printed by `--licenses`; the Linux archive contains them as `THIRD_PARTY_NOTICES.txt`. The notice of the Windows software renderer contains the complete license texts of Mesa, the code it contains from other projects, and LLVM.

### Changed

- The release notes of GitHub releases are taken from this changelog.

## [0.3.0] - 2026-12-06

### Added

- Media folders: folders with large media collections can be registered per space. Their media are neither collected into the assets folder nor packed into exports and full backups; exports list them so that the importing computer registers them, and **Change...** points all paths to a new place of the folder.
- Exports and full backups can leave out media outside the assets folder; their paths stay unchanged.
- **Collect media** shows its progress and reports the number and total size of the copied files.
- Paths to files of OBS and plugins (for example LUT files and example shaders) are adjusted before every start when the file is found in the started OBS version or plugin: the plugin folder of a space keeps its place between sessions (Windows), and references into removed OBS versions or the program folder of an installed OBS are pointed to the started version.
- Linux: the notice about the missing kernel module of the virtual camera links an installation guide for Arch, Debian/Ubuntu, Fedora and RHEL-based distributions and offers to switch the virtual camera off.

### Changed

- Taking over an installed OBS no longer copies its media by default; the option is still available. Imports report media folders and media that are missing on this computer.
- Exports and backups store compressed media without recompressing them (also detected by a test of the first 256 KiB) and deflate the rest at level 7.
- The software renderer embedded in the Windows executable is compressed with Zstandard instead of gzip: about a fifth smaller and faster to unpack.
- The documentation menu opens the German documentation when the user interface is German; German pages mark links to pages that exist only in English.
- Go dependencies updated, among them `klauspost/compress`.

## [0.2.1] - 2026-12-05

### Added

- Credits in the window: in the full plugin list a link symbol after each plugin opens its project page (repository or forum thread), next to the OBS version selection one opens the release page with the changelog of the selected version; both in the default browser of the system.

### Changed

- Go dependencies updated.

## [0.2.0] - 2026-12-05

### Added

- Logo as program icon of the Windows executable, window and taskbar icon, tray icon, icon of the Linux desktop entry and logo of the documentation; version information in the Windows executable (file properties, Task Manager).
- Command line for automated setups from the first start on: `--local`/`--portable` choose the data folder without asking, `--profile` selects or creates a launch profile, `--obs-version` fixes its OBS version or follows the newest release (`latest`), `--plugins` sets its plugins (with optional release), `--set` changes settings, `--start` starts OBS. `--headless` does all of it without window and, with `--start`, waits for OBS and forwards its exit code for service managers. `--list profiles|versions|plugins` (optionally `--json`) prints ids and versions. Everything is checked before anything changes.
- `--help` with all options; on Windows the output of the command line appears in the console it was started from, errors of a start from the desktop in a message box.

## [0.1.0] - 2026-11-29

### Added

- Version management for OBS Studio: official ZIP releases in portable mode on Windows, Flathub builds in private Flatpak installations on Linux.
- Launch profiles combining OBS profile, scene collection and plugins.
- Plugin catalog with SHA-256 verified downloads and automatic layout per OBS version.
- Assets folder with automatic rebasing of media paths and media collection.
- Export and import of profiles, optionally encrypted with age and a QR code key.
- Guest mode with clean-up of all guest data.
- Configuration backup before the first start of a newer OBS version.
- Clean-up dialog for unused OBS versions.
- English and German user interface and documentation.
- Software rendering fallback (embedded Mesa llvmpipe) for Windows systems without OpenGL, such as virtual machines.
- Plugin catalog covering the OBS plugins offered on Flathub, with a versioned compatibility list (catalog revision) that can be updated from the project repository.
- Plugin release selection per launch profile.
- Automatic use of plugins installed system wide on Windows, such as the Stream Deck integration.
- Self-extracting, password-protected full backups and restore wizard.
- Start menu, desktop and app list integration with automatic update to newer launcher versions.
- Take-over of a regularly installed OBS: profiles, scene collections, plugin settings, plugins (catalog or custom) and media.
- Custom plugins with per-OBS-version load results read from the OBS log.
- StudioLauncher module for OBS: "Tools → StudioLauncher: Open assets folder".
- Linux release as ZIP archive; build artifacts without an additional ZIP container.
- Windows: OBS starts with administrator rights by default (GPU priority); the launcher itself stays unelevated.
- Backup launch profile `<name>-Backup-OBS-<version>` before a profile first starts with a newer OBS version; launch profiles can be fixed to an OBS version or follow the version of their last start (moved on by updates).
- Compact plugin list showing only active plugins; a click opens the full list at that plugin.
- Dialogs adapt to the window size and scroll.
- Choice between data on this PC and a portable data folder next to the program file on the first start; label with the location next to the name, a click switches between both. Works on FAT32/exFAT sticks on Windows.
- Importing a profile or restoring a backup right from the welcome screen; the OBS version of the profile is downloaded automatically.
- Windows: check for the Microsoft Visual C++ Redistributable before starting OBS, with download and installation from Microsoft.
- Long texts with paths in check boxes wrap instead of widening the window.
- Virtual camera for every OBS version: on Windows registered once (copy in Program Files) with the next elevated start or from the settings; on Linux a notice when the kernel module v4l2loopback is missing.
- SE.Live (StreamElements) in the plugin catalog (Windows, OBS 32.2.0 or newer): the plugin files are taken out of the official NSIS installer without running it.
- Plugins for another operating system stay in imported launch profiles and are marked as such instead of "no longer listed".
- Custom OBS builds from additional GitHub repositories (Settings, advanced), shown with the repository after the version; repository format documented in the reference.
- CI: pushes only run checks (lint, tests, Windows cross-compilation on Linux); development builds are started manually, releases test and build in parallel.
