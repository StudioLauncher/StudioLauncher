# Plugins

Der Abschnitt **Plugins** eines Startprofils listet die Plugins aus dem [Plugin-Katalog](../reference/catalog.md), die für die aktuelle Plattform verfügbar sind. Angehakte Plugins werden beim Start des Profils geladen, alle anderen nicht. Die Auswahl orientiert sich an den Plugins, die auf Flathub als Erweiterung des OBS-Flatpaks angeboten werden; Plugins, die es nur für Linux gibt, erscheinen unter Windows nicht.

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

Unter Linux stellt Flathub je Erweiterung einen aktuellen Stand bereit; dort entfällt die Versionsauswahl.

## Plugins auf diesem PC (Windows)

Manche Hersteller installieren ihr OBS-Plugin mit ihrer eigenen Software, zum Beispiel die **Elgato-Stream-Deck-Software** nach `C:\ProgramData\obs-studio\plugins`. OBS liest diesen Ordner im portablen Modus nicht; StudioLauncher erkennt solche Plugins deshalb selbst und zeigt sie unter **Plugins auf diesem PC**. Sie sind in jedem Startprofil eingeschaltet und lassen sich je Profil abwählen. Damit funktioniert ein Stream Deck ohne weitere Einrichtung, sobald die Stream-Deck-Software installiert ist.

## Linux

Unter Linux sind Plugins [Flathub-Erweiterungen](https://flathub.org/apps/search?q=com.obsproject.Studio.Plugin) des OBS-Flatpaks und werden über Flatpak installiert. Die Aktivierung je Profil nutzt die Plugin-Verwaltung von OBS 32 und neuer; ältere OBS-Versionen laden alle installierten Erweiterungen. Für Stream Decks gibt es die Erweiterung **Stream Deck (Linux)**.

## Katalogquellen

Der Plugin-Katalog ist in StudioLauncher eingebaut. Ist **Einstellungen → Neuere Pluginlisten vom StudioLauncher-Projekt laden** eingeschaltet (Standard), lädt StudioLauncher beim Start die aktuelle Liste aus dem Projekt auf GitHub und verwendet sie, wenn sie neuer ist als die eingebaute. Ist GitHub nicht erreichbar, gilt ohne Meldung die eingebaute Liste; StudioLauncher hängt von keinem Projektserver ab.

Weitere Kataloge, etwa ein eigener einer Organisation, lassen sich unter **Einstellungen** (oben rechts) hinzufügen; sie werden beim Start und mit **Katalog aktualisieren** geladen. Kataloge müssen HTTPS verwenden und für jeden Download eine Prüfsumme angeben.

Ein Plugin für den eingebauten Katalog lässt sich über eine [Katalog-Anfrage](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml) vorschlagen.

## Plugins mit Zusatzsoftware

Manche Plugins benötigen Software ihres Herstellers, DistroAV etwa die NDI-Laufzeit. Diese muss separat installiert werden; die Plugin-Beschreibung im Katalog weist darauf hin.
