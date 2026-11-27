# Plugins

The **Plugins** section of a launch profile lists the plugins of the [plugin catalog](../reference/catalog.md) that are available for the current platform. Ticked plugins are loaded when the profile starts; all others are not.

## Installation

Plugins are downloaded on the first start of a profile that uses them, then kept in the data folder. Before every start StudioLauncher

1. picks the newest plugin release that supports the selected OBS version,
2. downloads it if necessary and checks its SHA-256 checksum against the catalog,
3. arranges the files in the layout this OBS version expects (OBS changed its plugin layout in version 33), and
4. points OBS to that arrangement for this session only.

The OBS installation itself is never modified. If a plugin has no release for the selected OBS version, it is skipped and a notice explains why.

## Linux

On Linux plugins are [Flathub extensions](https://flathub.org/apps/search?q=com.obsproject.Studio.Plugin) of the OBS Flatpak and are installed through Flatpak. Only plugins that are published as such extensions are available. Per-profile activation uses the plugin manager of OBS 32 and later; with older OBS versions all installed extensions are loaded.

## Catalog sources

The plugin catalog is built into StudioLauncher; new entries arrive with new StudioLauncher releases. StudioLauncher does not depend on any project server: if no catalog lists a plugin for the platform, simply no plugins are offered. Further catalogs, for example an organisation's own, can be added in **Settings** (top right); they are loaded at start and with **Refresh catalog**. Catalogs must use HTTPS and list a checksum for every download.

To propose a plugin for the built-in catalog, open a [catalog request](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml).

## Plugins that need extra software

Some plugins depend on software from their vendor, for example DistroAV needs the NDI runtime. Such software must be installed separately; the plugin description in the catalog mentions it.
