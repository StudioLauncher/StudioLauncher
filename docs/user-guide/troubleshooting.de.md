# Fehlerbehebung

Die Protokolldatei (**Hilfe → Protokolldatei öffnen**, oben rechts) verzeichnet jeden Download, jede Installation und jeden Start. Die beiden vorherigen Protokolle bleiben als `.1` und `.2` erhalten. Stream-Schlüssel aus OBS-Protokollen oder -Einstellungen nie veröffentlichen.

## Das Launcher-Fenster erscheint nicht

StudioLauncher zeichnet sein Fenster mit OpenGL 2.1 oder neuer. Virtuelle Maschinen ohne 3D-Beschleunigung bieten unter Windows oft nur Direct3D (Microsoft-Basisanzeigetreiber) und kein brauchbares OpenGL.

**Windows:** StudioLauncher bringt dafür eine Software-Darstellung mit (Mesa *llvmpipe*). Schlägt das Öffnen des Fensters fehl, entpackt der Launcher sie einmalig in den Datenordner (`softgl\`, etwa 60 MB) und startet sich daraus neu; der erste Start dauert dadurch einige Sekunden länger. Weitere Starts verwenden die Software-Darstellung sofort. Unter **Einstellungen → Fensterdarstellung** lässt sich das Verhalten festlegen:

| Einstellung | Wirkung |
|---|---|
| Automatisch | Grafiktreiber verwenden; fehlt OpenGL, dauerhaft zur Software-Darstellung wechseln |
| Immer Software-Darstellung | Software-Darstellung bei jedem Start |
| Immer Grafiktreiber (OpenGL) | Keine Software-Darstellung; ohne OpenGL erscheint ein Hinweisfenster |

Die Software-Darstellung betrifft nur das Launcher-Fenster. OBS Studio rendert weiterhin mit Direct3D 11 und erhält die Einstellungen nicht.

**Linux:** Alle gängigen Distributionen bringen Mesa mit, das ohne Grafikkarte automatisch auf llvmpipe ausweicht. Fehlt OpenGL dennoch, zeigt StudioLauncher ein Hinweisfenster mit der Ursache. In VMs hilft die 3D-Beschleunigung:

- **VirtualBox:** *Ändern → Anzeige*: Grafikcontroller *VBoxSVGA*, *3D-Beschleunigung aktivieren*, Gasterweiterungen installieren.
- **VMware:** *Einstellungen → Anzeige*: *3D-Grafik beschleunigen* aktivieren, VMware Tools installieren.

OBS Studio selbst benötigt Direct3D 11 und läuft in VMs ohne Grafikkarte langsam; die VM eignet sich zum Testen des Launchers, nicht für den Produktivbetrieb.

## OBS startet nicht (Windows)

- **`VCRUNTIME140.dll` oder `MSVCP140.dll` fehlt, oder OBS schließt sich direkt nach dem Start:** OBS braucht das *Microsoft Visual C++ Redistributable (x64)* ab Version 14.40. StudioLauncher prüft vor jedem Start, ob es vorhanden ist, und bietet an, es bei Microsoft herunterzuladen und zu installieren (Windows fragt nach Administratorrechten). Schlägt das fehl, es manuell von <https://aka.ms/vc14/vc_redist.x64.exe> installieren. **Trotzdem starten** überspringt die Prüfung, bis StudioLauncher geschlossen wird.
- **Meldung „OBS … is damaged or incomplete“:** Möglicherweise hat ein Virenscanner Dateien entfernt. Version entfernen (**Versionen bereinigen**, oben rechts) und neu installieren.
- **Ordner `config.backup-…` in einem Versionsordner:** Diese Version wurde direkt, ohne Launcher, gestartet. StudioLauncher hat die dabei entstandene Konfiguration beiseitegelegt statt sie zu löschen.

## OBS ruckelt, wenn die Grafikkarte ausgelastet ist (Windows)

OBS erhöht seinen Vorrang auf der Grafikkarte nur, wenn es mit Administratorrechten läuft. Ohne sie ruckelt die Ausgabe von OBS, sobald ein Spiel oder ein anderes Programm die Grafikkarte stark auslastet. StudioLauncher startet OBS deshalb standardmäßig mit Administratorrechten (**Einstellungen → OBS mit Administratorrechten starten**). Windows fragt bei jedem Start nach einer Bestätigung (Benutzerkontensteuerung); StudioLauncher selbst läuft weiter ohne Administratorrechte.

- **Anfrage abgelehnt:** OBS startet ohne Administratorrechte, ein Hinweis weist darauf hin.
- **Ziehen aus dem Explorer funktioniert nicht:** Windows verhindert Drag & Drop aus Programmen ohne Administratorrechte in Programme mit Administratorrechten. Dateien stattdessen über die Eigenschaften der Quelle hinzufügen oder die Einstellung abschalten.
- **Netzlaufwerksbuchstaben fehlen in OBS:** Vom Benutzer verbundene Laufwerksbuchstaben sind für Programme mit Administratorrechten nicht sichtbar. Stattdessen den Netzwerkpfad (`\\server\freigabe\…`) verwenden.

## „Virtuelle Kamera starten“ fehlt

Mit der virtuellen Kamera können Videoprogramme (Zoom, Discord, Videokonferenzen im Browser) das Bild von OBS als Kamera verwenden. **Einstellungen → Virtuelle Kamera** zeigt ihren Zustand.

- **Windows:** OBS bietet die Schaltfläche nur an, wenn die Kamera in Windows registriert ist. Das erledigt das OBS-Installationsprogramm, die von StudioLauncher genutzten Archive nicht. StudioLauncher registriert die Kamera der neuesten installierten OBS-Version einmal für alle Versionen; es kopiert sie dazu nach `StudioLauncher\VirtualCam` im Programme-Ordner, weil eine registrierte Datei nicht verschwinden darf, wenn eine OBS-Version entfernt wird. Das braucht Administratorrechte und geschieht beim nächsten Start von OBS mit Administratorrechten oder über **Jetzt einrichten** in den Einstellungen. Eine von einer normalen OBS-Installation registrierte Kamera wird so verwendet, wie sie ist. Eine Kamera, die gerade ein Videoprogramm nutzt, lässt sich nicht ersetzen; das Programm schließen und OBS erneut starten. Nach dem Einrichten OBS neu starten.
- **Linux:** OBS braucht das Kernelmodul *v4l2loopback*: das Paket `v4l2loopback` der Distribution (je nach Distribution auch `v4l2loopback-dkms` oder `akmod-v4l2loopback`). Bei aktivem Secure Boot muss das Modul signiert sein (DKMS-Pakete fragen meist nach dem Registrieren eines Schlüssels). OBS lädt das Modul beim Start der virtuellen Kamera selbst und fragt dafür nach dem Passwort; das funktioniert auch aus dem Flatpak heraus. Fehlt das Modul, zeigt StudioLauncher einmal pro Sitzung einen Hinweis; wer die Kamera nicht braucht, schaltet **Virtuelle Kamera von OBS bereitstellen** in den Einstellungen ab.

## Dialoge passen nicht auf den Bildschirm

Dialoge passen sich der Größe des Launcher-Fensters an; ist das Fenster kleiner als der Dialog, lässt sich der Inhalt scrollen. Ein größeres Fenster zeigt mehr auf einmal.

## Flatpak nicht gefunden (Linux)

Flatpak über die Paketverwaltung der Distribution installieren ([Anleitung](https://flatpak.org/setup/)) und StudioLauncher neu starten. Flathub muss nicht selbst eingerichtet werden; StudioLauncher richtet eigene, private Installationen ein.

## Es werden keine Versionen angeboten

Die Liste kommt von GitHub (Windows) bzw. Flathub (Linux). Hinter Proxy oder Firewall müssen diese Server erreichbar sein. Ohne Verbindung nutzt StudioLauncher die zuletzt bekannte Liste.

## Ein Plugin wird nicht geladen

- Den Hinweis nach dem Start beachten: Plugins ohne Version für die gewählte OBS-Version werden übersprungen.
- Plugins, die für eine neuere OBS-Version gebaut sind, lehnt OBS ab Version 32 ab.
- Unter Linux sind Plugins nur als Flathub-Erweiterungen verfügbar.

## Medien fehlen nach dem Umzug auf einen anderen Computer

Medien außerhalb des Assets-Ordners werden mit ihrem absoluten Pfad referenziert. Mit **Medien einsammeln** oder einem Export/Import wird die Szenensammlung portabel (siehe [Assets](assets.md)).

## „StudioLauncher läuft bereits“

Ein Datenordner kann nur von einer Instanz gleichzeitig genutzt werden. Das vorhandene Fenster über das Symbol im Infobereich zurückholen oder den anderen Prozess beenden.

## Neu beginnen

StudioLauncher schließen und den Datenordner löschen (siehe [Datenverzeichnis](../reference/data-directory.md)). Wichtige Profile vorher exportieren.
