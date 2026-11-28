# Import und Export

**Import / Export** packt ein Startprofil in eine einzelne `.slprofile`-Datei und fügt solche Dateien dem aktuellen Bereich hinzu.

## Inhalt eines Exports

- das OBS-Profil des Startprofils (einschließlich Stream-Dienst-Einstellungen und -Schlüsseln),
- die Szenensammlung des Startprofils und auf Wunsch weitere Szenensammlungen,
- der vollständige Assets-Ordner sowie jede Mediendatei, auf die von anderswo verwiesen wird,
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
