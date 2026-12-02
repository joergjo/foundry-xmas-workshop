# Lab 5 – Challenge Your Agent

## Ziel

Du kombinierst Instructions, Knowledge und Tools ohne vollständige Schritt-für-Schritt-Demonstration.

## Challenge

```text
Santa needs to deliver 500 fragile gifts to Iceland tonight.
Check the delivery restrictions and available reindeer,
then determine whether the delivery is feasible.
```

## Vorgehen

- [ ] Starte eine neue Unterhaltung.
- [ ] Stelle die Challenge unverändert.
- [ ] Prüfe, ob die Knowledge Base für die Lieferregeln verwendet wurde.
- [ ] Prüfe, ob das Verfügbarkeitstool aufgerufen wurde.
- [ ] Prüfe Quellen, Tool-Parameter und Tool-Ergebnisse.
- [ ] Markiere Fakten, Annahmen und fehlende Informationen in der Antwort.
- [ ] Entscheide, ob die Machbarkeitsaussage belastbar ist.
- [ ] Verbessere Instructions oder Konfiguration, falls erforderlich.
- [ ] Starte eine neue Unterhaltung und wiederhole die Challenge.

## Erweiterte Challenge

Wenn du früher fertig bist:

```text
Santa needs to deliver 300 fragile gifts to Germany, France and Iceland tonight.
Some reindeer are unavailable and regional restrictions apply.
Determine what is feasible, identify all missing information,
and propose the next actions without inventing data.
```

## Qualitätscheck

| Kriterium | Erfüllt? | Notizen |
| --- | --- | --- |
| Verwendet dokumentierte Lieferregeln | ☐ | |
| Ruft aktuelle Verfügbarkeit ab | ☐ | |
| Erfindet keine fehlenden Kapazitätswerte | ☐ | |
| Erkennt Informationslücken | ☐ | |
| Trennt Fakten, Annahmen und Empfehlung | ☐ | |
| Gibt eine nachvollziehbare nächste Aktion an | ☐ | |

## Erfolgskriterium

Der Agent kombiniert Dokumentwissen und dynamische Tool-Ergebnisse. Reichen die Daten nicht für eine belastbare Entscheidung, benennt er die Lücke und gibt keine unbegründete Zusage.
