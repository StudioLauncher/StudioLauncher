# Plugins

The **Plugins** section of a launch profile lists the plugins of the [plugin catalog](../reference/catalog.md) that are available for the current platform. Checked plugins are loaded when the profile starts, all others are not. The selection follows the plugins that Flathub offers as extensions of the OBS Flatpak; plugins that only exist for Linux are not shown on Windows.

## Installation

Plugins are downloaded the first time a profile that uses them is started and are kept in the data folder afterwards. Before every start StudioLauncher

1. chooses the plugin release (see below),
2. downloads it if necessary and verifies its SHA-256 digest against the catalog,
3. arranges the files the way this OBS version expects (OBS changed the plugin layout with version 33), and
4. points OBS to this arrangement for this session only.

The OBS installation itself is never modified.

## Plugin versions

The catalog records which OBS versions every plugin release works with. Below a checked plugin, the **Version** selector offers:

| Entry | Meaning |
|---|---|
| **Automatic (x.y.z)** | the newest release the catalog lists for the OBS version selected at the bottom |
| a version number | exactly this release, stored in the launch profile |
| version number with "not listed for OBS …" | this release is not listed for the selected OBS version; it is loaded anyway and StudioLauncher shows a notice at start |

The choice is stored per launch profile and kept when the OBS version changes. If no release is listed for the selected OBS version and none is chosen, the plugin is skipped and a notice gives the reason.

On Linux, Flathub provides one current build per extension, so there is no version selector.

## Plugins on this computer (Windows)

Some vendors install their OBS plugin with their own software, for example the **Elgato Stream Deck software** into `C:\ProgramData\obs-studio\plugins`. OBS does not read this folder in portable mode, so StudioLauncher detects such plugins itself and lists them under **Plugins on this computer**. They are enabled in every launch profile and can be switched off per profile. A Stream Deck therefore works without further setup once the Stream Deck software is installed.

## Linux

On Linux, plugins are [Flathub extensions](https://flathub.org/apps/search?q=com.obsproject.Studio.Plugin) of the OBS Flatpak and are installed through Flatpak. Per-profile activation uses the plugin manager of OBS 32 and later; older OBS versions load all installed extensions. Stream Decks are supported by the **Stream Deck (Linux)** extension.

## Catalog sources

The plugin catalog is built into StudioLauncher. With **Settings → Load newer plugin lists from the StudioLauncher project** enabled (the default), StudioLauncher loads the current list from the project on GitHub at start and uses it when it is newer than the built-in one. If GitHub cannot be reached, the built-in list is used without notice; StudioLauncher does not depend on any project server.

Further catalogs, for example an organisation's own, can be added in **Settings** (top right); they are loaded at start and with **Refresh catalog**. Catalogs must use HTTPS and provide a checksum for every download.

A plugin for the built-in catalog can be suggested with a [catalog request](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml).

## Plugins that need additional software

Some plugins require software from their vendor, DistroAV for example the NDI runtime. It has to be installed separately; the plugin description in the catalog mentions it.
