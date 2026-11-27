# Sicherheit

Diese Seite beschreibt, was StudioLauncher schützt, auf welche Weise und wo die Grenzen liegen. Sicherheitslücken bitte vertraulich melden, wie in [SECURITY.md](https://github.com/StudioLauncher/StudioLauncher/blob/main/SECURITY.md) beschrieben.

## Verschlüsselte Exporte

### Ziel

Ein exportiertes Profil kann Stream-Schlüssel und Zugangstoken enthalten. Die Datei wird oft über unsichere Wege transportiert (USB-Stick, E-Mail, Cloud-Speicher) und auf fremden Computern abgelegt. Zum Öffnen sollen **die Datei und ein Schlüssel, der an anderer Stelle liegt** – typischerweise auf dem Handy des Besitzers – nötig sein, und niemand sonst, auch nicht das StudioLauncher-Projekt, soll den Schlüssel rekonstruieren können.

### Umsetzung

- Beim Export erzeugt StudioLauncher **120 Zufallsbits** mit dem kryptografischen Zufallsgenerator des Betriebssystems.
- Die Bits werden mit dem base32-Alphabet nach RFC 4648 in 24 Zeichen kodiert. Vier Prüfzeichen (20 Bit aus SHA-256 über eine Kennung und den Schlüssel) werden angehängt, damit Tippfehler vor dem Entschlüsseln auffallen. Angezeigt wird der Schlüssel in sieben Vierergruppen, z. B. `K7QF-2MXA-…`.
- Der Schlüssel wird einmalig als Text und als QR-Code angezeigt. Der QR-Code enthält Klartext („StudioLauncher“, den Dateinamen und den Schlüssel), sodass jede Kamera-App ihn lesen und kopieren kann – ohne spezielle App. StudioLauncher schreibt den Schlüssel weder auf die Festplatte noch ins Protokoll.
- Das Archiv wird mit [age](https://age-encryption.org) verschlüsselt, mit einem scrypt-Empfänger und den 24 Schlüsselzeichen als Passphrase. age verschlüsselt authentifiziert (ChaCha20-Poly1305 in 64-KiB-Blöcken); veränderte Dateien werden abgelehnt.
- Der scrypt-Arbeitsfaktor beträgt 2<sup>15</sup>. Ein 120-Bit-Zufallsschlüssel wird nicht durch Key-Stretching geschützt – eine vollständige Suche ist ohnehin aussichtslos –, deshalb bleibt die Entschlüsselung auch auf langsamen Gastrechnern schnell.

### Warum keine TOTP-Authenticator-App?

Authenticator-Apps erzeugen sechsstellige Codes aus einem Geheimnis, das das Handy nie verlässt. Um einen solchen Code zu prüfen, braucht die prüfende Seite dasselbe Geheimnis; ohne Server müsste es in der Datei selbst liegen, und ein sechsstelliger Code allein hat nur 20 Bit und lässt sich offline in Sekunden erraten. Ein TOTP-Code kann daher nicht als Schlüssel für eine Offline-Datei dienen. Ein Schlüssel mit hoher Entropie, der per QR-Code auf dem Handy gespeichert wird, erreicht das gewünschte Prinzip „Datei plus Handy“ ohne diese Schwächen.

### Unverschlüsselte Exporte

Unverschlüsselte Exporte sind gewöhnliche ZIP-Dateien. StudioLauncher verlangt eine ausdrückliche Bestätigung und weist darauf hin, dass Stream-Schlüssel und Passwörter lesbar werden.

## Downloads

| Download | Integritätsprüfung |
|---|---|
| OBS für Windows | HTTPS von GitHub; SHA-256 aus der Asset-Prüfsumme des GitHub-Releases bzw. bei älteren Releases aus der Prüfsummenliste der offiziellen Release-Notes |
| OBS für Linux | Flatpak prüft die signierten OSTree-Commits von Flathub |
| Plugins (ZIP) | Nur HTTPS; SHA-256 aus dem Katalog ist Pflicht. Der Katalog-Generator lädt jedes Artefakt einmal, hält die Prüfsumme fest und prüft die Struktur |
| Plugins (Flatpak) | Prüfung durch Flatpak |
| Plugin-Katalog | HTTPS von GitHub Pages; Änderungen erreichen Nutzer nur über geprüfte Pull-Requests |

Archive werden mit Schutz gegen Pfad-Ausbrüche („Zip Slip“) und mit Größenbegrenzungen entpackt; symbolische Links in Archiven werden ignoriert.

## Bereinigung im Gastmodus

Beim Entfernen eines Gastbereichs werden die OBS-Einstellungen des Gastes (einschließlich Stream-Schlüsseln), Szenensammlungen, Assets sowie die privaten Daten- und Cache-Ordner gelöscht, die OBS während der Sitzung genutzt hat. Unter Linux wird zusätzlich `~/.var/app/com.obsproject.Studio` entfernt, wenn die Gastsitzung den Ordner angelegt hat.

Grenzen: StudioLauncher kann keine Daten entfernen, die außerhalb seiner Kontrolle geschrieben wurden, etwa Dateien, die ein Gast an anderer Stelle gespeichert hat (Aufnahmen in einem in OBS gewählten Ordner), separat installierte Treiber oder Systemkomponenten, Browser-Sitzungen aus OBS-Docks oder Daten, die sich forensisch vom Datenträger wiederherstellen lassen. Gelöscht wird mit den regulären Dateisystemfunktionen.

## Prozess-Isolation

StudioLauncher startet OBS mit den Rechten des aktuellen Benutzers. Es werden keine Administratorrechte benötigt und keine Systemeinstellungen verändert. Ein Datenverzeichnis kann nur von einer Instanz gleichzeitig genutzt werden (Dateisperre des Betriebssystems).
