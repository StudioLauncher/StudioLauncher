# Assets

OBS stores absolute file paths for images, videos, sounds and other media in its scene collections. Such paths break when a scene collection is used on another computer, under another user name or from a USB stick with a different drive letter.

Every space therefore has an **assets folder**. **Open folder** in the launch profile shows it in the file manager. Place your media there and select them from that folder in OBS.

## Automatic path adjustment

StudioLauncher keeps track of where the assets folder was located when OBS last ran. If the location has changed, all paths into the assets folder are rewritten before the next start. On export the paths are replaced by a placeholder and on import they are pointed to the assets folder of the importing computer.

## Media outside the assets folder

Media can also stay where they are. On the same computer, paths outside the assets folder keep working; nothing has to be copied. Exports and full backups pack such files automatically (unless that is switched off for an export or backup), so that the scenes also work on another computer.

## Collect media

**Collect media** copies every file that the scene collection of the selected launch profile references *outside* the assets folder and the media folders into `assets/collected/` and updates the scene collection to use the copies. A progress display is shown while copying; at the end StudioLauncher reports how many files with which total size were copied. Afterwards the collection no longer depends on the original locations. Missing files and the originals are left untouched.

Collecting is not required before an export; it is useful when the originals are about to be moved or deleted.

## Media folders

Large media collections (for example several folders with videos totalling many gigabytes) do not have to be copied anywhere. **Media folders...** registers such folders for the space:

- media in them are never copied into the assets folder,
- exports and full backups do not pack them; the paths in the scenes stay as they are, and an export lists the folders so that the importing computer registers them as well,
- **Change...** sets a folder to its new place, for example on another computer, another drive letter or after moving it. StudioLauncher then adjusts all paths into the folder in every scene collection of the space,
- **Remove** only ends the registration; media and paths stay unchanged.

A folder that does not exist on this computer is marked in the list, and the assets section shows a notice, for example after importing a profile or restoring a backup from another computer. The media themselves are transferred separately, for example on an external drive.

## Paths to plugin and OBS files

Some filters use files that come with OBS or a plugin, for example the LUT files of *Apply LUT* or the example shaders of the shader filter. OBS stores their full path. With the OBS versions of StudioLauncher on Windows that path depends on the OBS version and on the plugin folder of the session, and in scene collections taken over from an installed OBS it points to its program folder. Before every start StudioLauncher therefore points references to such files that no longer exist to the same file in the OBS version and the plugins that are started, if the file exists there. References that work are not changed.
