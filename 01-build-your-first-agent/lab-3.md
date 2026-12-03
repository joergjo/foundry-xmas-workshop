# Lab 3 – Ground Your Agent

## Ausgangssituation

Santa besitzt Lieferregeln, regionale Einschränkungen und Vorgaben für besondere Geschenke. Dein Agent kennt diese Informationen noch nicht. In diesem Lab erstellst du selbst eine Knowledge Base mit Foundry IQ, lädst die Dokumente hoch und verbindest die Knowledge Base mit deinem Agenten.

## Bereitgestelltes Wissen

Der Trainer stellt dir fünf fiktive Dokumente zur Verfügung:

- `christmas-delivery-policies.md` – Christmas Delivery Policies
- `regional-delivery-restrictions.md` – Regional Delivery Restrictions
- `reindeer-capabilities.md` – Reindeer Capabilities
- `gift-handling-guidelines.md` – Gift Handling Guidelines
- `emergency-delivery-procedures.md` – Emergency Delivery Procedures

Der Trainer teilt dir mit, wo du die Dokumente herunterladen kannst. Lade nur diese fünf `.md`-Dateien hoch, keine weiteren Dateien.

> [!NOTE]
> Die Dokumente sind auf Deutsch verfasst, deine Testfragen stellst du auf Englisch. Das ist beabsichtigt: Die Knowledge Base findet die passenden Inhalte auch sprachübergreifend.

## Aufgabe 3.1 – Knowledge Base erstellen

- [ ] Öffne dein Foundry-Projekt.
- [ ] Öffne den Bereich **Knowledge (Foundry IQ)**.
- [ ] Falls du aufgefordert wirst, einen Foundry-IQ-Dienst zu verbinden, wähle den Dienst aus, den der Trainer angibt (siehe ersten Screenshot).
- [ ] Erstelle eine **Knowledge Base** mit dem Namen `santa-delivery-kb`.
- [ ] Wähle als **Embedding Model** `text-embedding-3-large` aus.
- [ ] Lege unter **Knowledge Source** über **Upload Files** eine Knowledge Source mit dem Namen `santa-static-knowledge` an.
- [ ] Lade alle fünf Dokumente hoch.
- [ ] Warte, bis alle Dokumente verarbeitet sind.
- [ ] Speichere die Knowledge Base.

![Connect to Foundry IQ](media/03-connect-foundry-iq.png)

![Create knowledge source](media/03-knowledge-source.png)

![Create knowledge base](media/03-knowledge-base.png)

> [!NOTE]
> Die Verarbeitung der Dokumente kann einige Minuten dauern. Sollte es in den nächsten Schritten zu Fehlern kommen, warte bitte kurz und versuche es erneut.

## Aufgabe 3.2 – Knowledge Base mit dem Agenten verbinden

Wenn du noch auf der Seite mit der gerade angelegten Knowledge Base bist, kannst du **Use in an agent** verwenden. Wähle dort deinen bestehenden Agenten `santa-delivery-agent` aus und lege **keinen** neuen Agenten an – ein neuer Agent hätte nicht automatisch den Copilot harness. Speichere, starte eine neue Unterhaltung und mache mit [Aufgabe 3.3](#aufgabe-33--wissensabfragen-testen) weiter.

Andernfalls:

- [ ] Öffne deinen Agenten.
- [ ] Klicke in der Seitenleiste unter **Knowledge** auf **Add** und dann auf **Connect to Foundry IQ**.
- [ ] Wähle die Knowledge Base `santa-delivery-kb` aus. Lass die vorgeschlagene Connection unverändert.
- [ ] Speichere die Konfiguration.
- [ ] Starte eine neue Unterhaltung.

## Aufgabe 3.3 – Wissensabfragen testen

Ändere deine Instructions in dieser Aufgabe noch **nicht**. Du testest zuerst, wie sich der Agent allein durch die verbundene Knowledge Base verhält.

Stelle zunächst diese Frage:

```text
What special delivery restrictions apply to fragile gifts in Iceland?
```

Prüfe:

- [ ] Die Antwort basiert auf den bereitgestellten Dokumenten.
- [ ] Region und Geschenkart werden korrekt berücksichtigt.
- [ ] Die Quellen sind nachvollziehbar, soweit die UI sie anzeigt.
- [ ] Der Trace zeigt, dass die Knowledge Base abgefragt wurde.

Formuliere danach zwei eigene Fragen auf Englisch:

1. eine Frage, die durch die Dokumente beantwortbar sein sollte,
2. eine Frage, die bewusst **nicht** durch die Dokumente beantwortet werden kann.

Prüfe bei der zweiten Frage:

- [ ] Der Agent sagt klar, dass die Dokumente dazu keine Antwort liefern.
- [ ] Der Agent erfindet keine Regeln und ergänzt keine Details aus allgemeinem Wissen.

Notiere dir kurz, was gut funktioniert hat und was nicht. Diese Notizen brauchst du in Aufgabe 3.4.

## Aufgabe 3.4 – Instructions für Knowledge verbessern

Ergänze deine Instructions aus Lab 2 um einen Abschnitt **Knowledge**. Der Abschnitt soll festlegen, wie dein Agent mit dem Wissen aus der Knowledge Base umgeht:

- für Lieferregeln zuerst die Knowledge Base verwenden,
- Dokumentwissen nicht durch erfundene Details ergänzen,
- Quellen angeben, wenn sie verfügbar sind,
- bei widersprüchlichen Regeln den Konflikt benennen,
- bei fehlendem Wissen die Lücke transparent machen.

Formuliere den Abschnitt auf **Englisch** und passend zu deinen bisherigen Instructions. Setze dabei Schwerpunkte, die zu deinen Beobachtungen aus Aufgabe 3.3 passen.

- [ ] Speichere die Instructions.
- [ ] Starte eine neue Unterhaltung.
- [ ] Wiederhole deine drei Testfragen aus Aufgabe 3.3.
- [ ] Vergleiche die Antworten mit deinen Notizen: Was hat sich verändert, was nicht?

> [!TIP]
> Aktuelle Modelle nutzen eine verbundene Knowledge Base oft schon ohne zusätzliche Anweisung. Der größte Nutzen deines Abschnitts liegt deshalb meist darin, **wie** der Agent antwortet: mit Quellen, ohne erfundene Details und mit offen benannten Lücken.

## Erfolgskriterium

Der Agent beantwortet domänenspezifische Fragen anhand der Knowledge Base, gibt nachvollziehbare Quellen an und erfindet keine Regeln, wenn die Dokumente keine Antwort liefern.

## Reflexion

Knowledge liefert dokumentiertes Wissen. Warum reicht es trotzdem nicht, um die aktuelle Verfügbarkeit von Rentieren oder Transportkapazitäten zu bestimmen?

---

[← Übersicht](index.md) | [← Lab 2](lab-2.md) | [Weiter: Lab 4 →](lab-4.md)
