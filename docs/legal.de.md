# Rechtliches

## Lizenz

StudioLauncher ist freie Software unter der [GNU Lesser General Public License, Version 3 oder neuer](https://www.gnu.org/licenses/lgpl-3.0.html) (LGPL-3.0-or-later). Die Lizenztexte liegen in `LICENSE` (LGPL) und `COPYING` (GPL, auf der die LGPL aufbaut).

## Marken

OBS, OBS Studio und Open Broadcaster Software sind eingetragene Marken der Wizards of OBS LLC. StudioLauncher ist ein unabhängiges Projekt. Es steht in keiner Verbindung zum OBS Project, wird von diesem weder gefördert noch empfohlen, verwendet keine OBS-Logos und trägt OBS nicht im Namen – entsprechend der Bitte des OBS Project, dass Drittanbieter-Werkzeuge den Namen OBS vermeiden.

## OBS Studio und Plugins

StudioLauncher verbreitet weder OBS Studio noch Plugins. Beides lädt der Nutzer unverändert aus den offiziellen Quellen: OBS Studio aus den [GitHub-Releases des OBS Project](https://github.com/obsproject/obs-studio/releases) und von [Flathub](https://flathub.org/apps/com.obsproject.Studio), Plugins von den im Katalog genannten Orten. OBS Studio steht unter der GPL-2.0-or-later; Plugins unterliegen ihren eigenen Lizenzen, die der Katalog nennt, soweit bekannt.

## Komponenten Dritter

| Komponente | Lizenz |
|---|---|
| Standardbibliothek und Laufzeit von [Go](https://go.dev) | BSD-3-Clause |
| [Fyne](https://github.com/fyne-io/fyne) und dessen Abhängigkeiten | BSD-3-Clause, MIT, Apache-2.0 u. a. |
| Von Fyne eingebettete Schriften (Noto Sans, Inter Symbols, DejaVu Sans Mono) | SIL Open Font License 1.1; Bitstream-Vera-Lizenz |
| [age](https://github.com/FiloSottile/age) | BSD-3-Clause |
| [go-qrcode](https://github.com/skip2/go-qrcode) | MIT |
| [semver](https://github.com/Masterminds/semver) | MIT |
| [compress](https://github.com/klauspost/compress) (Zstandard-Decoder, nur Windows-Programmdatei) | BSD-3-Clause u. a. (siehe Repository) |
| [Mesa 3D](https://www.mesa3d.org) (nur Windows-Programmdatei: `opengl32.dll`, `libgallium_wgl.dll` aus [mesa-dist-win](https://github.com/pal1000/mesa-dist-win)) | MIT; enthält [LLVM](https://llvm.org) unter Apache-2.0 WITH LLVM-exception |

Die Windows-Programmdatei enthält die Mesa-Bibliotheken unverändert (komprimiert) und entpackt sie nur bei Bedarf in den Datenordner, zusammen mit `NOTICE.txt` mit den Lizenztexten von Mesa, des darin enthaltenen Codes anderer Projekte (Berkeley SoftFloat, xxHash, C11-Thread-Emulation, Khronos-Header und -API-Registry, BLAKE3) und von LLVM.

Die vollständigen Lizenztexte aller Komponenten Dritter, die ein Release enthält, sind Teil des Programms: **Lizenzen von Drittkomponenten** in *Über StudioLauncher* öffnet sie als Textdatei, `studiolauncher --licenses` gibt sie aus, und das Linux-Archiv enthält sie als `THIRD_PARTY_NOTICES.txt`. Der Build sammelt sie aus den Komponenten, die für die Plattform tatsächlich eingebunden werden (`tools/notices`); eigene Builds enthalten sie nur mit dem Build-Tag `notices` (siehe [Building](development/building.md) (englisch)).

Alle Komponenten Dritter stehen unter freizügigen Lizenzen, die mit der LGPL-3.0 kombiniert werden dürfen. Das StudioLauncher-Modul für OBS läuft innerhalb von OBS Studio (GPL-2.0-or-later); seine Lizenz LGPL-3.0-or-later erlaubt diese Kombination.

## Datenschutz

StudioLauncher enthält keine Telemetrie. Er kontaktiert GitHub (OBS-Releases, Plugin-Downloads, Katalog), Flathub (Linux) und die Download-Server der eingestellten Kataloge. Über das hinaus, was diese HTTP-Anfragen ohnehin enthalten (IP-Adresse, User-Agent `StudioLauncher/<version>`), werden keine Daten übermittelt.
