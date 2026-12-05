# OBS versions

StudioLauncher installs OBS versions into its own data folder. Installed versions do not interfere with each other or with an OBS installation done by other means.

## Selecting a version

The drop-down list next to **Start OBS** shows

- installed versions, and
- newer versions that can be downloaded (marked *download*).

Choosing a version that is not installed yet offers to download it. The selection is remembered.

The link symbol before the list opens the release page of the selected version on GitHub in the default browser of the system. It contains the changelog of the OBS project; for [custom builds](../reference/custom-builds.md) it opens the releases of their repository.

## Updates

StudioLauncher checks for new OBS versions at start and at most every six hours (**Check for updates** at the top right checks immediately). When a version newer than all installed ones exists, a notice appears:

- **Update now** downloads the new version and selects it. All launch profiles that are not fixed to a version switch to it (*Last start* shows the new version).
- **Later** hides the notice until the next version is published.

Older versions stay installed, so switching back is always possible. After an update the new version is preselected unless you choose another one. The first start of a launch profile with the new version keeps the previous settings as a backup profile fixed to the old version, see [Upgrading OBS and going back](profiles.md#upgrading-obs-and-going-back).

Pre-releases (beta, release candidate) are only offered when enabled in **Settings** (top right).

## Custom builds

Advanced users can add GitHub repositories that publish their own OBS builds under **Settings → Advanced: further OBS sources**, one per line (`owner/name` or the GitHub address). Their versions appear in the version lists with the repository in parentheses, for example *33.0.3 (someone/obs-studio)*, and are installed next to the official build of the same version. Plugins are chosen as for the OBS version the build is based on; update notices only refer to official releases. Only add builds you trust. What a repository has to publish is described in [Custom OBS builds](../reference/custom-builds.md).

## Removing versions

**Remove versions** at the top right lists installed versions with the date of last use and the disk space they occupy. Select the versions to remove and confirm twice; removal is permanent. If launch profiles are fixed to one of the selected versions, the confirmation names them; starting such a profile downloads its version again. Profiles, scene collections and assets are not affected, and removed versions can be downloaded again later.

## How versions are isolated

=== "Windows"

    Each version is the official ZIP archive, extracted into its own folder and run in OBS' portable mode. OBS' built-in updater is disabled for these copies, so a version never changes behind the launcher's back.

=== "Linux"

    The list of versions comes from the OBS project's GitHub releases, as on Windows. Flathub does not record which OBS version an older build contains, so StudioLauncher assigns Flathub builds to versions by publication date. Versions without a Flathub build are shown greyed out with *(Flatpak error)* and cannot be selected; Flathub keeps a limited history. On installation the build is installed into a private Flatpak installation, its real version is checked with `flatpak info` and, if it does not match, the next matching build is tried. Every version includes its own Flatpak runtime, which needs several hundred megabytes of disk space per version.
