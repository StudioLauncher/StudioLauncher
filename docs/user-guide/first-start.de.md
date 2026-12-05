# Erster Start

Beim ersten Start fragt StudioLauncher zuerst, wo die Daten liegen sollen:

| Option | Datenordner |
|---|---|
| **StudioLauncher auf diesem PC benutzen (empfohlen)** | der Anwendungsdatenordner des Benutzerkontos (siehe [Datenverzeichnis](../reference/data-directory.md) (englisch)) |
| **StudioLauncher portabel benutzen** | `StudioLauncherData` neben der Programmdatei, zum Beispiel auf einem USB-Stick (siehe [Portable Nutzung](installation.md#portable-nutzung-usb-stick)) |

Vor dieser Wahl wird nichts geschrieben. Auf der Kommandozeile trifft `--local` oder `--portable` die Wahl im Voraus, siehe [Automatisierung](automation.md). Danach ist noch keine OBS-Version installiert. StudioLauncher zeigt einen Willkommensbildschirm mit der Liste der verfügbaren Versionen; die neueste stabile Version ist vorausgewählt.

1. Version wählen und **OBS Studio herunterladen** anklicken.
2. Ist auf dem Computer bereits OBS eingerichtet, wird **Meine OBS-Profile, Szenensammlungen und Plugins übernehmen** angeboten und ist aktiviert. Die vorhandene Einrichtung wird kopiert, nicht verschoben; das regulär installierte OBS funktioniert unverändert weiter. Was dabei geschieht, beschreibt [Installiertes OBS übernehmen](import-export.md#installiertes-obs-ubernehmen); dort lässt sich die Übernahme auch später auslösen.
3. Nach dem Download öffnet sich das Hauptfenster mit einem ersten Startprofil.

Statt zuerst eine Version herunterzuladen, lässt sich eine vorhandene Einrichtung auch gleich übernehmen:

- **Profil importieren...** importiert ein [exportiertes Startprofil](import-export.md) und lädt die OBS-Version herunter, mit der es exportiert wurde.
- **Sicherung wiederherstellen...** stellt eine [Vollsicherung](import-export.md) samt Startprofilen und Einstellungen wieder her und lädt die im Wiederherstellungsdialog gewählten OBS-Versionen herunter.

Unter Linux lädt die erste Installation das OBS-Flatpak samt Laufzeitumgebung. Je nach Verbindung dauert das einige Minuten.

## Hauptfenster

| Bereich | Zweck |
|---|---|
| Oben links | Name und Speicherort: **portabel** oder der Name des Computers; ein Klick wechselt den Speicherort (siehe [Portable Nutzung](installation.md#portable-nutzung-usb-stick)) |
| Linke Spalte | Liste der [Startprofile](profiles.md) mit Schaltflächen zum Anlegen, Duplizieren und Löschen |
| Rechte Spalte | Einstellungen des gewählten Startprofils: Name, OBS-Profil, Szenensammlung, [Plugins](plugins.md), [Assets-Ordner](assets.md) |
| Unten links | **Beenden** |
| Unten Mitte | **Import / Export** und **Gast** |
| Unten rechts | Auswahl der OBS-Version mit einem Link zu den Versionshinweisen der gewählten Version, und **OBS starten** |
| Oben rechts | **Nach Updates suchen**, **Versionen bereinigen**, **Einstellungen** und **Hilfe** (Dokumentation, Datenordner, Protokolldatei, Info) |

Ist eine neuere OBS-Version verfügbar, erscheint über den Spalten ein Hinweis mit **Jetzt aktualisieren**. Siehe [OBS-Versionen](versions.md).

## OBS starten

**OBS starten** startet die gewählte OBS-Version mit dem gewählten Startprofil. Solange OBS läuft, ist das Launcher-Fenster ausgeblendet; es erscheint wieder, sobald OBS geschlossen wird. Über das Symbol im Infobereich (sofern die Desktop-Umgebung eines anbietet) lässt es sich auch vorher anzeigen.

StudioLauncher merkt sich das zuletzt genutzte Startprofil und für jedes Startprofil die OBS-Version, mit der es zuletzt gestartet wurde; beim Auswählen eines Profils wird diese Version gewählt (siehe [Startprofile](profiles.md)).
