# Gastmodus

Im Gastmodus nutzt ein Besucher seine eigene OBS-Einrichtung an einem fremden Computer, zum Beispiel ein Gastredner im Studio.

## Gastsitzung beginnen

1. **Gast** anklicken.
2. **Mein Profil importieren …** wählen, um eine exportierte `.slprofile`-Datei zu laden (bei verschlüsselten Dateien mit dem Schlüssel vom Handy), oder **Mit leerem Profil beginnen**.
3. Ein Hinweisbalken zeigt den aktiven Gastmodus. Startprofile, OBS-Einstellungen und Assets des Gastes liegen in einem eigenen, temporären Bereich; die Profile des Besitzers sind weder sichtbar noch werden sie verändert.
4. OBS wie gewohnt starten.

## Gastsitzung beenden

Nach dem Schließen von OBS fragt StudioLauncher, was mit den Daten des Gastes geschehen soll:

| Auswahl | Wirkung |
|---|---|
| **Exportieren, dann entfernen** | Schreibt einen Export des aktuellen Stands (um Änderungen mitzunehmen) und löscht anschließend den Gastbereich |
| **Meine Daten entfernen** | Löscht den Gastbereich sofort |
| **Im Gastmodus weiterarbeiten** | Behält die Daten für einen weiteren OBS-Start |

**Gastmodus beenden** im Hinweisbalken bietet dieselbe Auswahl jederzeit an.

Endet eine Gastsitzung ohne Bereinigung (etwa nach einem Stromausfall), bietet StudioLauncher beim nächsten Start an, die verbliebenen Gastdaten zu entfernen.

## Was entfernt wird

Der Gastbereich enthält die OBS-Einstellungen, die Szenensammlungen, die Assets sowie die privaten Daten- und Cache-Ordner, die OBS während der Sitzung nutzt. Unter Linux wird zusätzlich `~/.var/app/com.obsproject.Studio` entfernt, falls dieser Ordner vor der Sitzung nicht existierte. Heruntergeladene Plugins und OBS-Versionen teilt sich der Gast mit dem Besitzer; sie bleiben installiert und enthalten keine persönlichen Daten. Grenzen beschreibt die Seite [Sicherheit](../security.md).
