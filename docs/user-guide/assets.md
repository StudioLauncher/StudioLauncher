# Assets

OBS stores absolute file paths for images, videos, sounds and other media in its scene collections. Such paths break when a scene collection is used on another computer, under another user name or from a USB stick with a different drive letter.

Every space therefore has an **assets folder**. **Open folder** in the launch profile shows it in the file manager. Place your media there and select them from that folder in OBS.

## Automatic path adjustment

StudioLauncher keeps track of where the assets folder was located when OBS last ran. If the location has changed, all paths into the assets folder are rewritten before the next start. On export the paths are replaced by a placeholder and on import they are pointed to the assets folder of the importing computer.

## Collect media

**Collect media** copies every file that the scene collection of the selected launch profile references *outside* the assets folder into `assets/collected/` and updates the scene collection to use the copies. Afterwards the collection no longer depends on the original locations. Missing files are left untouched.

Exports always include such external files, so collecting is not required before an export; it is useful when the originals are about to be moved or deleted.
