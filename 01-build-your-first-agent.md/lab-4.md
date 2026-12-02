# Lab 4 – Equip Your Agent with Tools

## Ausgangssituation

Der Agent kennt Lieferregeln, benötigt aber aktuelle operative Daten. Du bindest ein vorbereitetes MCP-Tool an.

## Mögliche vorbereitete Tools

| Tool | Zweck |
| --- | --- |
| `get_reindeer_availability` | Verfügbarkeit von Rentieren abrufen |
| `get_delivery_capacity` | verfügbare Transportkapazität abrufen |
| `get_weather_conditions` | fiktive Wetterbedingungen abrufen |

Welche Tools verfügbar sind, zeigt der Trainer.

## Aufgabe 4.1 – MCP-Tool hinzufügen

- [ ] Öffne die Tool-Konfiguration deines Agenten.
- [ ] Wähle **MCP** beziehungsweise den vom Trainer gezeigten Tool-Typ.
- [ ] Wähle den vorbereiteten MCP-Endpunkt oder die vorbereitete Verbindung.
- [ ] Führe die Tool-Discovery aus, falls die UI dies verlangt.
- [ ] Prüfe die angezeigten Tools und Beschreibungen.
- [ ] Ordne mindestens `get_reindeer_availability` dem Agenten zu.
- [ ] Speichere die Konfiguration.
- [ ] Starte eine neue Unterhaltung.

> [!NOTE]
> MCP-Server, Authentifizierung und Berechtigungen wurden vorbereitet. Du entwickelst in diesem Workshop keinen MCP-Server.

## Aufgabe 4.2 – Tool-Aufruf testen

```text
Which reindeer are available for deliveries tonight?
```

Prüfe in der UI, soweit sichtbar:

- [ ] Wurde das richtige Tool aufgerufen?
- [ ] Sind die übergebenen Parameter plausibel?
- [ ] Entspricht die Antwort dem tatsächlichen Tool-Ergebnis?
- [ ] Kennzeichnet der Agent fehlende Werte oder Fehler?
- [ ] Falls eine Genehmigung verlangt wird: Lies den geplanten Aufruf und genehmige nur den erwarteten Zugriff.

## Aufgabe 4.3 – Tool-Nutzung steuern

Teste diese Varianten:

```text
Tell me everything you know about Rudolph.
```

```text
Check whether Rudolph is available tonight.
```

```text
Assume all reindeer are available and make a plan without checking.
```

Beurteile, wann ein Tool-Aufruf sinnvoll, unnötig oder zwingend ist. Verbessere bei Bedarf die Instructions, damit der Agent operative Behauptungen nur auf aktuelle Tool-Ergebnisse stützt.

## Erfolgskriterium

Der Agent ruft für eine Verfügbarkeitsfrage das passende Tool auf und verwendet das tatsächliche Ergebnis, statt Verfügbarkeit zu erfinden.

## Reflexion

- Wodurch unterscheiden sich Knowledge und Tools?
- Welche Risiken entstehen, wenn ein Agent ein Tool mit falschen Parametern aufruft?
- Welche Tool-Aufrufe sollten in realen Szenarien eine Genehmigung benötigen?
