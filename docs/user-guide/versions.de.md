# OBS-Versionen

StudioLauncher installiert OBS-Versionen in seinen eigenen Datenordner. Die installierten Versionen beeinflussen weder sich gegenseitig noch eine anderweitig installierte OBS-Version.

## Version wählen

Die Auswahlliste neben **OBS starten** zeigt

- installierte Versionen und
- neuere, herunterladbare Versionen (gekennzeichnet mit *herunterladen*).

Wird eine noch nicht installierte Version gewählt, bietet StudioLauncher den Download an. Die Auswahl wird gespeichert.

## Updates

StudioLauncher sucht beim Start und höchstens alle sechs Stunden nach neuen OBS-Versionen (**Nach Updates suchen** oben rechts prüft sofort). Gibt es eine Version, die neuer ist als alle installierten, erscheint ein Hinweis:

- **Jetzt aktualisieren** lädt die neue Version herunter und wählt sie aus. Alle Startprofile, die nicht fest auf eine Version eingestellt sind, wechseln auf sie (*Letzter Start* zeigt die neue Version).
- **Später** blendet den Hinweis aus, bis die nächste Version erscheint.

Ältere Versionen bleiben installiert; ein Zurückwechseln ist jederzeit möglich. Nach einem Update ist die neue Version vorausgewählt, solange keine andere gewählt wird. Beim ersten Start eines Startprofils mit der neuen Version bleiben die bisherigen Einstellungen als Backup-Profil erhalten, das fest auf die alte Version eingestellt ist, siehe [OBS aktualisieren und zurückwechseln](profiles.md#obs-aktualisieren-und-zuruckwechseln).

Vorabversionen (Beta, Release Candidate) werden nur angeboten, wenn sie unter **Einstellungen** (oben rechts) aktiviert sind.

## Versionen entfernen

**Versionen bereinigen** oben rechts listet die installierten Versionen mit dem Datum der letzten Nutzung und dem belegten Speicherplatz. Zu entfernende Versionen auswählen und zweimal bestätigen; das Löschen ist endgültig. Sind Startprofile fest auf eine der gewählten Versionen eingestellt, nennt die Rückfrage sie; beim Start eines solchen Profils wird seine Version wieder heruntergeladen. Profile, Szenensammlungen und Assets bleiben unberührt; entfernte Versionen lassen sich später erneut herunterladen.

## Wie Versionen getrennt werden

=== "Windows"

    Jede Version ist das offizielle ZIP-Archiv, in einen eigenen Ordner entpackt und im Portable-Modus von OBS gestartet. Der eingebaute Updater von OBS ist für diese Kopien abgeschaltet; eine Version ändert sich also nie unbemerkt.

=== "Linux"

    Die Liste der Versionen kommt wie unter Windows aus den GitHub-Releases des OBS-Projekts. Flathub vermerkt nicht, welche OBS-Version ein älterer Build enthält; StudioLauncher ordnet die Flathub-Builds deshalb über ihr Veröffentlichungsdatum den Versionen zu. Versionen ohne Flathub-Build erscheinen ausgegraut mit *(Flatpak-Fehler)* und sind nicht wählbar; Flathub hält nur einen begrenzten Verlauf vor. Beim Installieren landet der Build in einer eigenen, privaten Flatpak-Installation; anschließend prüft StudioLauncher mit `flatpak info` die tatsächliche Version und probiert bei Abweichung den nächsten passenden Build. Jede Version bringt ihre eigene Flatpak-Laufzeitumgebung mit und belegt dadurch mehrere hundert Megabyte.
