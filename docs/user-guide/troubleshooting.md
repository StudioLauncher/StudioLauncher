# Troubleshooting

The log file (**Tools → Open log file**) records every download, installation and start. The two previous log files are kept as `.1` and `.2`. Never publish stream keys from OBS logs or settings.

## OBS does not start (Windows)

- **Missing `VCRUNTIME140.dll` or `MSVCP140.dll`:** install the current *Microsoft Visual C++ Redistributable (x64)* from Microsoft's website.
- **"OBS … is damaged or incomplete":** an antivirus program may have removed files. Remove the version (**OBS → Remove OBS versions**) and install it again.
- **Folder `config.backup-…` inside a version folder:** this version was started directly, outside the launcher. StudioLauncher moved the configuration OBS created then aside instead of deleting it.

## Flatpak not found (Linux)

Install Flatpak through the distribution's package manager ([instructions](https://flatpak.org/setup/)) and restart StudioLauncher. Adding the Flathub remote yourself is not required; StudioLauncher configures its own private installations.

## No versions are offered

The list is loaded from GitHub (Windows) or Flathub (Linux). Behind a proxy or firewall these hosts must be reachable. When offline, StudioLauncher uses the last known list.

## A plugin is not loaded

- Check the notice shown after the start: plugins without a release for the selected OBS version are skipped.
- Plugins built for a newer OBS version are refused by OBS 32 and later.
- On Linux, plugins are only available as Flathub extensions.

## Media are missing after moving to another computer

Media outside the assets folder are referenced with their absolute path. Use **Collect media** or an export/import to make the scene collection portable (see [assets](assets.md)).

## "StudioLauncher is already running"

Only one instance may use a data folder at a time. Bring the existing window back through the tray icon, or end the other process.

## Starting over

Close StudioLauncher and delete its data folder (see [data directory](../reference/data-directory.md)). Export important profiles first.
