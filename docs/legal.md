# Legal

## License

StudioLauncher is free software, licensed under the [GNU Lesser General Public License, version 3 or later](https://www.gnu.org/licenses/lgpl-3.0.html) (LGPL-3.0-or-later). The license texts are in `LICENSE` (LGPL) and `COPYING` (GPL, which the LGPL incorporates).

## Trademarks

OBS, OBS Studio and Open Broadcaster Software are registered trademarks of Wizards of OBS LLC. StudioLauncher is an independent project. It is not affiliated with, sponsored or endorsed by the OBS Project, does not use OBS logos and does not include OBS in its name, following the OBS Project's request that third-party tools avoid the OBS name.

## OBS Studio and plugins

StudioLauncher does not distribute OBS Studio or plugins. They are downloaded by the user, unmodified, from their official sources: OBS Studio from the [OBS Project's GitHub releases](https://github.com/obsproject/obs-studio/releases) and [Flathub](https://flathub.org/apps/com.obsproject.Studio), plugins from the locations listed in the catalog. OBS Studio is licensed under the GPL-2.0-or-later; plugins are subject to their own licenses, which the catalog lists where known.

## Third-party components

| Component | License |
|---|---|
| [Fyne](https://github.com/fyne-io/fyne) and its dependencies | BSD-3-Clause and others (see `go.mod`) |
| [age](https://github.com/FiloSottile/age) | BSD-3-Clause |
| [go-qrcode](https://github.com/skip2/go-qrcode) | MIT |
| [semver](https://github.com/Masterminds/semver) | MIT |

## Privacy

StudioLauncher has no telemetry. It contacts GitHub (OBS releases, plugin downloads, catalog), Flathub (Linux) and the download hosts listed in configured catalogs. No data about the user is sent beyond what these HTTP requests inherently contain (IP address, User-Agent `StudioLauncher/<version>`).
