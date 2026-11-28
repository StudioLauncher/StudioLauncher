# First start

On the first start no OBS version is installed. StudioLauncher shows a welcome screen with the list of available versions; the newest stable version is preselected.

1. Choose a version and click **Download OBS Studio**.
2. If an OBS installation exists on the computer, the option **Take over my OBS profiles, scene collections and plugins** is offered and enabled. The existing configuration is copied, not moved; the regular OBS installation keeps working unchanged. [Taking over an installed OBS](import-export.md#taking-over-an-installed-obs) describes the details; the take-over can also be started later from there.
3. After the download StudioLauncher opens its main window with a first launch profile.

On Linux the first installation downloads the OBS Flatpak including its runtime. Depending on the connection this takes several minutes.

## Main window

| Area | Purpose |
|---|---|
| Left column | List of [launch profiles](profiles.md) with buttons to add, duplicate and delete |
| Right column | Settings of the selected launch profile: name, OBS profile, scene collection, [plugins](plugins.md), [assets folder](assets.md) |
| Bottom left | **Exit** |
| Bottom centre | **Import / Export** and **Guest** |
| Bottom right | OBS version selection and **Start OBS** |
| Top right | **Check for updates**, **Remove versions**, **Settings** and **Help** (documentation, data folder, log file, about) |

When a newer OBS version is available, a notice with **Update now** appears above the columns. See [OBS versions](versions.md).

## Starting OBS

**Start OBS** launches the selected OBS version with the selected launch profile. While OBS is running the launcher window is hidden; it reappears when OBS is closed. The tray icon (where the desktop supports one) brings the window back earlier.

StudioLauncher remembers the last used launch profile and OBS version.
