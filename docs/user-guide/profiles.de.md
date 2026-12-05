# Startprofile

Ein Startprofil beschreibt, *was* gestartet wird:

| Einstellung | Bedeutung |
|---|---|
| Name | Anzeigename im Launcher |
| OBS-Profil | Encoder-, Ausgabe-, Audio-, Video- und Stream-Einstellungen (OBS-Menü *Profil*) |
| Szenensammlung | Szenen und Quellen, die OBS beim Start öffnet (OBS-Menü *Szenensammlung*) |
| OBS-Version | *Letzter Start (x.y.z)* (Standard): die Version, mit der das Profil zuletzt gestartet wurde, oder eine seitdem als Update installierte neuere Version. Oder eine feste OBS-Version. Beim Auswählen des Profils wird diese Version unten gewählt; eine danach unten gewählte Version gilt für den nächsten Start und wird dann gemerkt |
| Plugins | Drittanbieter-Plugins, die für dieses Profil geladen werden |

Mehrere Startprofile können dasselbe OBS-Profil oder dieselbe Szenensammlung nutzen. Beim Löschen eines Startprofils bleiben OBS-Profil und Szenensammlung erhalten.

Ist die feste OBS-Version eines Profils nicht installiert, zeigt *OBS-Version* sie als *nicht installiert* und die Versionsauswahl unten als *(wird heruntergeladen)*; **OBS starten** lädt sie zuerst herunter und startet dann das Profil. Wird ein solches Profil mit einer anderen Version gestartet, fragt StudioLauncher vorher nach.

## OBS-Profile und Szenensammlungen anlegen

Die Schaltflächen **+** neben *OBS-Profil* und *Szenensammlung* legen neue, leere Einträge an. OBS ergänzt beim ersten Start seine Standardwerte und erzeugt eine Standardszene. Profile und Sammlungen, die in OBS angelegt wurden, erscheinen automatisch in den Listen.

## Wo OBS seine Einstellungen ablegt

Alle OBS-Einstellungen des regulären Benutzers liegen in dessen eigenem *Bereich* (Space) im Datenordner von StudioLauncher, unabhängig von der OBS-Version. Ein Wechsel der OBS-Version behält daher alle Profile und Sammlungen. Siehe [Datenverzeichnis](../reference/data-directory.md) (englisch).

## OBS aktualisieren und zurückwechseln

Eine neuere OBS-Version kann Einstellungen in ein Format umwandeln, das ältere Versionen nicht vollständig verstehen, oder mit einem wichtigen Plugin nicht funktionieren. Startet ein Startprofil zum ersten Mal mit einer neueren OBS-Version als beim letzten Mal, behält StudioLauncher deshalb den bisherigen Stand als eigenes Startprofil:

1. OBS-Profil und Szenensammlung werden kopiert; an ihre Namen wird `-Backup-OBS-<alte Version>` angehängt (zum Beispiel `Unbenannt-Backup-OBS-31.0.2`).
2. Ein neues Startprofil `<Name>-Backup-OBS-<alte Version>` (zum Beispiel `Standard-Backup-OBS-31.0.2`) nutzt diese Kopien sowie dieselben Plugins und Plugin-Versionen und ist fest auf die alte OBS-Version eingestellt.
3. Ein Hinweis nach dem Start nennt das neue Profil.

Funktioniert die neue Version nicht, das Backup-Profil auswählen und **OBS starten** klicken; die alte OBS-Version wird dabei automatisch gewählt. Das ursprüngliche Profil läuft mit der neuen Version weiter. Sobald die neue Version funktioniert, kann das Backup-Profil gelöscht werden; die Kopien von OBS-Profil und Szenensammlung bleiben erhalten und lassen sich in OBS entfernen (*Profil → Entfernen*, *Szenensammlung → Entfernen*).

Kein Backup-Profil entsteht für Profile, die bereits fest auf eine OBS-Version eingestellt sind, für Profile, die noch nie gestartet wurden, und wenn bereits ein Profil mit diesem Namen existiert. Wird die alte OBS-Version unter **Versionen bereinigen** entfernt, weist StudioLauncher auf Startprofile hin, die sie noch nutzen.

Zusätzlich kopiert StudioLauncher vor dem ersten Start einer neueren OBS-Version alle OBS-Profile und Szenensammlungen des Bereichs in den Ordner `backups` (die fünf jüngsten Kopien bleiben erhalten). Zum manuellen Wiederherstellen OBS schließen, den Ordner `basic` der gewünschten Sicherung über `obs-config/obs-studio/basic` kopieren und die ältere Version starten.
