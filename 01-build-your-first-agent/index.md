# Build Your First AI Agent

## From Prompts to Knowledge and Tools

> **Teilnehmerszenario:** Santa's Delivery Operations  
> **Dauer:** 4 Stunden brutto  
> **Umsetzung:** ausschließlich in der Microsoft Foundry UI, ohne Code, SDK, CLI oder REST API

## Ziel des Workshops

Du entwickelst einen funktionsfähigen **Santa's Delivery Assistant**. Der Agent soll:

- seinen Aufgabenbereich und seine Grenzen kennen,
- fehlende Informationen erkennen und Rückfragen stellen,
- Lieferregeln aus einer vorbereiteten Knowledge Base verwenden,
- aktuelle operative Informationen über vorbereitete MCP-Tools abrufen,
- Knowledge und Tools in einer anspruchsvolleren Lieferaufgabe kombinieren.

Am Ende hast du einen gespeicherten, funktionsfähigen Agenten.

## Lernziele

Nach diesem Workshop kannst du:

1. den Unterschied zwischen einem Sprachmodell und einem Agenten erläutern,
2. einen Prompt Agent in Microsoft Foundry erstellen,
3. das Verhalten eines Agenten mit Instructions steuern,
4. eine Foundry-IQ-Knowledge-Base erstellen und mit deinem Agenten verbinden,
5. ein MCP-Tool integrieren und Tool-Aufrufe prüfen,
6. deinen Agenten mit definierten Testfällen verbessern.

## Voraussetzungen

Der Veranstalter stellt bereit:

- eine eigene Microsoft-Foundry-Ressource mit einem Projekt für dich,
- die benötigten Modell-Deployments in diesem Projekt,
- fünf fiktive Lieferdokumente, aus denen du eine Foundry-IQ-Knowledge-Base erstellst,
- einen vorbereiteten MCP-Server; Endpoint und Zugangsschlüssel erhältst du im Workshop,
- ausschließlich fiktive Testdaten.

Du benötigst:

- Zugriff auf dein zugewiesenes Foundry-Projekt,
- Berechtigung zum Erstellen und Bearbeiten von Agents, Knowledge Bases und Tool-Verbindungen in deinem Projekt,
- einen aktuellen Browser.

> [!IMPORTANT]
> Verwende nur dein zugewiesenes Projekt und keine echten Kunden- oder Personendaten. Erstelle den Agenten mit **Microsoft Copilot Harness**. Diese Auswahl lässt sich nachträglich nicht ändern.

> [!NOTE]
> Der Microsoft Copilot harness befindet sich in der Public Preview. Oberfläche und Funktionsumfang können sich daher kurzfristig ändern.

## Arbeitsweise

Jedes Lab folgt demselben Muster:

1. **Discover:** Beobachte die Demonstration des Conference Agents.
2. **Build:** Übertrage das Konzept auf dein Santa-Szenario – nicht 1:1 auf das Presenter-Beispiel.
3. **Test:** Verwende die angegebenen Testfälle und prüfe auch Grenzfälle.
4. **Reflect:** Notiere, was funktioniert hat, wo Grenzen liegen und was du ändern würdest.

> [!TIP]
> Nach Änderungen an Modell, Instructions, Knowledge oder Tools immer speichern und eine **neue Unterhaltung** starten. Nur so testest du zuverlässig die aktuelle Agent-Version.

## Zeitplan

| Zeit | Aktivität |
| --- | --- |
| vor Beginn | Lab 0: Projektzugriff prüfen (ca. 5 Minuten) |
| 00:00–00:20 | Einführung: AI Agents und Microsoft Foundry |
| 00:20–00:45 | Lab 1: Create Your Agent |
| 00:45–01:15 | Lab 2: Control Your Agent |
| 01:15–01:30 | Pause |
| 01:30–02:10 | Lab 3: Ground Your Agent |
| 02:10–02:50 | Lab 4: Equip Your Agent with Tools |
| 02:50–03:00 | Pause |
| 03:00–03:30 | Lab 5: Challenge Your Agent |
| 03:30–04:00 | Showcase, Reflexion und Ausblick |

---

## [Lab 0 – Projektzugriff prüfen](lab-0.md)

## [Lab 1 – Create Your Agent](lab-1.md)

## [Lab 2 – Control Your Agent](lab-2.md)

## [Lab 3 – Ground Your Agent](lab-3.md)

## [Lab 4 – Equip Your Agent with Tools](lab-4.md)

## [Lab 5 – Challenge Your Agent](lab-5.md)

## Kurze Fehlerhilfe

| Problem | Prüfe zuerst |
| --- | --- |
| Änderung wirkt nicht | Gespeichert und neue Unterhaltung gestartet? |
| Agent erfindet Regeln | Knowledge verbunden? Instructions gegen Erfindungen ergänzt? |
| Keine Quellen sichtbar | Wurde die Knowledge Base wirklich verwendet? Ist die Frage durch die Dokumente beantwortbar? |
| Tool wird nicht aufgerufen | Tool zugeordnet? Neue Unterhaltung? Prompt verlangt aktuelle operative Daten? |
| Tool liefert Fehler | Verbindung und Berechtigungen nicht selbst ändern; Trainer informieren. |
| Copilot Harness fehlt | Agent nicht mit anderer Runtime erstellen; Trainer informieren. |
| Du kommst nicht weiter | Den Agenten auf die letzte funktionierende Version zurücksetzen. |
