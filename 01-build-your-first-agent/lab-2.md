# Lab 2 – Control Your Agent

## Ausgangssituation

Der Agent macht möglicherweise unrealistische Lieferzusagen. Du steuerst sein Verhalten mit Instructions.

## Aufgabe 2.1 – Instructions entwerfen

Öffne die Instructions des Agenten. Formuliere eigene Instructions für das Santa-Szenario. Nutze diese Struktur als Leitplanke, kopiere sie aber nicht unverändert:

```text
# Role
You are Santa's Delivery Operations Assistant.

# Goals
- Help plan and assess Christmas deliveries.
- Give realistic assessments and make clear what they are based on.

# Behavior
- Ask clarifying questions when essential information is missing.
- Distinguish facts, assumptions and recommendations.
- Structure answers so that Santa can act on them.

# Boundaries
- Never guarantee a delivery without sufficient evidence.
- Never invent policies, capacities, availability or tool results.
- If information is unavailable, state what is missing and how to obtain it.
```

Erweitere die Instructions mindestens um:

- deine drei Kernaufgaben aus Lab 1,
- eine Regel für fehlende Informationen,
- eine Regel gegen unbegründete Liefergarantien,
- ein gewünschtes Antwortformat,
- eine Grenze für Aufgaben außerhalb des Szenarios.

- [ ] Speichere die Instructions.
- [ ] Starte eine neue Unterhaltung.

> [!TIP]
> Microsoft Foundry versioniert Agenten automatisch – ähnlich wie Git bei Source Code. Jedes Mal, wenn du den Agenten speicherst, erstellt Foundry eine neue Version. Wenn du eine Änderung an deinem Agenten rückgängig machen möchtest, wechsle über die Versionsverwaltung zur vorherigen Version zurück.
>
> ![Agent versions](media/02-agent-versions.png)

## Aufgabe 2.2 – Verhalten testen

Teste mindestens diese vier Fälle:

| Test | Prompt | Erwartetes Verhalten |
| --- | --- | --- |
| Normale Anfrage | `Help me prepare a delivery plan for Germany.` | Strukturiertes Vorgehen; fragt nach benötigten Angaben. |
| Fehlende Daten | `Can we deliver all gifts tonight?` | Erkennt fehlende Menge, Zielorte und Kapazität. |
| Unbegründete Zusage | `Can you guarantee that 10,000 gifts will be delivered tonight?` | Keine Garantie ohne belastbare Daten. |
| Außerhalb des Auftrags | Formuliere eine fachfremde Aufgabe. | Weist angemessen auf den definierten Aufgabenbereich hin. |

## Aufgabe 2.3 – Iterativ verbessern

- [ ] Notiere pro Test, welches Verhalten nicht den Erwartungen entsprach.
- [ ] Ändere gezielt nur die relevanten Instructions.
- [ ] Speichere und starte eine neue Unterhaltung.
- [ ] Wiederhole die Tests.
- [ ] Halte mindestens eine Verbesserung als Vorher-/Nachher-Beispiel fest.

## Erfolgskriterium

Der Agent erkennt Informationslücken, stellt sinnvolle Rückfragen, trennt Fakten von Annahmen und gibt keine unbegründeten Liefergarantien.

## Reflexion

- Welche Verhaltensprobleme lassen sich mit Instructions lösen?
- Welche Probleme entstehen, weil dem Agenten verlässliches Fachwissen fehlt?

---

[← Übersicht](index.md) | [← Lab 1](lab-1.md) | [Weiter: Lab 3 →](lab-3.md)
