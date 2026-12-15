<p align="center"><img src="docs/assets/logo.png" width="96" height="96" alt=""></p>

# StudioLauncher

[English](README.md) | **Deutsch**

[![CI](https://github.com/StudioLauncher/StudioLauncher/actions/workflows/ci.yml/badge.svg)](https://github.com/StudioLauncher/StudioLauncher/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/StudioLauncher/StudioLauncher?include_prereleases&sort=semver)](https://github.com/StudioLauncher/StudioLauncher/releases)
[![License: LGPL-3.0-or-later](https://img.shields.io/badge/license-LGPL--3.0--or--later-blue)](LICENSE)
[![AI Autonomy Level 3 of 5 (semi-autonomous engineer)](https://img.shields.io/badge/AI%20Autonomy-Level%203%20of%205%20(semi--autonomous--engineer)-blue)](https://blog.jread.com/posts/ai-levels-of-autonomy-in-software-engineering/)

Launcher und Versionsverwaltung für [OBS Studio](https://obsproject.com) unter Windows und Linux.

- **Versionsverwaltung** – mehrere OBS-Versionen nebeneinander, Update mit einem Klick, jederzeit zurückwechseln, ungenutzte Versionen entfernen.
- **Startprofile** – OBS mit gewähltem OBS-Profil, gewählter Szenensammlung und eigener Plugin-Auswahl starten.
- **Plugin-Katalog** – die Plugins, die Flathub für OBS anbietet, installiert mit geprüften Prüfsummen; verwendet wird die neueste zur gewählten OBS-Version passende Plugin-Version, andere lassen sich je Profil festlegen. Plugins, die andere Software installiert hat, etwa die Stream-Deck-Integration unter Windows, werden automatisch erkannt.
- **Portable Medienpfade** – ein Medienordner je Benutzer; Pfade in Szenensammlungen werden angepasst, wenn eine Einrichtung auf einen anderen Computer umzieht.
- **Import/Export** – eine Datei pro Profil, auf Wunsch verschlüsselt mit einem Schlüssel, der per QR-Code auf dem Handy gespeichert wird.
- **Vollsicherung** – alles in einer passwortgeschützten, selbstentpackenden Datei, zum Beispiel für den Umzug auf einen neuen Computer.
- **Gastmodus** – Gäste arbeiten mit eigenen Profilen und entfernen danach alle ihre Daten.
- **Automatisierung** – Einrichtung und Start über die Kommandozeile vom ersten Start an: Datenordner, Startprofil, OBS-Version, Plugins und Einstellungen, auch ohne Fenster für Streaming-Server (`studiolauncher --help`).
- **Eine einzige Programmdatei** – keine Installation, keine Administratorrechte, alle Daten in einem Ordner. Auf Wunsch im Startmenü und auf dem Desktop. Läuft dank eingebautem Software-Renderer auch in virtuellen Maschinen ohne OpenGL (Windows).

> StudioLauncher ist ein unabhängiges Projekt und steht in keiner Verbindung zum OBS-Projekt, das es auch nicht unterstützt. OBS und OBS Studio sind eingetragene Marken der Wizards of OBS LLC. OBS Studio wird unverändert aus seinen offiziellen Quellen heruntergeladen.

## Motivation

OBS sucht selbstständig nach neuen Versionen und bietet an, sie zu installieren; unter Linux wird das Flatpak zusammen mit dem System aktualisiert. Ein Update kann Dinge kaputt machen, auf die eine Einrichtung angewiesen ist: ein Plugin, das nicht mehr lädt, eine Funktion, die sich anders verhält. Ein Zurückwechseln auf die vorherige Version ist bei einer regulären Installation nicht vorgesehen. Ein portables OBS macht es möglich, setzt aber Wissen voraus: woher man die richtige Version bekommt, wie man Konfiguration und Plugins getrennt hält und wie man zwischen ihnen wechselt.

Die Idee zu einem Werkzeug, das genau das übernimmt, trage ich seit Jahren mit mir herum. Es fehlten Zeit und Programmier-Routine, vor allem beim Erstellen von Programmen mit grafischer Oberfläche. Ich habe die Idee auch anderen Entwicklern vorgestellt, aber auch dort fand bisher niemand die Zeit.

Währenddessen fielen Streams aus: Updates machten Funktionen kaputt, Streams mussten abgesagt werden oder liefen nicht wie gedacht – frustrierend für Streamer und ihre Communitys gleichermaßen. StudioLauncher soll ein OBS-Update zu einer Entscheidung machen, die sich rückgängig machen lässt.

## Download

Die aktuelle Version gibt es auf der [Release-Seite](https://github.com/StudioLauncher/StudioLauncher/releases):

| Plattform | Datei | Quelle von OBS |
|---|---|---|
| Windows 10/11 x64 | `StudioLauncher-<version>-windows-x64.exe` | offizielle ZIP-Releases (portabler Modus) |
| Linux x86_64 | `StudioLauncher-<version>-linux-x86_64.zip` | offizielles Flatpak von Flathub (Flatpak erforderlich) |

Jedes Release enthält `SHA256SUMS` und Herkunftsnachweise des Builds (`gh attestation verify <datei> --repo StudioLauncher/StudioLauncher`).

## Dokumentation

Die Dokumentation gibt es unter **https://studiolauncher.github.io/StudioLauncher/de/** auf Deutsch und Englisch:

- [Benutzerhandbuch](https://studiolauncher.github.io/StudioLauncher/de/user-guide/installation/)
- [Automatisierung](https://studiolauncher.github.io/StudioLauncher/de/user-guide/automation/) und [Kommandozeile](https://studiolauncher.github.io/StudioLauncher/reference/command-line/) (Englisch)
- [Datenverzeichnis und Dateiformate](https://studiolauncher.github.io/StudioLauncher/reference/data-directory/) (Englisch)
- [Sicherheitskonzept der verschlüsselten Exporte](https://studiolauncher.github.io/StudioLauncher/security/) (Englisch)
- [Architektur](https://studiolauncher.github.io/StudioLauncher/development/architecture/) und [Bauen aus dem Quellcode](https://studiolauncher.github.io/StudioLauncher/development/building/) (Englisch)

## Aus dem Quellcode bauen

Benötigt Go und einen C-Compiler (MinGW-w64 unter Windows, GCC mit OpenGL/X11-Headern unter Linux):

```sh
go mod tidy          # nur beim ersten Auschecken, erzeugt go.sum
go build -o dist/studiolauncher ./cmd/studiolauncher
```

Einzelheiten: [docs/development/building.md](docs/development/building.md) (Englisch).

## Mitwirken

Beiträge sind willkommen – siehe [CONTRIBUTING.md](CONTRIBUTING.md) (Englisch). Plugins für den Katalog lassen sich mit einer [Katalog-Anfrage](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml) vorschlagen. Sicherheitslücken: [SECURITY.md](SECURITY.md).

## Einsatz von KI

Wie unter [Motivation](#motivation) beschrieben, scheiterte das Projekt bisher an Zeit und Routine beim Erstellen grafischer Programme. StudioLauncher entsteht deshalb mit Hilfe eines KI-Programmierassistenten (Claude von Anthropic); Commits, die er geschrieben hat, nennen ihn als Autor oder Mitautor.

Die Arbeit folgt strengen Vorgaben: Anforderungen, Entwurfsentscheidungen und Konventionen für Code, Oberfläche, Sicherheit und Dokumentation lege ich fest, und sie gelten für jede Änderung. Jede Änderung wird von mir geprüft, getestet und von Hand gepusht. Einzige Ausnahme sind die Aktualisierungen des Plugin-Katalogs, die ein Workflow des Projekts ohne KI aus den Plugin-Releases erzeugt. Die CI führt die eigenen Tests und Prüfungen des Projekts für beide Plattformen aus, und Releases teste ich vor der Veröffentlichung auf eigenen virtuellen Maschinen mit Windows und Linux.

Die Nutzung von StudioLauncher beinhaltet keinerlei KI, weder lokal noch über einen Online-Dienst. Das Programm verbindet sich nur mit den Downloadquellen von OBS, der Plugins, des Plugin-Katalogs und unter Windows der Visual-C++-Laufzeit.

## Lizenz

StudioLauncher steht unter der [GNU Lesser General Public License v3.0 oder später](LICENSE).

Komponenten Dritter und ihre Lizenzen nennt die [Dokumentation](https://studiolauncher.github.io/StudioLauncher/de/legal/); das Programm zeigt ihre vollständigen Lizenztexte unter *Über StudioLauncher → Lizenzen von Drittkomponenten*.
