# Plugins

Der Abschnitt **Plugins** eines Startprofils listet die Plugins aus dem [Plugin-Katalog](../reference/catalog.md), die für die aktuelle Plattform verfügbar sind. Angehakte Plugins werden beim Start des Profils geladen, alle anderen nicht.

## Installation

Plugins werden beim ersten Start eines Profils heruntergeladen, das sie nutzt, und danach im Datenordner vorgehalten. Vor jedem Start

1. wählt StudioLauncher die neueste Plugin-Version, die die gewählte OBS-Version unterstützt,
2. lädt sie bei Bedarf herunter und prüft ihre SHA-256-Prüfsumme gegen den Katalog,
3. ordnet die Dateien so an, wie diese OBS-Version es erwartet (OBS hat die Plugin-Struktur mit Version 33 geändert), und
4. verweist OBS nur für diese Sitzung auf diese Anordnung.

Die OBS-Installation selbst wird nie verändert. Hat ein Plugin keine Version für die gewählte OBS-Version, wird es übersprungen und ein Hinweis nennt den Grund.

## Linux

Unter Linux sind Plugins [Flathub-Erweiterungen](https://flathub.org/apps/search?q=com.obsproject.Studio.Plugin) des OBS-Flatpaks und werden über Flatpak installiert. Verfügbar sind nur Plugins, die als solche Erweiterung veröffentlicht sind. Die Aktivierung je Profil nutzt die Plugin-Verwaltung von OBS 32 und neuer; ältere OBS-Versionen laden alle installierten Erweiterungen.

## Katalogquellen

Der Plugin-Katalog ist in StudioLauncher eingebaut; neue Einträge kommen mit neuen StudioLauncher-Versionen. StudioLauncher ist von keinem Projektserver abhängig: Führt kein Katalog ein Plugin für die Plattform, werden einfach keine Plugins angeboten. Weitere Kataloge, etwa ein eigener einer Organisation, lassen sich unter **Einstellungen** (oben rechts) hinzufügen; sie werden beim Start und mit **Katalog aktualisieren** geladen. Kataloge müssen HTTPS verwenden und für jeden Download eine Prüfsumme angeben.

Ein Plugin für den eingebauten Katalog lässt sich über eine [Katalog-Anfrage](https://github.com/StudioLauncher/StudioLauncher/issues/new?template=plugin_request.yml) vorschlagen.

## Plugins mit Zusatzsoftware

Manche Plugins benötigen Software ihres Herstellers, DistroAV etwa die NDI-Laufzeit. Diese muss separat installiert werden; die Plugin-Beschreibung im Katalog weist darauf hin.
