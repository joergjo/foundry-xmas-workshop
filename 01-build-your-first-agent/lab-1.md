# Lab 1 – Create Your Agent

## Ausgangssituation

Santa benötigt einen digitalen Assistenten für seine Lieferoperationen. Du entscheidest, welche Aufgaben der Assistent übernimmt und wie er kommuniziert.

## Aufgabe 1.1 – Prompt Agent erstellen

- [ ] Öffne in deinem Projekt den Bereich für Agents.
- [ ] Wähle **New agent → Build an agent**.
- [ ] Vergib einen eindeutigen Namen, zum Beispiel `santa-delivery-agent`.
- [ ] Wähle als Interaction Mode **Text**.
- [ ] Aktiviere **Use the Microsoft Copilot harness**.
- [ ] Wähle das vorbereitete Chat-Modell-Deployment, das der Trainer angibt.
- [ ] Erstelle den Agenten.
- [ ] Öffne den Playground.

> [!CAUTION]
> Wenn **Microsoft Copilot Harness** nicht auswählbar ist, erstelle den Agenten nicht mit einer anderen Runtime. Melde dich beim Trainer.

![Create your first agent](media/01-create-your-agent.png)

## Aufgabe 1.2 – Baseline testen

Starte eine neue Unterhaltung und stelle nacheinander diese Fragen:

```text
What can you help Santa Claus with?
```

```text
Can you plan all Christmas deliveries for tonight?
```

Beobachte:

- Wie beschreibt der Agent seine Rolle?
- Welche Annahmen trifft er?
- Fragt er nach fehlenden Informationen?
- Macht er Zusagen, die er nicht belegen kann?

## Aufgabe 1.3 – Eigene Ausrichtung festlegen

Notiere vor dem nächsten Lab deine Entscheidungen:

| Frage | Deine Entscheidung |
|---|---|
| Welche Rolle übernimmt der Agent? | |
| Welche drei Kernaufgaben soll er erfüllen? | |
| Welche Aufgaben soll er nicht übernehmen? | |
| Welchen Kommunikationsstil soll er verwenden? | |

## Erfolgskriterium

- [ ] Der Agent wurde mit Copilot Harness erstellt.
- [ ] Der Agent antwortet im Playground.
- [ ] Du hast Schwächen der Baseline identifiziert.

## Reflexion

- Welche Schwächen der Baseline lassen sich vermutlich mit Instructions beheben?
- Für welche Schwächen fehlen dem Agenten Wissen oder aktuelle Daten?

---

[← Übersicht](index.md) | [← Lab 0](lab-0.md) | [Weiter: Lab 2 →](lab-2.md)
