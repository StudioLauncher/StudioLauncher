# Automatisierung

StudioLauncher lässt sich über die Kommandozeile einrichten und starten, vom allerersten Start an und ohne einen einzigen Klick: Datenordner, Startprofil, OBS-Version, Plugins und Einstellungen. Das eignet sich für Streaming-Server, vorbereitete Studio-Computer und Skripte zur Einrichtung. Alles andere bleibt, wie es ist: Das Fenster lässt sich jederzeit öffnen, um Versionen, Plugins und Profile zu verwalten, und Änderungen dort gelten auch für den nächsten automatischen Start.

Die [Referenz der Kommandozeile](../reference/command-line.md) (englisch) beschreibt jede Option im Detail.

## Überblick

| Aufgabe | Optionen |
|---|---|
| Datenordner ohne Nachfrage wählen | `--local`, `--portable` oder `--data-dir ORDNER` |
| Startprofil wählen, bei Bedarf anlegen | `--profile NAME` |
| OBS-Version festlegen oder der neuesten Version folgen | `--obs-version 32.0.4` oder `--obs-version latest` |
| Plugins wählen | `--plugins move-transition,advanced-scene-switcher` |
| Einstellungen ändern | `--set NAME=WERT`, zum Beispiel `--set obs-admin=off` |
| OBS starten | `--start` |
| Ohne Launcher-Fenster arbeiten | `--headless` |
| Namen, IDs und Versionen nachschlagen | `--list profiles`, `--list versions`, `--list plugins` |

## Einen Computer in einem Schritt einrichten

Der folgende Befehl richtet StudioLauncher auf einem neuen Computer ein und bereitet das Startprofil *Stream* vor, ohne ein Fenster zu öffnen:

=== "Linux"

    ```sh
    ./StudioLauncher/studiolauncher --local --headless \
      --profile Stream --obs-version latest \
      --plugins move-transition,advanced-scene-switcher
    ```

=== "Windows (cmd)"

    ```bat
    start "" /wait StudioLauncher.exe --local --headless --profile Stream --obs-version latest --plugins move-transition,advanced-scene-switcher
    ```

1. `--local` legt den Datenordner des Benutzerkontos an; die Frage des ersten Starts entfällt. `--portable` würde stattdessen `StudioLauncherData` neben der Programmdatei anlegen.
2. Das Startprofil *Stream* wird angelegt, zusammen mit einem gleichnamigen OBS-Profil und einer gleichnamigen Szenensammlung.
3. Mit `--obs-version latest` folgt das Profil der jeweils neuesten OBS-Version; sie wird jetzt heruntergeladen.
4. Die beiden Plugins werden ausgewählt und heruntergeladen, sodass der erste Start nichts mehr herunterladen muss.

Derselbe Befehl kann jederzeit erneut laufen: Er ändert nur, was abweicht, und lädt nur herunter, was fehlt. Um OBS zu starten, `--start` ergänzen oder später einzeln aufrufen:

```sh
./StudioLauncher/studiolauncher --headless --start --profile Stream
```

Unter Windows wie oben mit `start "" /wait …` warten, sonst wartet die Eingabeaufforderung nicht auf StudioLauncher und dessen Ausgabe erscheint erst nach der nächsten Eingabezeile; siehe [Ausgabe unter Windows](../reference/command-line.md#output-on-windows) (englisch).

## IDs und Versionen nachschlagen

```sh
studiolauncher --list plugins     # IDs für --plugins, mit neuester Version
studiolauncher --list versions    # installierte und herunterladbare OBS-Versionen
studiolauncher --list profiles    # Startprofile mit OBS-Version und Plugins
```

Mit `--json` erscheinen die Listen als JSON für Skripte. Eine bestimmte Version eines Plugins wird mit `@` gewählt, zum Beispiel `--plugins advanced-scene-switcher@1.29.2`.

## OBS automatisch starten

**Mit Fenster.** Ein Autostart-Eintrag oder eine Verknüpfung mit `--start --profile Stream` öffnet den Launcher, bereitet das Profil mit Fortschrittsanzeige vor und startet OBS. Solange OBS läuft, ist das Fenster ausgeblendet; nach dem Schließen von OBS erscheint es wieder.

**Ohne Fenster.** Mit `--headless --start` läuft StudioLauncher im Hintergrund, wartet auf OBS und räumt auf, wenn OBS geschlossen wird. Der Exit-Code sagt einer Dienstverwaltung, wie OBS beendet wurde: 0 bei normalem Schließen, 6 nach einem Absturz.

=== "Linux (systemd-Benutzerdienst)"

    `~/.config/systemd/user/obs-stream.service`:

    ```ini
    [Unit]
    Description=OBS Studio with StudioLauncher
    After=graphical-session.target
    PartOf=graphical-session.target

    [Service]
    ExecStart=%h/StudioLauncher/studiolauncher --headless --start --profile Stream --quiet
    Restart=on-failure
    RestartSec=10

    [Install]
    WantedBy=graphical-session.target
    ```

    Aktivieren mit `systemctl --user enable --now obs-stream.service`. OBS braucht die Anzeige der Desktop-Sitzung; Desktop-Umgebungen, die `graphical-session.target` starten, geben sie an Benutzerdienste weiter. Wird der Dienst gestoppt, schließt OBS und StudioLauncher räumt auf.

=== "Windows (Aufgabenplanung)"

    Eine Aufgabe mit dem Trigger *Bei Anmeldung*, der Option *Nur ausführen, wenn der Benutzer angemeldet ist* (OBS braucht den Desktop) und der Aktion *Programm starten* anlegen:

    - Programm: der Pfad zu `StudioLauncher.exe`
    - Argumente: `--headless --start --profile Stream --set obs-admin=off`

    `--set obs-admin=off` startet OBS ohne Administratorrechte, sodass keine Bestätigung von Windows nötig ist (siehe unten).

## Zu beachten

- **Eine Instanz pro Datenordner.** Solange StudioLauncher mit einem Datenordner geöffnet ist, endet ein zweiter Start mit demselben Ordner mit Exit-Code 2, ohne etwas zu tun.
- **Administratorrechte unter Windows.** OBS startet standardmäßig mit Administratorrechten, und Windows fragt bei jedem Start nach einer Bestätigung. Wo niemand bestätigt, `--set obs-admin=off` verwenden oder StudioLauncher selbst mit Administratorrechten ausführen. Auch das Einrichten der [virtuellen Kamera](troubleshooting.md#virtuelle-kamera-starten-fehlt) braucht sie einmalig; `--set virtual-camera=off` schaltet das ab. Eine fehlende Visual-C++-Laufzeit wird vor dem Start installiert, was ebenfalls Administratorrechte erfordert.
- **Plugins werden ersetzt.** `--plugins` legt die vollständige Auswahl fest. Plugins, die andere Software installiert hat (Windows, zum Beispiel die Stream-Deck-Integration), werden abgeschaltet, sofern sie nicht mit ihrer `local:`-ID aufgeführt sind.
- **Feste oder neueste Version.** `--obs-version latest` aktualisiert OBS bei jedem Aufruf mit dieser Option. Für Einrichtungen, die gleich bleiben müssen, die Version festlegen, zum Beispiel `--obs-version 32.0.4`.
- **Szenen und OBS-Einstellungen.** Szenensammlungen, Stream-Schlüssel und Ausgabeeinstellungen gehören zu OBS und werden nicht über die Kommandozeile festgelegt. Sie einmal vorbereiten und per [Export und Import](import-export.md) oder Vollsicherung übertragen, oder die OBS-Dateien in den Datenordner legen (`spaces/default/obs-config/obs-studio`, siehe [Datenverzeichnis](../reference/data-directory.md) (englisch)).
- **Fehler.** Ein unbekanntes Plugin, eine nicht vorhandene Plugin-Version oder eine nicht angebotene OBS-Version brechen den Aufruf ab, bevor etwas geändert wird. Die [Exit-Codes](../reference/command-line.md#exit-codes) (englisch) unterscheiden die Ursachen; Einzelheiten stehen in der Protokolldatei im Datenordner.
