# OBS-Versionen

StudioLauncher installiert OBS-Versionen in seinen eigenen Datenordner. Die installierten Versionen beeinflussen weder sich gegenseitig noch eine anderweitig installierte OBS-Version.

## Version wählen

Die Auswahlliste neben **OBS starten** zeigt

- installierte Versionen und
- neuere, herunterladbare Versionen (gekennzeichnet mit *herunterladen*).

Wird eine noch nicht installierte Version gewählt, bietet StudioLauncher den Download an. Die Auswahl wird gespeichert.

Das Link-Symbol vor der Liste öffnet die Release-Seite der gewählten Version auf GitHub im Standardbrowser des Systems. Sie enthält das Änderungsprotokoll des OBS-Projekts; bei [eigenen Builds](../reference/custom-builds.md) (englisch) öffnet es die Releases ihres Repositorys.

## Updates

StudioLauncher sucht beim Start und höchstens alle sechs Stunden nach neuen OBS-Versionen (**Nach Updates suchen** oben rechts prüft sofort). Gibt es eine Version, die neuer ist als alle installierten, erscheint ein Hinweis:

- **Jetzt aktualisieren** lädt die neue Version herunter und wählt sie aus. Alle Startprofile, die nicht fest auf eine Version eingestellt sind, wechseln auf sie (*Letzter Start* zeigt die neue Version).
- **Später** blendet den Hinweis aus, bis die nächste Version erscheint.

Ältere Versionen bleiben installiert; ein Zurückwechseln ist jederzeit möglich. Nach einem Update ist die neue Version vorausgewählt, solange keine andere gewählt wird. Beim ersten Start eines Startprofils mit der neuen Version bleiben die bisherigen Einstellungen als Backup-Profil erhalten, das fest auf die alte Version eingestellt ist, siehe [OBS aktualisieren und zurückwechseln](profiles.md#obs-aktualisieren-und-zuruckwechseln).

Vorabversionen (Beta, Release Candidate) werden nur angeboten, wenn sie unter **Einstellungen** (oben rechts) aktiviert sind.

## Eigene Builds

Fortgeschrittene können unter **Einstellungen → Für Fortgeschrittene: weitere OBS-Quellen** GitHub-Repositorys eintragen, die eigene OBS-Builds veröffentlichen, eines pro Zeile (`Besitzer/Name` oder die GitHub-Adresse). Ihre Versionen erscheinen in den Versionslisten mit dem Repository in Klammern, zum Beispiel *33.0.3 (someone/obs-studio)*, und werden neben dem offiziellen Build derselben Version installiert. Plugins werden wie für die OBS-Version gewählt, auf der der Build beruht; Update-Hinweise beziehen sich nur auf offizielle Versionen. Nur Builds eintragen, denen Sie vertrauen.

Ein Repository muss dafür auf GitHub öffentlich sein und Releases veröffentlichen, deren Tag die OBS-Version ist (`33.0.3` oder `v33.0.3`), mit

- **Windows:** einem ZIP-Archiv im portablen OBS-Aufbau (`bin/64bit/obs64.exe`), benannt wie die offiziellen Archive (`OBS-Studio-33.0.3-Windows-x64.zip`) oder mit `windows` und `x64` im Namen,
- **Linux:** einem Flatpak-Bundle (`*.flatpak`) der Anwendung `com.obsproject.Studio`,
- einer SHA-256-Prüfsumme, die GitHub für neu hochgeladene Dateien automatisch erstellt.

Alle Einzelheiten stehen in der Referenz [Eigene OBS-Builds](../reference/custom-builds.md) (englisch).

## Versionen entfernen

**Versionen bereinigen** oben rechts listet die installierten Versionen mit dem Datum der letzten Nutzung und dem belegten Speicherplatz. Zu entfernende Versionen auswählen und zweimal bestätigen; das Löschen ist endgültig. Sind Startprofile fest auf eine der gewählten Versionen eingestellt, nennt die Rückfrage sie; beim Start eines solchen Profils wird seine Version wieder heruntergeladen. Profile, Szenensammlungen und Assets bleiben unberührt; entfernte Versionen lassen sich später erneut herunterladen.

## Wie Versionen getrennt werden

=== "Windows"

    Jede Version ist das offizielle ZIP-Archiv, in einen eigenen Ordner entpackt und im Portable-Modus von OBS gestartet. Der eingebaute Updater von OBS ist für diese Kopien abgeschaltet; eine Version ändert sich also nie unbemerkt.

=== "Linux"

    Die Liste der Versionen kommt wie unter Windows aus den GitHub-Releases des OBS-Projekts. Flathub vermerkt nicht, welche OBS-Version ein älterer Build enthält; StudioLauncher ordnet die Flathub-Builds deshalb über ihr Veröffentlichungsdatum den Versionen zu. Versionen ohne Flathub-Build erscheinen ausgegraut mit *(Flatpak-Fehler)* und sind nicht wählbar; Flathub hält nur einen begrenzten Verlauf vor. Beim Installieren landet der Build in einer eigenen, privaten Flatpak-Installation; anschließend prüft StudioLauncher mit `flatpak info` die tatsächliche Version und probiert bei Abweichung den nächsten passenden Build. Jede Version bringt ihre eigene Flatpak-Laufzeitumgebung mit und belegt dadurch mehrere hundert Megabyte.
