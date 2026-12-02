# Gift Handling Guidelines

| Feld | Wert |
|---|---|
| Dokument-ID | SDO-DOC-04 |
| Datensatz | Santa Delivery Operations, Version 1.2 |
| Gültig ab | 01.12.2026 |
| Herausgeber | Santa Delivery Operations, Nordpol |
| Hinweis | **Alle Inhalte sind vollständig fiktiv** und dienen ausschließlich Schulungszwecken. |

## Zweck

Dieses Dokument beschreibt die Geschenktypen, ihren Kapazitätsbedarf und die Anforderungen an Transport und Handhabung.

## Geschenktypen

| ID | Geschenktyp | Gift Units pro Geschenk | Erforderliches Rentier | Zulässige Alternative |
|---|---|---:|---|---|
| GIFT-STD | Standard | 1 | keine Vorgabe | – |
| GIFT-FRG | Zerbrechlich | 1 | Dancer | Rentier mit geprüfter Spezialausrüstung für zerbrechliche Geschenke |
| GIFT-HVY | Schwer | 3 | Comet | keine |
| GIFT-TMP | Temperaturempfindlich | 2 | Vixen | Rentier mit geprüfter Temperaturkontroll-Ausrüstung |

## Kapazitätsbedarf berechnen

> **Benötigte Kapazität (GU) = Anzahl Geschenke × Gift Units pro Geschenk**

| Beispiel | Rechnung | Ergebnis |
|---|---|---:|
| 40 Geschenke Standard | 40 × 1 | 40 GU |
| 40 Geschenke Zerbrechlich | 40 × 1 | 40 GU |
| 40 Geschenke Schwer | 40 × 3 | 120 GU |
| 40 Geschenke Temperaturempfindlich | 40 × 2 | 80 GU |

## Handhabungsregeln

### Standard (GIFT-STD)
Keine besonderen Anforderungen. Jedes verfügbare Rentier mit ausreichender Reichweite und Restkapazität ist geeignet, sofern keine regionale Regel etwas anderes verlangt.

### Zerbrechlich (GIFT-FRG)
- Transport nur durch **Dancer** oder ein Rentier mit **geprüfter Spezialausrüstung** für zerbrechliche Geschenke. Derzeit besitzt kein Rentier diese Ausrüstung; zerbrechliche Geschenke können daher nur mit Dancer geliefert werden.
- Wird ein Auftrag aufgeteilt, muss **jedes** beteiligte Rentier diese Anforderung erfüllen.
- In Island und im Vereinigten Königreich ist diese Anforderung zusätzlich als Regionalregel festgelegt.

### Schwer (GIFT-HVY)
- Transport **ausschließlich durch Comet**. Es gibt keine zulässige Alternative.
- Ein schweres Geschenk belegt 3 GU. Comet kann daher höchstens 73 schwere Geschenke transportieren (220 GU ÷ 3 = 73, Rest 1 GU), sofern seine Restkapazität vollständig frei ist.

### Temperaturempfindlich (GIFT-TMP)
- Transport nur durch **Vixen** oder ein Rentier mit **geprüfter Temperaturkontroll-Ausrüstung**. Derzeit besitzt kein Rentier diese Ausrüstung.
- Ein temperaturempfindliches Geschenk belegt 2 GU. Vixen kann daher höchstens 80 temperaturempfindliche Geschenke transportieren (160 GU ÷ 2), sofern ihre Restkapazität vollständig frei ist.

## Regionale Besonderheiten

| Region | Auswirkung auf Geschenke |
|---|---|
| Norwegen | Unter −20 °C ist Vixen für **alle** Geschenktypen verpflichtend. |
| Island | Zerbrechliche Geschenke: Dancer oder geprüfte Spezialausrüstung. Bei schwerem Schneesturm muss zusätzlich Rudolph beteiligt sein. |
| Vereinigtes Königreich | Zerbrechliche Geschenke: Dancer oder geprüfte Spezialausrüstung. |

## Abgrenzung: Was dieses Dokument nicht enthält

Dieses Dokument beschreibt ausschließlich **dauerhaft gültige Regeln und Stammdaten**. Folgende Informationen ändern sich laufend und sind **nicht** Teil dieses Dokuments. Sie werden über die Live-Betriebsdaten abgefragt:

- aktuelle Verfügbarkeit der Rentiere
- aktuelle Restkapazität der Rentiere
- aktuelle Wetterbedingungen je Region
