# First start

On the first start StudioLauncher first asks where to keep its data:

| Option | Data folder |
|---|---|
| **Use StudioLauncher on this PC (recommended)** | the application data folder of the user account (see [data directory](../reference/data-directory.md)) |
| **Use StudioLauncher portably** | `StudioLauncherData` next to the program file, for example on a USB stick (see [portable use](installation.md#portable-use-usb-stick)) |

Nothing is written before this choice. On the command line, `--local` or `--portable` makes the choice in advance, see [automation](automation.md). Afterwards no OBS version is installed yet. StudioLauncher shows a welcome screen with the list of available versions; the newest stable version is preselected.

1. Choose a version and click **Download OBS Studio**.
2. If an OBS installation exists on the computer, the option **Take over my OBS profiles, scene collections and plugins** is offered and enabled. The existing configuration is copied, not moved; the regular OBS installation keeps working unchanged. [Taking over an installed OBS](import-export.md#taking-over-an-installed-obs) describes the details; the take-over can also be started later from there.
3. After the download StudioLauncher opens its main window with a first launch profile.

Instead of downloading a version first, an existing setup can be brought in right away:

- **Import profile...** imports an [exported launch profile](import-export.md) and downloads the OBS version it was exported with.
- **Restore backup...** restores a [full backup](import-export.md) including its launch profiles and settings and downloads the OBS versions selected in the restore dialog.

On Linux the first installation downloads the OBS Flatpak including its runtime. Depending on the connection this takes several minutes.

## Main window

| Area | Purpose |
|---|---|
| Top left | Name and data location: **portable** or the name of the computer; a click switches the location (see [portable use](installation.md#portable-use-usb-stick)) |
| Left column | List of [launch profiles](profiles.md) with buttons to add, duplicate and delete |
| Right column | Settings of the selected launch profile: name, OBS profile, scene collection, [plugins](plugins.md), [assets folder](assets.md) |
| Bottom left | **Exit** |
| Bottom centre | **Import / Export** and **Guest** |
| Bottom right | OBS version selection with a link to the release notes of the selected version, and **Start OBS** |
| Top right | **Check for updates**, **Remove versions**, **Settings** and **Help** (documentation, data folder, log file, about) |

When a newer OBS version is available, a notice with **Update now** appears above the columns. See [OBS versions](versions.md).

## Starting OBS

**Start OBS** launches the selected OBS version with the selected launch profile. While OBS is running the launcher window is hidden; it reappears when OBS is closed. The tray icon (where the desktop supports one) brings the window back earlier.

StudioLauncher remembers the last used launch profile and, for every launch profile, the OBS version it was last started with; selecting a profile selects that version (see [launch profiles](profiles.md)).
