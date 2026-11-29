# Custom OBS builds

Besides the official releases of [obsproject/obs-studio](https://github.com/obsproject/obs-studio), StudioLauncher can offer OBS builds from other GitHub repositories, for example a build with an additional patch. Users add the repositories under **Settings → Advanced: further OBS sources**, one per line, as `owner/name` or as GitHub address. This page describes what such a repository has to publish.

The versions of a custom build appear in all version lists with the repository in parentheses:

```text
33.0.3
33.0.3 (someone/obs-studio)
```

A custom build counts as the OBS version it is based on: plugins are chosen for that version, and a profile switches to it like to the official build. It is installed side by side with the official build of the same version. Update notices are only shown for official releases.

## Requirements

StudioLauncher reads the repository's GitHub releases through the public GitHub API (`GET /repos/<owner>/<name>/releases`, the 60 most recent releases, refreshed at most every 6 hours). The repository must be public. A release is offered when all of the following holds:

| Item | Requirement |
|---|---|
| Release | published (no draft) |
| Tag | the OBS version the build is based on, optionally with a leading `v`: `33.0.3`, `v33.0.3`, `33.1.0-beta1`, `33.1.0-rc2`. Text after a `+` is ignored (`33.0.3+mypatch` counts as `33.0.3`) |
| Pre-releases | tags with `-beta`/`-rc` or releases marked as pre-release are only offered when *Settings → Offer OBS pre-releases* is on |
| Windows asset | a ZIP archive, see below |
| Linux asset | a Flatpak bundle, see below |
| Checksum | a SHA-256 digest for the asset. GitHub computes it for every asset uploaded since 2025 (`digest` field of the API); for older assets, a line `<sha256>  <file name>` in the release notes is accepted. Assets without digest are skipped |

Several releases with the same tag cannot exist on GitHub; to publish a second build of the same OBS version, use a tag such as `33.0.3+build2`. Only the newest release per version is useful, because StudioLauncher keeps one installation per version and repository.

### Windows: portable ZIP archive

The asset is chosen in this order:

1. a name like the official archives: `OBS-Studio-<version>-Windows-x64.zip` (`-Windows-arm64.zip` on ARM),
2. any other `.zip` whose name contains `windows` and the architecture (`x64` or `arm64`), for example `obs-mybuild-windows-x64.zip`.

Names containing `pdb`, `symbols` or `installer` are ignored. The archive must contain the OBS portable layout, as the official ZIP archives do, with `bin/64bit/obs64.exe` at most three folders deep:

```text
bin/64bit/obs64.exe
data/…
obs-plugins/64bit/…
```

StudioLauncher runs the build in portable mode (`portable_mode.txt` is created next to `bin`), so it must not depend on an installer or on registry entries. The [Microsoft Visual C++ Redistributable](../user-guide/troubleshooting.md#obs-does-not-start-windows) is checked as for official builds.

### Linux: Flatpak bundle

The asset is a single-file bundle (`*.flatpak`) of the application `com.obsproject.Studio`, created with:

```sh
flatpak build-bundle --runtime-repo=https://flathub.org/repo/flathub.flatpakrepo \
  repo obs-studio-33.0.3-x86_64.flatpak com.obsproject.Studio stable
```

- The application ID must be `com.obsproject.Studio`; StudioLauncher starts it and its plugins exactly like the Flathub build.
- The runtime (`org.kde.Platform`) is installed from Flathub, which StudioLauncher adds to the private installation of the build.
- Bundles whose name contains `aarch64`, `arm64`, `i386` or `armv7` are skipped; the first other `.flatpak` asset is used.
- The version in the AppStream metadata should match the tag; a different value is only logged.

Plugins that are Flatpak extensions (`com.obsproject.Studio.Plugin.*`) work as with the Flathub build if the bundle uses the same runtime version.

## Example

A repository `someone/obs-studio` with the release `v33.0.3` and the assets

```text
OBS-Studio-33.0.3-Windows-x64.zip
obs-studio-33.0.3-x86_64.flatpak
```

appears on Windows and Linux as *33.0.3 (someone/obs-studio)*.

## Identification and data

Internally, a custom build is identified as `<version>+<owner>/<name>`, for example `33.0.3+someone/obs-studio`. This form is stored in `versions.json`, in the settings (`state.json`, selected version) and in launch profiles (fixed and last version). The installation folder is `obs/windows-x64/33.0.3+someone_obs-studio` or `obs/flatpak/33.0.3+someone_obs-studio`. The release list of each repository is cached in `cache/obs-releases-<owner>_<name>.json`.

When a repository is removed from the settings, installed builds from it stay usable; they are just no longer offered for download. A launch profile fixed to such a build downloads it again only while the repository is configured.

## Security

A custom build runs with the same rights as OBS – with administrator rights on Windows if that setting is on. StudioLauncher verifies that the downloaded file matches the digest published with the release, which protects against damaged or exchanged downloads, but not against a malicious build. Only add repositories you trust.
