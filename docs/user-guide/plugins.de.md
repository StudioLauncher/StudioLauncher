# Plugins

Der Abschnitt **Plugins** eines Startprofils listet die Plugins aus dem [Plugin-Katalog](../reference/catalog.md) (englisch), die für die aktuelle Plattform verfügbar sind. Angehakte Plugins werden beim Start des Profils geladen, alle anderen nicht. Die Auswahl orientiert sich an den Plugins, die auf Flathub als Erweiterung des OBS-Flatpaks angeboten werden; Plugins, die es nur für Linux gibt, erscheinen unter Windows nicht.

## Kompakte und vollständige Liste

Standardmäßig zeigt der Abschnitt nur die Plugins, die im Startprofil aktiv sind, je eine Zeile mit Name und Version (zum Beispiel *Audio Monitor 0.10.1*). Ein Klick auf eine Zeile oder auf **Alle Plugins anzeigen** neben der Überschrift öffnet die vollständige Liste mit allen verfügbaren Plugins, Beschreibungen und Versionsauswahl; beim Klick auf eine Zeile springt die Ansicht zu diesem Plugin. **Nur aktive Plugins anzeigen** kehrt zur kompakten Liste zurück.

In der vollständigen Liste öffnet das Link-Symbol hinter Name und Autor eines Plugins dessen Projektseite im Standardbrowser des Systems, meist das Quellcode-Repository oder den Thread im OBS-Forum. Dort veröffentlichen die Autoren ihre Änderungsprotokolle und nehmen Fehlermeldungen entgegen.

## Installation

Plugins werden beim ersten Start eines Profils heruntergeladen, das sie nutzt, und danach im Datenordner vorgehalten. Vor jedem Start

1. wählt StudioLauncher die Plugin-Version (siehe unten),
2. lädt sie bei Bedarf herunter und prüft ihre SHA-256-Prüfsumme gegen den Katalog,
3. ordnet die Dateien so an, wie diese OBS-Version es erwartet (OBS hat die Plugin-Struktur mit Version 33 geändert), und
4. verweist OBS nur für diese Sitzung auf diese Anordnung.

Die OBS-Installation selbst wird nie verändert.

## Plugin-Versionen

Der Katalog verzeichnet für jede Plugin-Version, mit welchen OBS-Versionen sie funktioniert. Unter einem angehakten Plugin zeigt die Auswahl **Version**:

| Eintrag | Bedeutung |
|---|---|
| **Automatisch (x.y.z)** | die neueste Version, die der Katalog für die unten gewählte OBS-Version freigibt |
| eine Versionsnummer | genau diese Version, im Startprofil gespeichert |
| Versionsnummer mit „nicht für OBS … freigegeben“ | diese Version ist für die gewählte OBS-Version nicht verzeichnet; sie wird trotzdem geladen, StudioLauncher zeigt beim Start einen Hinweis |

Die Auswahl gilt je Startprofil und bleibt beim Wechsel der OBS-Version erhalten. Gibt es für die gewählte OBS-Version keine freigegebene Version und ist keine gewählt, wird das Plugin übersprungen und ein Hinweis nennt den Grund.

### Linux: Flathub-Erweiterungen

Unter Linux sind Plugins Flathub-Erweiterungen. Flathub liefert von einer Erweiterung direkt nur den neuesten Build, bewahrt die früheren aber auf. Der Plugin-Katalog verzeichnet, welcher Flathub-Build welche Plugin-Version enthält; die Versionsauswahl funktioniert daher wie unter Windows:

| Eintrag | Bedeutung |
|---|---|
| **Automatisch (x.y.z)** | die neueste Version, die der Katalog mit Flathub-Build für die gewählte OBS-Version verzeichnet; jeder Start stellt die Erweiterung auf diesen Build um |
| **Automatisch (installierte Version behalten)** | der Katalog verzeichnet für die gewählte OBS-Version keinen Build; der bisher installierte bleibt und wird nicht aktualisiert |
| eine Versionsnummer | genau dieser Build, im Startprofil gespeichert |
| Versionsnummer mit „kein Flathub-Build bekannt“ | die Version wurde auf einem anderen Computer oder mit einem älteren Katalog gewählt; bis ihr Build bekannt ist, wird der neueste geladen |

Zusätzlich zum Katalog merkt sich StudioLauncher jeden Build, den er installiert (`obs/flatpak/extensions.json` im Datenordner); Versionen, die auf diesem Computer liefen, bleiben also ebenfalls wählbar. Ohne Netzwerk bleibt der installierte Build, und ein Hinweis sagt das. Jede OBS-Version hat ihre eigene Flatpak-Installation, die Builds verschiedener OBS-Versionen beeinflussen sich also nicht.

Flathub veröffentlicht neue Plugin-Versionen manchmal später als die GitHub-Seite des Plugins. Die Plugin-Liste zeigt die Version, die auf Flathub liegt; Plugins mit eigener Update-Prüfung melden unter Umständen trotzdem die GitHub-Version.

## Plugins auf diesem PC (Windows)

Manche Hersteller installieren ihr OBS-Plugin mit ihrer eigenen Software, zum Beispiel die **Elgato-Stream-Deck-Software** nach `C:\ProgramData\obs-studio\plugins`. OBS liest diesen Ordner im portablen Modus nicht; StudioLauncher erkennt solche Plugins deshalb selbst und zeigt sie unter **Plugins auf diesem PC**. Sie sind in jedem Startprofil eingeschaltet und lassen sich je Profil abwählen. Damit funktioniert ein Stream Deck ohne weitere Einrichtung, sobald die Stream-Deck-Software installiert ist.

## Eigene Plugins

Plugins, die nicht im Katalog stehen, lassen sich als **eigene Plugins** verwenden. Am Ende der Plugin-Liste eines Startprofils öffnet **Eigene Plugins verwalten …** die Übersicht:

1. **Neues eigenes Plugin …** fragt nach einem Namen und legt einen Ordner an (`custom-plugins/<name>/files` im Datenordner). Das Plugin wird im aktuellen Startprofil ausgewählt und der Ordner geöffnet.
2. Die Dateien des Plugins in diesen Ordner legen, zum Beispiel den Inhalt des ZIP-Archivs von der Website des Plugins, oder **ZIP entpacken …** verwenden. Die übliche Ordnerstruktur der Plugins (`obs-plugins/64bit`, `<plugin>/bin/64bit`, `<plugin>/<plugin>.dll` …) wird erkannt; StudioLauncher findet die Plugin-Datei selbst anhand der Funktion, die jedes OBS-Plugin bereitstellt.
3. Software, die das Plugin zusätzlich benötigt (Treiber, Laufzeitbibliotheken), selbst nach Anleitung des Herstellers installieren.

Eigene Plugins werden in jedem Startprofil einzeln an- oder abgehakt. Weil StudioLauncher nicht prüfen kann, mit welchen OBS-Versionen ein eigenes Plugin funktioniert, lädt es das Plugin mit jeder Version und liest nach dem Beenden von OBS dessen Protokoll: Hat OBS das Plugin geladen, steht unter dem Plugin „Von OBS 31.1.2 geladen“, sonst ein Hinweis. Beim Wechsel auf eine andere OBS-Version zeigt die Liste, ob das Plugin mit dieser Version schon lief („Mit OBS 32.0.2 noch nicht verwendet; zuletzt von OBS 31.1.2 geladen“). Eigene Plugins wandern so ohne weiteres Zutun von Version zu Version mit; die Entscheidung, ein Plugin abzuwählen, bleibt beim Nutzer.

Unter Linux müssen eigene Plugins für OBS von Flathub gebaut sein; Plugins für ein über die Paketverwaltung installiertes OBS laufen dort meist nicht.

Eigene Plugins sind Teil der [Vollsicherung](import-export.md#vollsicherung-pc-umzug).

## StudioLauncher in OBS

StudioLauncher lädt in jede OBS-Sitzung ein kleines eigenes Modul. Es fügt im OBS-Menü **Werkzeuge** den Eintrag **StudioLauncher: Assets-Ordner öffnen** hinzu, der den Assets-Ordner des gestarteten Startprofils öffnet – so lassen sich Medien während der Arbeit in OBS dort ablegen, auch wenn StudioLauncher im Hintergrund wartet. Der Eintrag lässt sich unter **Einstellungen** abschalten.

Der Eintrag steht im Menü „Werkzeuge“, weil OBS seine Programmierschnittstelle für Plugins dort Menüeinträge vorsieht. Ein eigener Menüpunkt in der Menüleiste ginge nur über Qt und bräuchte für jede OBS-Generation einen eigenen Build.

## Linux

Unter Linux sind Plugins [Flathub-Erweiterungen](https://flathub.org/apps/search?q=com.obsproject.Studio.Plugin) des OBS-Flatpaks und werden über Flatpak installiert. Die Aktivierung je Profil nutzt die Plugin-Verwaltung von OBS 32 und neuer; ältere OBS-Versionen laden alle installierten Erweiterungen. Für Stream Decks gibt es die Erweiterung **Stream Deck (Linux)**.

## Katalogquellen

Der Plugin-Katalog ist in StudioLauncher eingebaut. Ist **Einstellungen → Neuere Pluginlisten vom StudioLauncher-Projekt laden** eingeschaltet (Standard), lädt StudioLauncher beim Start die aktuelle Liste aus dem Projekt auf GitHub und verwendet sie, wenn sie neuer ist als die eingebaute. Ist GitHub nicht erreichbar, gilt ohne Meldung die eingebaute Liste; StudioLauncher hängt von keinem Projektserver ab.

Weitere Kataloge, etwa ein eigener einer Organisation, lassen sich unter **Einstellungen** (oben rechts) hinzufügen; sie werden beim Start und mit **Katalog aktualisieren** geladen. Kataloge müssen HTTPS verwenden und für jeden Download eine Prüfsumme angeben.

Ein Plugin für den eingebauten Katalog lässt sich über eine [Katalog-Anfrage](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml) vorschlagen.

## Plugins für nur ein System

Manche Plugins gibt es nur für ein Betriebssystem, SE.Live zum Beispiel nur für Windows. Wird ein Startprofil, das ein solches Plugin nutzt, auf einem anderen System geöffnet – nach einem Import oder mit einer portablen Einrichtung auf einem USB-Stick –, bleibt das Plugin im Profil ausgewählt:

- die kompakte Liste zeigt es als *SE.Live (nur Windows)*, die vollständige Liste mit einem Hinweis,
- ein Hinweis beim Start meldet, dass es auf diesem System nicht geladen wird,
- auf dem System, für das es gedacht ist, wird es wie gewohnt geladen.

Wird das Häkchen entfernt, verschwindet es auf allen Systemen aus dem Profil.

## Plugins aus Installationsprogrammen (SE.Live)

Einige Plugins erscheinen nur als Windows-Installationsprogramm, zum Beispiel [SE.Live](https://github.com/StreamElements/obs-streamelements-core) von StreamElements: Aktivitäten-Feed, Chat, Media Requests, Overlays und Alerts als Docks in OBS sowie Streamen auf mehrere Plattformen gleichzeitig (StreamElements-Konto erforderlich). StudioLauncher führt ein solches Installationsprogramm nie aus. Es lädt die offizielle Datei aus den GitHub-Releases des Herstellers, prüft ihre SHA-256-Prüfsumme und entnimmt nur die Dateien, die das Installationsprogramm in den OBS-Ordner legen würde (Plugin, Absturzmelder, Daten und Übersetzungen). Weggelassen werden Debug-Symbole, das Deinstallationsprogramm und alles, was das Installationsprogramm am System ändern würde (Systemordner, Registry-Einträge, eine eigene OBS-Installation).

- SE.Live braucht OBS 32.2.0 oder neuer; für ältere OBS-Versionen wird es nicht angeboten.
- Die Visual-C++-Laufzeit, die das Installationsprogramm in den Windows-Ordner kopieren würde, prüft StudioLauncher vor jedem Start (siehe [Fehlerbehebung](troubleshooting.md#obs-startet-nicht-windows)).
- SE.Live sucht selbst nach Updates und bietet unter Umständen an, eines zu installieren; eine Startoption zum Abschalten gibt es nicht (nur einen computerweiten Registry-Eintrag von StreamElements, den StudioLauncher nicht verändert). Dieses Update würde in eine normale OBS-Installation auf dem Computer installiert, nicht in StudioLauncher. Stattdessen **Skip version** wählen; neue Versionen erscheinen in StudioLauncher, sobald der Katalog sie aufführt (**Katalog aktualisieren** lädt die aktuelle Liste).
- StreamElements empfiehlt, OBS mit Administratorrechten zu starten; unter Windows ist das die Voreinstellung (**Einstellungen**).

## Ältere Plugin-Versionen

Heruntergeladene Plugin-Versionen bleiben im Datenordner (`plugins/`), bis der Datenordner gelöscht wird; StudioLauncher entfernt keine von sich aus. Der Katalog führt die neuesten Versionen eines Plugins; eine Version, die aus der Liste fällt, funktioniert weiter:

- eine im Startprofil gewählte Version wird als *nicht mehr gelistet* angezeigt und trotzdem geladen,
- bei **Automatisch** wird die neueste gelistete Version verwendet; lässt sie sich nicht laden, wird eine installierte passende Version genommen.

Vollsicherungen mit **OBS-Versionen und Plugins einschließen** (Windows) enthalten auch die Plugin-Versionen (siehe [Import und Export](import-export.md)). So lässt sich eine funktionierende Kombination aus OBS- und Plugin-Versionen auch dann auf einem anderen Computer wiederherstellen, wenn der Hersteller den Download nicht mehr anbietet.

## Plugins mit Zusatzsoftware

Manche Plugins benötigen Software ihres Herstellers, DistroAV etwa die NDI-Laufzeit. Diese muss separat installiert werden; die Plugin-Beschreibung im Katalog weist darauf hin.
