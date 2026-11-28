# Erster Start

Beim ersten Start ist noch keine OBS-Version installiert. StudioLauncher zeigt einen Willkommensbildschirm mit der Liste der verfügbaren Versionen; die neueste stabile Version ist vorausgewählt.

1. Version wählen und **OBS Studio herunterladen** anklicken.
2. Ist auf dem Computer bereits OBS eingerichtet, wird **Meine OBS-Profile, Szenensammlungen und Plugins übernehmen** angeboten und ist aktiviert. Die vorhandene Einrichtung wird kopiert, nicht verschoben; das regulär installierte OBS funktioniert unverändert weiter. Was dabei geschieht, beschreibt [Installiertes OBS übernehmen](import-export.md#installiertes-obs-ubernehmen); dort lässt sich die Übernahme auch später auslösen.
3. Nach dem Download öffnet sich das Hauptfenster mit einem ersten Startprofil.

Unter Linux lädt die erste Installation das OBS-Flatpak samt Laufzeitumgebung. Je nach Verbindung dauert das einige Minuten.

## Hauptfenster

| Bereich | Zweck |
|---|---|
| Linke Spalte | Liste der [Startprofile](profiles.md) mit Schaltflächen zum Anlegen, Duplizieren und Löschen |
| Rechte Spalte | Einstellungen des gewählten Startprofils: Name, OBS-Profil, Szenensammlung, [Plugins](plugins.md), [Assets-Ordner](assets.md) |
| Unten links | **Beenden** |
| Unten Mitte | **Import / Export** und **Gast** |
| Unten rechts | Auswahl der OBS-Version und **OBS starten** |
| Oben rechts | **Nach Updates suchen**, **Versionen bereinigen**, **Einstellungen** und **Hilfe** (Dokumentation, Datenordner, Protokolldatei, Info) |

Ist eine neuere OBS-Version verfügbar, erscheint über den Spalten ein Hinweis mit **Jetzt aktualisieren**. Siehe [OBS-Versionen](versions.md).

## OBS starten

**OBS starten** startet die gewählte OBS-Version mit dem gewählten Startprofil. Solange OBS läuft, ist das Launcher-Fenster ausgeblendet; es erscheint wieder, sobald OBS geschlossen wird. Über das Symbol im Infobereich (sofern die Desktop-Umgebung eines anbietet) lässt es sich auch vorher anzeigen.

StudioLauncher merkt sich das zuletzt genutzte Startprofil und die zuletzt genutzte OBS-Version.
