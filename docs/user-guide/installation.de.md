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
| Startmenü bzw. Anwendungsliste | Verknüpfung im Startmenü des Benutzers | `~/.local/share/applications/io.github.studiolauncher.desktop`, Symbol in `~/.local/share/icons/hicolor/256x256/apps` |
| Liste der installierten Apps | Eintrag unter *Einstellungen → Apps*; **Deinstallieren** entfernt nur die Einträge | – |
| Desktop (optional) | Verknüpfung auf dem Desktop | Starter im Desktop-Ordner |

Die Einträge verweisen auf die Programmdatei, aus der StudioLauncher gestartet wurde; Administratorrechte sind nicht nötig. Wird eine neue Version heruntergeladen und von ihrem neuen Ort aus gestartet, bietet StudioLauncher an, die Einträge auf diese Datei umzustellen. Liegt die neue Version am alten Ort (gleicher Dateiname), werden die Einträge ohne Nachfrage aktualisiert.

## Portable Nutzung (USB-Stick)

Beim ersten Start fragt StudioLauncher, wo die Daten liegen sollen (siehe [Erster Start](first-start.md)). Mit **StudioLauncher portabel benutzen** landen alle Daten – OBS-Versionen, Profile, Plugins, Assets und Einstellungen – im Ordner `StudioLauncherData` neben der Programmdatei. Die Programmdatei dazu zuerst auf einen USB-Stick oder ein externes Laufwerk kopieren und von dort starten; der Ordner entsteht daneben.

- Bei jedem Start hat ein Ordner `StudioLauncherData` mit Daten neben der Programmdatei Vorrang vor dem Datenordner des Computers.
- Medienpfade werden automatisch angepasst, wenn sich der Laufwerksbuchstabe ändert.
- Jede OBS-Version belegt mehrere hundert Megabyte; ein schneller USB-3-Stick oder eine SSD ist empfehlenswert.
- Vor dem Abziehen des Sticks OBS und StudioLauncher schließen.
- **Windows:** Mit FAT32 oder exFAT formatierte Sticks kennen keine Ordnerverknüpfungen. StudioLauncher verschiebt die OBS-Konfiguration dann für die Dauer der Sitzung in die OBS-Version und danach zurück; endet eine Sitzung unerwartet, wird das beim nächsten Start bereinigt.
- **Linux:** OBS-Versionen sind Flatpak-Installationen und brauchen ein Linux-Dateisystem. Für die portable Nutzung den Stick mit ext4 (oder einem anderen Linux-Dateisystem) formatieren; auf FAT32, exFAT oder NTFS schlägt die Installation fehl, und StudioLauncher warnt bei der Auswahl.

Die Markierung neben dem Namen oben links zeigt den verwendeten Speicherort: **portabel** oder den Namen des Computers. Ein Klick darauf zeigt beide Speicherorte und wechselt zwischen ihnen (StudioLauncher startet neu). So lässt sich auch auf einem Computer, auf dem StudioLauncher schon eingerichtet ist, eine portable Einrichtung anlegen, und beide lassen sich abwechselnd nutzen. Daten zwischen beiden überträgt [Export und Import](import-export.md) oder eine Vollsicherung.

Statt der Auswahl legt eine leere Datei `studiolauncher.portable` neben der Programmdatei den portablen Ordner direkt fest, ebenso die Kommandozeilenoption `--portable` (siehe [Automatisierung](automation.md)).

## StudioLauncher entfernen

1. Falls StudioLauncher ins System eingetragen wurde: unter Windows *Einstellungen → Apps → Installierte Apps → StudioLauncher → Deinstallieren*, unter Linux **Hilfe → Ins Startmenü / auf den Desktop … → Einträge entfernen**.
2. Windows: Falls StudioLauncher die virtuelle Kamera eingerichtet hat, sie über **Einstellungen → Virtuelle Kamera → Entfernen** entfernen (Schritt 1 bietet das ebenfalls an).
3. Programmdatei und Datenordner löschen (siehe [Datenverzeichnis](../reference/data-directory.md) (englisch)). StudioLauncher schreibt sonst nichts ins System.
