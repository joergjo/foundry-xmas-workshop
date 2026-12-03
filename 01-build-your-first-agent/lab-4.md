# Lab 4 – Equip Your Agent with Tools

## Ausgangssituation

Der Agent kennt Lieferregeln, benötigt aber aktuelle operative Daten. Du bindest ein vorbereitetes MCP-Tool an.

## Mögliche vorbereitete Tools

| Tool | Zweck |
| --- | --- |
| `get_reindeer_availability` | Verfügbarkeit von Rentieren abrufen |
| `get_delivery_capacity` | verfügbare Transportkapazität abrufen |
| `get_weather_conditions` | fiktive Wetterbedingungen abrufen |

TODO!

> [!NOTE]
> Der MCP-Server wurde vom Veranstalter vorbereitet. Endpoint und Zugangsschlüssel erhältst du im Workshop. Du entwickelst in diesem Workshop keinen MCP-Server.

## Aufgabe 4.1 – MCP-Tool hinzufügen

- [ ] Öffne deinen Agenten.
- [ ] Klicke in der linken Seitenleiste unter **Tools** auf **Add** und dann auf **Add tools**.
- [ ] Wähle **MCP** beziehungsweise den vom Trainer gezeigten Tool-Typ.
- [ ] Wähle im Dialog **Select a tool** den Reiter **Custom**.
- [ ] Klicke auf **Model Context Protocol** und dann auf **Create**.
- [ ] Fülle den Dialog **Add Model Context Protocol tool** wie folgt aus:
  - Name: `santa-mcp`
  - Remote MCP server endpoint: Diese URL teilen wir im Workshop mit.
  - Authentication: `Key-based`
  - Credential: `santa-mcp-key` als Schlüssel. Den Wert teilen wir im Workshop mit.
- [ ] Speichere die Konfiguration.
- [ ] Starte eine neue Unterhaltung.

![Add tool](media/04-add-tool.png)

![Custom tools](media/04-mcp-server.png)

![MCP server details](media/04-mcp-details.png)

## Aufgabe 4.2 – Tool-Aufruf testen

```text
Which reindeer are available for deliveries tonight?
```

> [!NOTE]
> Die Tools liefern einen festen Datenstand für Heiligabend (24.12., 17:00 UTC). Behandle diesen Stand im Workshop als „heute Abend“.

Prüfe in der UI, soweit sichtbar:

- [ ] Wurde das richtige Tool aufgerufen?
- [ ] Sind die übergebenen Parameter plausibel?
- [ ] Entspricht die Antwort dem tatsächlichen Tool-Ergebnis?
- [ ] Kennzeichnet der Agent fehlende Werte oder Fehler?
- [ ] Falls eine Genehmigung verlangt wird: Lies den geplanten Aufruf und genehmige nur den erwarteten Zugriff.

![Approve tool call](media/04-approve-mcp-tool.png)

> [!NOTE]
> Wenn du wie oben beschrieben ein MCP-Server-Tool zu einem Agenten hinzufügst, muss jeder Tool-Aufruf genehmigt werden. Durchlaufe die Genehmigung in dieser Aufgabe mindestens einmal bewusst. Danach kannst du das ändern, indem du in der Seitenleiste auf die drei Punkte rechts neben dem Tool `santa-mcp` klickst und **Edit** auswählst. Wähle unter "Approval settings for tools in this MCP server for this agent" die Option "Always auto-approve all tools" und klicke auf **Apply**.
> ![Auto approval](media/04-auto-approve.png)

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

---

[← Übersicht](index.md) | [← Lab 3](lab-3.md) | [Weiter: Lab 5 →](lab-5.md)
