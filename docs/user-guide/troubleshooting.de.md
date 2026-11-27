# Fehlerbehebung

Die Protokolldatei (**Hilfe → Protokolldatei öffnen**, oben rechts) verzeichnet jeden Download, jede Installation und jeden Start. Die beiden vorherigen Protokolle bleiben als `.1` und `.2` erhalten. Stream-Schlüssel aus OBS-Protokollen oder -Einstellungen nie veröffentlichen.

## Das Launcher-Fenster erscheint nicht

StudioLauncher zeichnet sein Fenster mit OpenGL 2.1 oder neuer. Virtuelle Maschinen ohne 3D-Beschleunigung bieten nur OpenGL 1.1; StudioLauncher zeigt dann ein Hinweisfenster mit der Ursache und beendet sich.

- **VirtualBox:** *Ändern → Anzeige*: Grafikcontroller *VBoxSVGA*, *3D-Beschleunigung aktivieren*, Gasterweiterungen installieren.
- **VMware:** *Einstellungen → Anzeige*: *3D-Grafik beschleunigen* aktivieren, VMware Tools installieren.
- **Hyper-V, KVM/QEMU und andere ohne 3D für Windows-Gäste:** den Mesa-Software-Renderer verwenden. Das Archiv `mesa3d-…-release-msvc.7z` von [mesa-dist-win](https://github.com/pal1000/mesa-dist-win/releases) herunterladen und alle `.dll`-Dateien aus dessen Ordner `x64` neben `StudioLauncher-….exe` kopieren.

OBS Studio selbst benötigt Direct3D 11 und läuft in VMs ohne Grafikkarte langsam; die VM eignet sich zum Testen des Launchers, nicht für den Produktivbetrieb.

## OBS startet nicht (Windows)

- **`VCRUNTIME140.dll` oder `MSVCP140.dll` fehlt:** das aktuelle *Microsoft Visual C++ Redistributable (x64)* von der Microsoft-Website installieren.
- **Meldung „OBS … is damaged or incomplete“:** Möglicherweise hat ein Virenscanner Dateien entfernt. Version entfernen (**Versionen bereinigen**, oben rechts) und neu installieren.
- **Ordner `config.backup-…` in einem Versionsordner:** Diese Version wurde direkt, ohne Launcher, gestartet. StudioLauncher hat die dabei entstandene Konfiguration beiseitegelegt statt sie zu löschen.

## Flatpak nicht gefunden (Linux)

Flatpak über die Paketverwaltung der Distribution installieren ([Anleitung](https://flatpak.org/setup/)) und StudioLauncher neu starten. Flathub muss nicht selbst eingerichtet werden; StudioLauncher richtet eigene, private Installationen ein.

## Es werden keine Versionen angeboten

Die Liste kommt von GitHub (Windows) bzw. Flathub (Linux). Hinter Proxy oder Firewall müssen diese Server erreichbar sein. Ohne Verbindung nutzt StudioLauncher die zuletzt bekannte Liste.

## Ein Plugin wird nicht geladen

- Den Hinweis nach dem Start beachten: Plugins ohne Version für die gewählte OBS-Version werden übersprungen.
- Plugins, die für eine neuere OBS-Version gebaut sind, lehnt OBS ab Version 32 ab.
- Unter Linux sind Plugins nur als Flathub-Erweiterungen verfügbar.

## Medien fehlen nach dem Umzug auf einen anderen Computer

Medien außerhalb des Assets-Ordners werden mit ihrem absoluten Pfad referenziert. Mit **Medien einsammeln** oder einem Export/Import wird die Szenensammlung portabel (siehe [Assets](assets.md)).

## „StudioLauncher läuft bereits“

Ein Datenordner kann nur von einer Instanz gleichzeitig genutzt werden. Das vorhandene Fenster über das Symbol im Infobereich zurückholen oder den anderen Prozess beenden.

## Neu beginnen

StudioLauncher schließen und den Datenordner löschen (siehe [Datenverzeichnis](../reference/data-directory.md)). Wichtige Profile vorher exportieren.
