# Plugins

The **Plugins** section of a launch profile lists the plugins of the [plugin catalog](../reference/catalog.md) that are available for the current platform. Checked plugins are loaded when the profile starts, all others are not. The selection follows the plugins that Flathub offers as extensions of the OBS Flatpak; plugins that only exist for Linux are not shown on Windows.

## Compact and full list

By default the section shows only the plugins that are active in the launch profile, one line each with name and version (for example *Audio Monitor 0.10.1*). Clicking a line, or **Show all plugins** next to the heading, opens the full list with all available plugins, descriptions and version selectors; clicking a line scrolls to that plugin. **Show active plugins only** returns to the compact list.

In the full list, the link symbol after the name and author of a plugin opens its project page, usually the source code repository or the thread in the OBS forum, in the default browser of the system. There the authors publish their changelogs and take bug reports.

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

### Linux: Flathub extensions

On Linux, plugins are Flathub extensions. Flathub serves only the newest build of an extension directly, but keeps the earlier ones. The plugin catalog records which Flathub build contains which plugin version, so the version selector works as on Windows:

| Entry | Meaning |
|---|---|
| **Automatic (x.y.z)** | the newest release the catalog lists with a Flathub build for the selected OBS version; every start switches the extension to this build |
| **Automatic (keep the installed version)** | the catalog lists no build for the selected OBS version; the build installed so far is kept and not updated |
| a version number | exactly this build, stored in the launch profile |
| version number with "no Flathub build known" | the version was chosen on another computer or with an older catalog; the newest build is loaded until its build is known |

Besides the catalog, StudioLauncher records every build it installs (`obs/flatpak/extensions.json` in the data folder), so versions that ran on this computer stay selectable as well. Without network access the installed build stays and a notice says so. Each OBS version has its own Flatpak installation, so the builds of different OBS versions do not affect each other.

Flathub sometimes publishes a new plugin version later than the plugin's GitHub page. The plugin list shows the version that is on Flathub; plugins with an update check of their own may still announce the GitHub version.

## Plugins on this computer (Windows)

Some vendors install their OBS plugin with their own software, for example the **Elgato Stream Deck software** into `C:\ProgramData\obs-studio\plugins`. OBS does not read this folder in portable mode, so StudioLauncher detects such plugins itself and lists them under **Plugins on this computer**. They are enabled in every launch profile and can be switched off per profile. A Stream Deck therefore works without further setup once the Stream Deck software is installed.

## Custom plugins

Plugins that are not in the catalog can be used as **custom plugins**. At the end of the plugin list of a launch profile, **Manage custom plugins...** opens the overview:

1. **New custom plugin...** asks for a name and creates a folder (`custom-plugins/<name>/files` in the data folder). The plugin is selected in the current launch profile and the folder opens.
2. Place the plugin's files in this folder, for example the content of the ZIP archive from the plugin's website, or use **Extract ZIP...**. The usual folder layouts of plugins (`obs-plugins/64bit`, `<plugin>/bin/64bit`, `<plugin>/<plugin>.dll` ...) are recognised; StudioLauncher finds the plugin file itself by the function every OBS plugin exports.
3. Install software the plugin needs in addition (drivers, runtime libraries) yourself as described by its author.

Custom plugins are checked or unchecked per launch profile. Since StudioLauncher cannot tell which OBS versions a custom plugin works with, it loads the plugin with every version and reads the OBS log after OBS exits: if OBS loaded the plugin, the list shows "Loaded by OBS 31.1.2", otherwise a notice. When switching to another OBS version, the list shows whether the plugin already ran with it ("Not used with OBS 32.0.2 yet; last loaded by OBS 31.1.2"). Custom plugins therefore move from version to version without further steps; deciding to uncheck a plugin stays with the user.

On Linux, custom plugins must be built for OBS from Flathub; plugins for an OBS from the package manager usually do not work there.

Custom plugins are part of the [full backup](import-export.md#full-backup-moving-to-a-new-computer).

## StudioLauncher in OBS

StudioLauncher loads a small module of its own into every OBS session. It adds **StudioLauncher: Open assets folder** to the **Tools** menu of OBS, which opens the assets folder of the started launch profile – so media can be stored there while working in OBS, even though StudioLauncher waits in the background. The entry can be switched off in **Settings**.

The entry is in the Tools menu because that is where the plugin interface of OBS provides menu entries. A menu of its own in the menu bar would require Qt and a separate build for every OBS generation.

## Linux

On Linux, plugins are [Flathub extensions](https://flathub.org/apps/search?q=com.obsproject.Studio.Plugin) of the OBS Flatpak and are installed through Flatpak. Per-profile activation uses the plugin manager of OBS 32 and later; older OBS versions load all installed extensions. Stream Decks are supported by the **Stream Deck (Linux)** extension.

## Catalog sources

The plugin catalog is built into StudioLauncher. With **Settings → Load newer plugin lists from the StudioLauncher project** enabled (the default), StudioLauncher loads the current list from the project on GitHub at start and uses it when it is newer than the built-in one. If GitHub cannot be reached, the built-in list is used without notice; StudioLauncher does not depend on any project server.

Further catalogs, for example an organisation's own, can be added in **Settings** (top right); they are loaded at start and with **Refresh catalog**. Catalogs must use HTTPS and provide a checksum for every download.

A plugin for the built-in catalog can be suggested with a [catalog request](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml).

## Plugins for one system only

Some plugins exist for one operating system only, SE.Live for example only for Windows. When a launch profile that uses such a plugin is opened on another system – after an import, or with a portable setup on a USB stick – the plugin stays selected in the profile:

- the compact list shows it as *SE.Live (only Windows)*, the full list with a note,
- a notice at the start says that it is not loaded on this system,
- on the system it was made for it is loaded again as usual.

Unchecking it removes it from the profile on all systems.

## Plugins published as installer (SE.Live)

A few plugins are only published as Windows installer, for example [SE.Live](https://github.com/StreamElements/obs-streamelements-core) by StreamElements: activity feed, chat, media requests, overlays and alerts as docks in OBS, and streaming to several platforms at once (StreamElements account required). StudioLauncher never runs such an installer. It downloads the official file from the vendor's GitHub releases, verifies its SHA-256 digest and only takes out the files the installer would put into the OBS folder (plugin, crash reporter, data and translations). Left out are debug symbols, the uninstaller and everything the installer would change on the system (system folders, registry entries, an OBS installation of its own).

- SE.Live needs OBS 32.2.0 or newer; for older OBS versions it is not offered.
- The Visual C++ runtime that the installer would copy into the Windows folder is checked by StudioLauncher before every start (see [troubleshooting](troubleshooting.md#obs-does-not-start-windows)).
- SE.Live checks for updates itself and may offer to install one; it has no start option to switch this off (only a machine-wide registry entry of StreamElements, which StudioLauncher does not change). That update would install into a regular OBS installation on the computer, not into StudioLauncher. Choose **Skip version** instead; new versions appear in StudioLauncher when the catalog lists them (**Refresh catalog** loads the current list).
- StreamElements recommends starting OBS with administrator rights; that is the default on Windows (**Settings**).

## Older plugin versions

Downloaded plugin versions stay in the data folder (`plugins/`) until the data folder is deleted; StudioLauncher removes none of them on its own. The catalog lists the newest releases of a plugin; a version that drops out of the list keeps working:

- a version chosen in the launch profile is shown as *no longer listed* and still loaded,
- with **Automatic**, the newest listed release is used; if it cannot be downloaded, an installed compatible version is used instead.

Full backups with **Include OBS versions and plugins** (Windows) contain the plugin versions as well (see [import and export](import-export.md)), so a working combination of OBS and plugin versions can be restored on another computer even when the vendor no longer offers the download.

## Plugins that need additional software

Some plugins require software from their vendor, DistroAV for example the NDI runtime. It has to be installed separately; the plugin description in the catalog mentions it.
