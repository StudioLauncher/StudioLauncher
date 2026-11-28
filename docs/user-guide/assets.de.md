# Assets

OBS speichert in seinen Szenensammlungen absolute Dateipfade zu Bildern, Videos, Tönen und anderen Medien. Solche Pfade funktionieren nicht mehr, wenn eine Szenensammlung auf einem anderen Computer, unter einem anderen Benutzernamen oder von einem USB-Stick mit anderem Laufwerksbuchstaben genutzt wird.

Jeder Bereich hat deshalb einen **Assets-Ordner**. **Ordner öffnen** im Startprofil zeigt ihn im Dateimanager. Medien dort ablegen und in OBS aus diesem Ordner auswählen.

## Automatische Pfadanpassung

StudioLauncher merkt sich, wo der Assets-Ordner beim letzten OBS-Start lag. Hat sich der Ort geändert, werden alle Pfade in den Assets-Ordner vor dem nächsten Start umgeschrieben. Beim Export werden die Pfade durch einen Platzhalter ersetzt und beim Import auf den Assets-Ordner des importierenden Computers gesetzt.

## Medien einsammeln

**Medien einsammeln** kopiert alle Dateien, auf die die Szenensammlung des gewählten Startprofils *außerhalb* des Assets-Ordners verweist, nach `assets/collected/` und stellt die Szenensammlung auf die Kopien um. Danach hängt die Sammlung nicht mehr von den ursprünglichen Speicherorten ab. Fehlende Dateien bleiben unverändert.

Exporte enthalten solche externen Dateien immer; vor einem Export ist das Einsammeln also nicht nötig. Es ist sinnvoll, wenn die Originale verschoben oder gelöscht werden sollen.
