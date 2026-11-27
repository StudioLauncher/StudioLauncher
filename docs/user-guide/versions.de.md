# OBS-Versionen

StudioLauncher installiert OBS-Versionen in seinen eigenen Datenordner. Die installierten Versionen beeinflussen weder sich gegenseitig noch eine anderweitig installierte OBS-Version.

## Version wählen

Die Auswahlliste neben **OBS starten** zeigt

- installierte Versionen und
- neuere, herunterladbare Versionen (gekennzeichnet mit *herunterladen*).

Wird eine noch nicht installierte Version gewählt, bietet StudioLauncher den Download an. Die Auswahl wird gespeichert.

## Updates

StudioLauncher sucht beim Start und höchstens alle sechs Stunden nach neuen OBS-Versionen (Menü **OBS → Nach Updates suchen** prüft sofort). Gibt es eine Version, die neuer ist als alle installierten, erscheint ein Hinweis:

- **Jetzt aktualisieren** lädt die neue Version herunter und wählt sie aus. Alle Startprofile funktionieren weiter.
- **Später** blendet den Hinweis aus, bis die nächste Version erscheint.

Ältere Versionen bleiben installiert; ein Zurückwechseln ist jederzeit möglich. Nach einem Update ist die neue Version vorausgewählt, solange keine andere gewählt wird.

Vorabversionen (Beta, Release Candidate) werden nur angeboten, wenn sie unter **Extras → Einstellungen** aktiviert sind.

## Versionen entfernen

**OBS → OBS-Versionen bereinigen** listet die installierten Versionen mit dem Datum der letzten Nutzung und dem belegten Speicherplatz. Zu entfernende Versionen auswählen und zweimal bestätigen; das Löschen ist endgültig. Profile, Szenensammlungen und Assets bleiben unberührt; entfernte Versionen lassen sich später erneut herunterladen.

## Wie Versionen getrennt werden

=== "Windows"

    Jede Version ist das offizielle ZIP-Archiv, in einen eigenen Ordner entpackt und im Portable-Modus von OBS gestartet. Der eingebaute Updater von OBS ist für diese Kopien abgeschaltet; eine Version ändert sich also nie unbemerkt.

=== "Linux"

    Jede Version wird von Flathub in eine eigene, private Flatpak-Installation geladen und auf den Flathub-Build dieser Version festgelegt. Flathub hält nur einen begrenzten Verlauf vor; sehr alte Versionen werden eventuell nicht mehr angeboten. Jede Version bringt ihre eigene Flatpak-Laufzeitumgebung mit und belegt dadurch mehrere hundert Megabyte.
