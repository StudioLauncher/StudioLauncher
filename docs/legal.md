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
| [Go](https://go.dev) standard library and runtime | BSD-3-Clause |
| [Fyne](https://github.com/fyne-io/fyne) and its dependencies | BSD-3-Clause, MIT, Apache-2.0 and others |
| Fonts embedded by Fyne (Noto Sans, Inter Symbols, DejaVu Sans Mono) | SIL Open Font License 1.1; Bitstream Vera license |
| [age](https://github.com/FiloSottile/age) | BSD-3-Clause |
| [go-qrcode](https://github.com/skip2/go-qrcode) | MIT |
| [semver](https://github.com/Masterminds/semver) | MIT |
| [compress](https://github.com/klauspost/compress) (Zstandard decoder, Windows executable only) | BSD-3-Clause and others (see the repository) |
| [Mesa 3D](https://www.mesa3d.org) (Windows executable only: `opengl32.dll`, `libgallium_wgl.dll` from [mesa-dist-win](https://github.com/pal1000/mesa-dist-win)) | MIT; includes [LLVM](https://llvm.org) under Apache-2.0 WITH LLVM-exception |

The Windows executable contains the Mesa libraries unmodified (compressed) and only unpacks them into the data folder when needed, together with `NOTICE.txt` containing the license texts of Mesa, of the code from other projects it contains (Berkeley SoftFloat, xxHash, C11 threads emulation, Khronos headers and API registry, BLAKE3) and of LLVM.

The complete license texts of all third-party code contained in a release are part of the program: **Third-party licenses** in *About* opens them as a text file, `studiolauncher --licenses` prints them, and the Linux archive contains them as `THIRD_PARTY_NOTICES.txt`. The build collects them from the components that are actually linked for the platform (`tools/notices`); builds of your own contain them only with the build tag `notices` (see [Building](development/building.md)).

All third-party components are under permissive licenses that may be combined with the LGPL-3.0. The StudioLauncher module for OBS runs inside OBS Studio (GPL-2.0-or-later); its license LGPL-3.0-or-later permits this combination.

## Privacy

StudioLauncher has no telemetry. It contacts GitHub (OBS releases, plugin downloads, catalog), Flathub (Linux) and the download hosts listed in configured catalogs. No data about the user is sent beyond what these HTTP requests inherently contain (IP address, User-Agent `StudioLauncher/<version>`).
