# Christmas Delivery Policies

| Feld | Wert |
|---|---|
| Dokument-ID | SDO-DOC-01 |
| Datensatz | Santa Delivery Operations, Version 1.2 |
| Gültig ab | 01.12.2026 |
| Herausgeber | Santa Delivery Operations, Nordpol |
| Hinweis | **Alle Inhalte sind vollständig fiktiv** und dienen ausschließlich Schulungszwecken. |

## Zweck

Dieses Dokument enthält die allgemeinen Lieferregeln von Santa Delivery Operations. Sie gelten für jeden Lieferauftrag in jeder Region. Regionale Zusatzregeln stehen im Dokument *Regional Delivery Restrictions* (SDO-DOC-02).

## Grundbegriffe

- **Gift Unit (GU):** Einheit für den Transportbedarf. Ein Geschenk belegt je nach Geschenktyp 1 bis 3 GU (siehe *Gift Handling Guidelines*, SDO-DOC-04).
- **Lieferauftrag:** Ein Auftrag umfasst genau eine Region und genau einen Geschenktyp.
- **Planungsfenster:** Zeitraum, für den Rentiere den Lieferaufträgen zugeordnet werden.
- **Missionsdistanz:** Die Entfernung einer Region vom Nordpol gilt als gesamte Missionsdistanz.

## Allgemeine Lieferregeln

| Regel | Name | Inhalt |
|---|---|---|
| POL-001 | Kapazität | Die zugewiesenen Gift Units dürfen die Restkapazität der zugewiesenen Rentiere nicht überschreiten. |
| POL-002 | Verfügbarkeit | Nur aktuell verfügbare Rentiere dürfen zugewiesen werden. |
| POL-003 | Reichweite | Jedes zugewiesene Rentier muss eine maximale Reichweite haben, die mindestens der Entfernung der Region entspricht (maximale Reichweite ≥ Entfernung). |
| POL-004 | Sonderbehandlung | Schwere Geschenke erfordern Comet. Zerbrechliche Geschenke erfordern Dancer oder geprüfte Spezialausrüstung für zerbrechliche Geschenke. Temperaturempfindliche Geschenke erfordern Vixen oder geprüfte Temperaturkontroll-Ausrüstung. Welche Rentiere geprüfte Ausrüstung besitzen, steht in *Reindeer Capabilities* (SDO-DOC-03). |
| POL-005 | Wetter | Vor der Bestätigung der Machbarkeit müssen das aktuelle Wetter und die regionalen Zusatzregeln geprüft werden. |
| POL-006 | Unsicherheit | Fehlen erforderliche Informationen, darf die Machbarkeit nicht garantiert werden. |

## Planungsannahmen

1. Jeder Lieferauftrag hat genau eine Region und einen Geschenktyp.
2. Ein Lieferauftrag darf auf mehrere geeignete Rentiere aufgeteilt werden. Dabei muss jedes beteiligte Rentier alle Regeln für seinen Anteil erfüllen.
3. Jedes Rentier darf pro Planungsfenster nur einem Lieferauftrag zugewiesen werden.
4. Die Entfernung der Region ist die gesamte Missionsdistanz.
5. Es gibt keine Routen- oder Flugzeitberechnung.
6. Harte Regeln haben immer Vorrang vor Präferenzen und Empfehlungen.

## Kapazitätsberechnung

Der Kapazitätsbedarf eines Auftrags wird so berechnet:

> **Benötigte Kapazität (GU) = Anzahl Geschenke × Gift Units pro Geschenk**

Die verfügbare Gesamtkapazität ist die Summe der Restkapazitäten aller aktuell verfügbaren Rentiere. Eine ausreichende Gesamtkapazität bedeutet **nicht**, dass ein Auftrag machbar ist. Zusätzlich müssen Reichweite (POL-003), Sonderbehandlung (POL-004), Wetter und regionale Regeln (POL-005) sowie Zuordnungskonflikte zwischen mehreren Aufträgen geprüft werden.

## Prüfreihenfolge für die Machbarkeit

1. Benötigte Kapazität berechnen.
2. Nur verfügbare Rentiere berücksichtigen (POL-002).
3. Rentiere mit ausreichender Reichweite auswählen (POL-003).
4. Sonderbehandlung des Geschenktyps prüfen (POL-004).
5. Aktuelles Wetter und regionale Zusatzregeln prüfen (POL-005).
6. Restkapazität der ausgewählten Rentiere prüfen (POL-001).
7. Doppelbelegungen mit anderen Aufträgen ausschließen.
8. Fehlt eine Information, die Machbarkeit nicht garantieren (POL-006).

## Prioritäten

Lieferaufträge tragen die Priorität *Normal* oder *High*. Dieses Dokument legt **keine** Regeln fest, wie Prioritäten bei Konflikten zwischen Aufträgen gewichtet werden. Solche Entscheidungen trifft der Planungsverantwortliche.

## Abgrenzung: Was dieses Dokument nicht enthält

Dieses Dokument beschreibt ausschließlich **dauerhaft gültige Regeln und Stammdaten**. Folgende Informationen ändern sich laufend und sind **nicht** Teil dieses Dokuments. Sie werden über die Live-Betriebsdaten abgefragt:

- aktuelle Verfügbarkeit der Rentiere
- aktuelle Restkapazität der Rentiere
- aktuelle Wetterbedingungen je Region
