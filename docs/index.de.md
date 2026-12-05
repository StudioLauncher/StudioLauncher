# StudioLauncher

StudioLauncher ist ein Launcher und eine Versionsverwaltung für [OBS Studio](https://obsproject.com). Er hält mehrere OBS-Versionen nebeneinander bereit, startet OBS mit einer gewählten Kombination aus OBS-Profil, Szenensammlung und Plugins und überträgt komplette Einrichtungen auf andere Computer.

!!! note "Unabhängiges Projekt"
    StudioLauncher steht in keiner Verbindung zum OBS Project. OBS Studio wird unverändert aus den offiziellen Quellen geladen (GitHub-Releases unter Windows, Flathub unter Linux).

## Funktionen

- **Versionsverwaltung** – jede OBS-Version ab 30.0 installieren, jederzeit zurückwechseln, Hinweis auf neuere Versionen erhalten und nicht mehr genutzte Versionen entfernen.
- **Startprofile** – ein Startprofil verbindet ein OBS-Profil, eine Szenensammlung und eine Auswahl an Plugins. Plugins, die nicht zum Profil gehören, werden nicht geladen.
- **Plugin-Katalog** – Plugins werden aus einem kuratierten Katalog mit geprüften Prüfsummen installiert. Die Ablagestruktur, die die gewählte OBS-Version erwartet, wird automatisch hergestellt.
- **Assets-Ordner** – Medien aus den Szenen liegen in einem eigenen Ordner; Dateipfade werden automatisch angepasst, wenn ein Profil auf einem anderen Computer genutzt wird.
- **Import und Export** – Profil, Szenensammlungen und Medien werden in eine Datei gepackt, auf Wunsch verschlüsselt mit einem Schlüssel, der als QR-Code auf dem Handy gespeichert wird.
- **Gastmodus** – Besucher nutzen ihre eigenen Profile an einem fremden Computer und entfernen anschließend alle ihre Daten.
- **Portabel** – eine einzige ausführbare Datei für Windows und Linux. Alle Daten liegen in einem Ordner.
- **Automatisierung** – Einrichtung und Start über die Kommandozeile vom ersten Start an, auch ohne Fenster, zum Beispiel auf Streaming-Servern.

## Plattformen

| Plattform | Bezug von OBS | Hinweise |
|---|---|---|
| Windows 10/11 (x64) | Offizielle ZIP-Archive von GitHub, Portable-Modus | Voller Funktionsumfang |
| Linux (x86_64) | Offizielles Flatpak von Flathub | Flatpak erforderlich; Plugins als Flathub-Erweiterungen |
| macOS | – | Nicht unterstützt |

## Loslegen

1. Neueste Version von der [Release-Seite](https://github.com/StudioLauncher/StudioLauncher/releases) herunterladen.
2. Der [Installationsanleitung](user-guide/installation.md) folgen.
3. Unter [Erster Start](user-guide/first-start.md) gibt es einen kurzen Rundgang.
