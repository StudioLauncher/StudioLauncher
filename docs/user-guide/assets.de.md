# Assets

OBS speichert in seinen Szenensammlungen absolute Dateipfade zu Bildern, Videos, Tönen und anderen Medien. Solche Pfade funktionieren nicht mehr, wenn eine Szenensammlung auf einem anderen Computer, unter einem anderen Benutzernamen oder von einem USB-Stick mit anderem Laufwerksbuchstaben genutzt wird.

Jeder Bereich hat deshalb einen **Assets-Ordner**. **Ordner öffnen** im Startprofil zeigt ihn im Dateimanager. Medien dort ablegen und in OBS aus diesem Ordner auswählen.

## Automatische Pfadanpassung

StudioLauncher merkt sich, wo der Assets-Ordner beim letzten OBS-Start lag. Hat sich der Ort geändert, werden alle Pfade in den Assets-Ordner vor dem nächsten Start umgeschrieben. Beim Export werden die Pfade durch einen Platzhalter ersetzt und beim Import auf den Assets-Ordner des importierenden Computers gesetzt.

## Medien außerhalb des Assets-Ordners

Medien können auch bleiben, wo sie sind. Auf demselben Computer funktionieren Pfade außerhalb des Assets-Ordners weiter; kopiert werden muss nichts. Export und Vollsicherung packen solche Dateien automatisch ein (sofern das für einen Export oder eine Sicherung nicht abgeschaltet wird), damit die Szenen auch auf einem anderen Computer funktionieren.

## Medien einsammeln

**Medien einsammeln** kopiert alle Dateien, auf die die Szenensammlung des gewählten Startprofils *außerhalb* des Assets-Ordners und der Medienordner verweist, nach `assets/collected/` und stellt die Szenensammlung auf die Kopien um. Während des Kopierens erscheint eine Fortschrittsanzeige; am Ende meldet StudioLauncher, wie viele Dateien mit welcher Gesamtgröße kopiert wurden. Danach hängt die Sammlung nicht mehr von den ursprünglichen Speicherorten ab. Fehlende Dateien und die Originale bleiben unverändert.

Vor einem Export ist das Einsammeln nicht nötig. Es ist sinnvoll, wenn die Originale verschoben oder gelöscht werden sollen.

## Medienordner

Große Mediensammlungen (zum Beispiel mehrere Ordner mit Videos von vielen Gigabyte) müssen nirgendwohin kopiert werden. **Medienordner...** trägt solche Ordner für den Bereich ein:

- Medien darin werden nie in den Assets-Ordner kopiert,
- Export und Vollsicherung packen sie nicht ein; die Pfade in den Szenen bleiben unverändert, und ein Export nennt die Ordner, damit der importierende Computer sie ebenfalls einträgt,
- **Ändern...** setzt einen Ordner auf seinen neuen Ort, etwa auf einem anderen Computer, mit anderem Laufwerksbuchstaben oder nach dem Verschieben. StudioLauncher passt dann alle Pfade in den Ordner in jeder Szenensammlung des Bereichs an,
- **Entfernen** beendet nur die Eintragung; Medien und Pfade bleiben unverändert.

Ein Ordner, den es auf diesem Computer nicht gibt, ist in der Liste gekennzeichnet, und der Abschnitt Assets zeigt einen Hinweis, zum Beispiel nach dem Import eines Profils oder dem Wiederherstellen einer Sicherung von einem anderen Computer. Die Medien selbst werden separat übertragen, etwa auf einer externen Festplatte.

## Pfade zu Plugin- und OBS-Dateien

Manche Filter verwenden Dateien, die OBS oder ein Plugin mitbringt, zum Beispiel die LUT-Dateien von *LUT anwenden* oder die Beispiel-Shader des Shader-Filters. OBS speichert deren vollständigen Pfad. Bei den OBS-Versionen von StudioLauncher unter Windows hängt dieser Pfad von der OBS-Version und vom Plugin-Ordner der Sitzung ab, und in Szenensammlungen aus einem installierten OBS zeigt er auf dessen Programmordner. Vor jedem Start setzt StudioLauncher deshalb Verweise auf solche Dateien, die es nicht mehr gibt, auf dieselbe Datei in der gestarteten OBS-Version und den Plugins, sofern sie dort vorhanden ist. Funktionierende Verweise bleiben unverändert.
