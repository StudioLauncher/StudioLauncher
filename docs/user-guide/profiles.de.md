# Startprofile

Ein Startprofil beschreibt, *was* gestartet wird:

| Einstellung | Bedeutung |
|---|---|
| Name | Anzeigename im Launcher |
| OBS-Profil | Encoder-, Ausgabe-, Audio-, Video- und Stream-Einstellungen (OBS-Menü *Profil*) |
| Szenensammlung | Szenen und Quellen, die OBS beim Start öffnet (OBS-Menü *Szenensammlung*) |
| Plugins | Drittanbieter-Plugins, die für dieses Profil geladen werden |

Mehrere Startprofile können dasselbe OBS-Profil oder dieselbe Szenensammlung nutzen. Beim Löschen eines Startprofils bleiben OBS-Profil und Szenensammlung erhalten.

## OBS-Profile und Szenensammlungen anlegen

Die Schaltflächen **+** neben *OBS-Profil* und *Szenensammlung* legen neue, leere Einträge an. OBS ergänzt beim ersten Start seine Standardwerte und erzeugt eine Standardszene. Profile und Sammlungen, die in OBS angelegt wurden, erscheinen automatisch in den Listen.

## Wo OBS seine Einstellungen ablegt

Alle OBS-Einstellungen des regulären Benutzers liegen in dessen eigenem *Bereich* (Space) im Datenordner von StudioLauncher, unabhängig von der OBS-Version. Ein Wechsel der OBS-Version behält daher alle Profile und Sammlungen. Siehe [Datenverzeichnis](../reference/data-directory.md).

!!! warning "Zurückwechseln auf ältere Versionen"
    Eine neuere OBS-Version kann Einstellungen in ein Format umwandeln, das ältere Versionen nicht vollständig verstehen. Bevor eine neuere OBS-Version zum ersten Mal startet, kopiert StudioLauncher deshalb alle OBS-Profile und Szenensammlungen in den Ordner `backups` des Bereichs (die fünf jüngsten Kopien bleiben erhalten). Zum Zurückwechseln OBS schließen, den Ordner `basic` der gewünschten Sicherung über `obs-config/obs-studio/basic` kopieren und die ältere Version starten.
