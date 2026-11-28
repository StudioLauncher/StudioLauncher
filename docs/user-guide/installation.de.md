# Installation

StudioLauncher ist eine einzelne ausführbare Datei. Er benötigt weder eine Installation noch Administratorrechte.

## Windows

1. `StudioLauncher-<version>-windows-x64.exe` von der [Release-Seite](https://github.com/StudioLauncher/StudioLauncher/releases) herunterladen.
2. Optional den Download mit `SHA256SUMS` prüfen (PowerShell: `Get-FileHash .\StudioLauncher-*.exe`).
3. Die Datei in einen beliebigen Ordner legen und starten.

Ist ein Release nicht signiert, warnt Windows SmartScreen eventuell vor einem unbekannten Herausgeber. Stimmt die Prüfsumme, mit *Weitere Informationen* → *Trotzdem ausführen* fortfahren.

OBS Studio benötigt das Microsoft Visual C++ Redistributable (x64). Es ist meist schon vorhanden; startet OBS nicht, hilft die [Fehlerbehebung](troubleshooting.md).

## Linux

StudioLauncher startet OBS Studio von [Flathub](https://flathub.org/apps/com.obsproject.Studio). Flatpak selbst muss installiert sein ([Anleitung je Distribution](https://flatpak.org/setup/)).

```sh
unzip StudioLauncher-<version>-linux-x86_64.zip
./StudioLauncher/studiolauncher
```

Das Archiv lässt sich auch mit dem Dateimanager entpacken; die Programmdatei bleibt dabei ausführbar. Das Programm benötigt eine X11- oder XWayland-Sitzung und OpenGL, was jede Desktop-Installation mitbringt.

## Ins Startmenü und auf den Desktop

**Hilfe → Ins Startmenü / auf den Desktop …** (oben rechts) trägt StudioLauncher in das System ein:

| | Windows | Linux |
|---|---|---|
| Startmenü bzw. Anwendungsliste | Verknüpfung im Startmenü des Benutzers | `~/.local/share/applications/io.github.studiolauncher.desktop` |
| Liste der installierten Apps | Eintrag unter *Einstellungen → Apps*; **Deinstallieren** entfernt nur die Einträge | – |
| Desktop (optional) | Verknüpfung auf dem Desktop | Starter im Desktop-Ordner |

Die Einträge verweisen auf die Programmdatei, aus der StudioLauncher gestartet wurde; Administratorrechte sind nicht nötig. Wird eine neue Version heruntergeladen und von ihrem neuen Ort aus gestartet, bietet StudioLauncher an, die Einträge auf diese Datei umzustellen. Liegt die neue Version am alten Ort (gleicher Dateiname), werden die Einträge ohne Nachfrage aktualisiert.

## Portable Nutzung (USB-Stick)

Neben der ausführbaren Datei eine leere Datei `studiolauncher.portable` anlegen. StudioLauncher speichert dann alle Daten im Ordner `StudioLauncherData` neben dem Programm statt im Benutzerprofil. Medienpfade werden automatisch angepasst, wenn sich der Laufwerksbuchstabe ändert.

## StudioLauncher entfernen

1. Falls StudioLauncher ins System eingetragen wurde: unter Windows *Einstellungen → Apps → Installierte Apps → StudioLauncher → Deinstallieren*, unter Linux **Hilfe → Ins Startmenü / auf den Desktop … → Einträge entfernen**.
2. Programmdatei und Datenordner löschen (siehe [Datenverzeichnis](../reference/data-directory.md)). StudioLauncher schreibt sonst nichts ins System.
