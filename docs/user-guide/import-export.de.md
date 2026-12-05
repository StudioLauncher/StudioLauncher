# Import und Export

**Import / Export** packt ein Startprofil in eine einzelne `.slprofile`-Datei und fügt solche Dateien dem aktuellen Bereich hinzu.

## Inhalt eines Exports

- das OBS-Profil des Startprofils (einschließlich Stream-Dienst-Einstellungen und -Schlüsseln),
- die Szenensammlung des Startprofils und auf Wunsch weitere Szenensammlungen,
- der vollständige Assets-Ordner sowie jede Mediendatei, auf die von anderswo verwiesen wird, außer Medien in [Medienordnern](assets.md#medienordner); mit **Medien außerhalb des Assets-Ordners nicht einpacken** bleiben auch Medien von anderswo draußen, und ihre Pfade bleiben unverändert,
- die Liste der Plugins (die Plugins selbst werden beim Import neu geladen und gegen den Katalog geprüft).

## Verschlüsselter Export (empfohlen)

1. **Profil exportieren …** wählen, bei Bedarf weitere Szenensammlungen auswählen und **Verschlüsselt (empfohlen)** beibehalten.
2. Speicherort der Datei wählen.
3. Ein QR-Code und ein Schlüssel wie `K7QF-2MXA-…` werden angezeigt. QR-Code mit der Handykamera scannen und den angezeigten Text speichern, zum Beispiel in einer Notiz oder einem Passwort-Manager.
4. **Ich habe den Schlüssel auf meinem Handy gespeichert** bestätigen und **Exportieren** anklicken.

Der Schlüssel wird nur einmal angezeigt und von StudioLauncher nirgends gespeichert. Ohne ihn lässt sich die Datei nicht öffnen. Einzelheiten beschreibt die Seite [Sicherheit](../security.md).

## Unverschlüsselter Export

Einen unverschlüsselten Export kann jeder öffnen, der die Datei hat – einschließlich Stream-Schlüsseln und Passwörtern aus dem OBS-Profil. StudioLauncher verlangt vor dem Schreiben eine ausdrückliche Bestätigung. Nur für Dateien verwenden, die an einem sicheren Ort bleiben.

## Import

**Profil importieren …** fragt nach der Datei und bei verschlüsselten Dateien nach dem Schlüssel. Tippfehler im Schlüssel werden vor dem Entschlüsseln erkannt; Großschreibung und Bindestriche sind optional.

Vorhandene OBS-Profile und Szenensammlungen werden nie überschrieben. Ist ein Name vergeben, erhält der importierte Eintrag den Zusatz *(Import)*. Importierte Medien landen im Assets-Ordner; enthält dieser bereits Dateien, kommen sie in einen eigenen Unterordner `assets/imported/…`.

Die Medienordner des exportierenden Computers werden als Medienordner eingetragen. StudioLauncher meldet Medienordner und Medien, die es auf diesem Computer nicht gibt; die Ordner lassen sich unter **Medienordner...** im Abschnitt Assets auf ihren Ort setzen.

## Installiertes OBS übernehmen

**Import / Export → Installiertes OBS übernehmen …** übernimmt ein regulär installiertes OBS Studio (Windows-Installer, Paketverwaltung oder Flathub unter Linux):

- **Profile, Szenensammlungen und Plugin-Einstellungen** werden kopiert. Was es in StudioLauncher schon gibt, bleibt unverändert; das installierte OBS selbst wird nicht verändert.
- Ein **Startprofil** mit dem zuletzt verwendeten OBS-Profil und der zuletzt verwendeten Szenensammlung wird angelegt.
- **Plugins**: Plugins aus dem Katalog werden im Startprofil ausgewählt und als geprüfter Download geladen. Andere Plugins werden als [eigene Plugins](plugins.md#eigene-plugins) übernommen, samt ihrer Hilfsbibliotheken und Daten. Hat OBS ein Plugin zuletzt geladen, ist das für dessen Version vermerkt. Plugins aus `C:\ProgramData\obs-studio\plugins` (etwa von der Stream-Deck-Software) lädt StudioLauncher ohnehin. Plugins aus Paketen der Distribution können nicht übernommen werden, weil sie für das System-OBS gebaut sind; gibt es sie im Katalog, werden sie von dort gewählt.
- **Medien**: Szenen speichern Medien mit absoluten Pfaden, etwa `C:\Users\Anna\Videos\intro.mp4`. Sie bleiben, wo sie sind, und funktionieren auf diesem Computer weiter; Export und Vollsicherung packen sie ein. *Medien in den Assets-Ordner kopieren* (standardmäßig aus) kopiert sie in den Assets-Ordner (`assets/collected/…`) und stellt die Szenen darauf um; bei großen Sammlungen können das viele Gigabyte sein. Ordner mit großen Sammlungen lassen sich stattdessen als [Medienordner](assets.md#medienordner) eintragen.
- **OBS-Version**: Die Version des installierten OBS wird angeboten und nach dem Übernehmen heruntergeladen, sofern StudioLauncher sie anbietet.

Beim ersten Start bietet StudioLauncher dieselbe Übernahme an.

## Vollsicherung (PC-Umzug)

**Import / Export → Vollsicherung erstellen …** sichert alles auf einmal: alle Startprofile, OBS-Profile, Szenensammlungen, den Assets-Ordner, Medien, die Szenen von außerhalb des Assets-Ordners verwenden, eigene Plugins und die Launcher-Einstellungen. Gastbereiche werden nicht gesichert. Medien in [Medienordnern](assets.md#medienordner) werden nicht gesichert, die Liste der Medienordner schon.

| Option | Bedeutung |
|---|---|
| **Mit Passwort schützen** (Standard) | Die Sicherung wird mit dem Passwort verschlüsselt (mindestens 8 Zeichen). Ohne Passwort lässt sie sich nicht wiederherstellen; es wird nirgends gespeichert. |
| **Ohne Passwort und Verschlüsselung** | Nur nach ausdrücklicher Bestätigung; jeder mit Zugriff auf die Datei kann Stream-Schlüssel und Passwörter lesen. |
| **Selbstentpackend** (Standard) | Die Sicherungsdatei enthält StudioLauncher selbst (`.exe` unter Windows, `.run` unter Linux). Ohne diese Option entsteht eine `.slbackup`-Datei. |
| **Medien außerhalb des Assets-Ordners nicht einpacken** | Hält die Sicherung klein. Die Pfade bleiben unverändert; die Medien separat übertragen und ihre Ordner als Medienordner auf den neuen Ort setzen. |
| **OBS-Versionen und Plugins einschließen** (nur Windows) | Macht die Sicherung je OBS-Version mehrere hundert Megabyte größer. Ohne diese Option werden OBS-Versionen beim Wiederherstellen neu heruntergeladen. Unter Linux kommen OBS und Plugins immer neu von Flathub. |

Eine Prüfsumme in der Datei erkennt beschädigte oder unvollständige Sicherungen, bevor etwas geschrieben wird.

### Wiederherstellen auf einem neuen PC

1. Die selbstentpackende Sicherung auf den neuen PC kopieren und starten. Unter Linux die Datei vorher ausführbar machen (`chmod +x StudioLauncher-Sicherung-….run`).
2. Das Passwort eingeben.
3. Auswählen, ob StudioLauncher installiert (Windows: `%LOCALAPPDATA%\Programs\StudioLauncher`, Linux: `~/.local/bin`) und ins Startmenü eingetragen werden soll, und welche OBS-Versionen danach heruntergeladen werden.
4. **Wiederherstellen**. Anschließend startet StudioLauncher und lädt die gewählten OBS-Versionen herunter.

Eine `.slbackup`-Datei oder eine Sicherung von einem anderen Betriebssystem wird in einem laufenden StudioLauncher mit **Import / Export → Sicherung wiederherstellen …** zurückgespielt; StudioLauncher startet danach neu. Eine Windows-Sicherung lässt sich so auch unter Linux wiederherstellen (ohne die OBS-Versionen).

Vorhandene Profile und Einstellungen am Ziel werden nicht gelöscht, sondern in den Ordner `restore-backups/<Datum>` im Datenordner verschoben. Bereits installierte OBS-Versionen und Plugins bleiben erhalten.

Ist die Programmdatei signiert, macht das Anhängen der Sicherung die Signatur ungültig; Windows SmartScreen kann daher vor der selbstentpackenden Datei warnen.
