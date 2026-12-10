# Spezifikation: Texas Hold'em Gewinnwahrscheinlichkeit (Backend)

Diese Datei ist die maßgebliche Quelle. Code und Tests werden daraus
abgeleitet. Anforderungen sind mit IDs (`S-…`) versehen, die in den Tests
referenziert werden.

## 1. Überblick

Ein Go-HTTP-Backend berechnet per Monte-Carlo-Simulation die
Gewinnwahrscheinlichkeit eines Spielers bei Texas Hold'em. Für die
Handbewertung gibt es zwei austauschbare Verfahren (`norvig`, `2darray`),
deren Performance verglichen wird.

## 2. Karten

| ID     | Anforderung |
|--------|-------------|
| S-C1   | Eine Karte ist ein String aus Rang + Farbe. |
| S-C2   | Ränge: `2 3 4 5 6 7 8 9 10 J Q K A`. Die Zehn darf zusätzlich als `T` geschrieben werden (`10h` ≡ `Th`). |
| S-C3   | Farben: `h` (Herz), `c` (Kreuz), `d` (Karo), `s` (Pik). |
| S-C4   | Groß-/Kleinschreibung wird toleriert (`ah` ≡ `Ah`, `AH` ≡ `Ah`). Führende/abschließende Leerzeichen werden entfernt. |
| S-C5   | Ungültige Karten (falscher Rang, falsche Farbe, falsche Länge) führen zu einem Fehler. |
| S-C6   | Interne Rangwerte nach Norvig: 2–10 → 2–10, J → 11, Q → 12, K → 13, A → 14. |
| S-C7   | Die String-Darstellung einer Karte ist kanonisch: Rang (`10` für die Zehn) + Farbe in Kleinbuchstaben, z. B. `Ah`, `10d`. |

## 3. Handbewertung

### 3.1 Handkategorien (`HandVal`, aufsteigend)

`HIGHCARD < ONEPAIR < TWOPAIRS < THREEOFAKIND < STRAIGHT < FLUSH < FULLHOUSE <
POKER < STRAIGHTFLUSH < ROYALFLUSH`, dazu `NOTVALID` für eine nicht
bewertete Hand.

### 3.2 Anforderungen

| ID     | Anforderung |
|--------|-------------|
| S-H1   | Eine Bewertung nimmt 5 bis 7 Karten und liefert die beste 5-Karten-Hand als `HandScore`. |
| S-H2   | `HandScore` ist eine ganze Zahl. Größer bedeutet besser, gleich bedeutet Unentschieden. Kodierung: Kategorie, danach bis zu 5 Tiebreak-Ränge (je 4 Bit). |
| S-H3   | Tiebreak-Ränge je Kategorie: Royal Flush: – (nur Kategorie); Straight Flush/Straight: höchste Karte; Poker: Vierling, Kicker; Full House: Drilling, Paar; Flush/High Card: die 5 Ränge absteigend; Drilling: Drilling, 2 Kicker; Zwei Paare: hohes Paar, niedriges Paar, Kicker; Paar: Paar, 3 Kicker. |
| S-H4   | Ass-niedrige Straße (A-2-3-4-5, „Wheel“) ist gültig, ihre höchste Karte ist die 5. |
| S-H5   | Ein Straight Flush mit Ass als höchster Karte ist ein Royal Flush. |
| S-H6   | Bei 7 Karten wird die beste Kombination gewählt, z. B. bei drei Paaren die zwei höchsten plus der höchste verbleibende Kicker, bei zwei Drillingen ein Full House. |
| S-H7   | Beide Verfahren liefern für jede Kartenmenge **identische** `HandScore`-Werte. |

### 3.3 Verfahren `norvig`

Nach Peter Norvig: Eine 5-Karten-Hand wird als Tupel
`(Kategorie, Tiebreaks…)` beschrieben (`hand_rank`, `card_ranks`, `kind`,
`two_pair`, `straight`, `flush`). Bei 7 Karten werden alle 21
5-Karten-Kombinationen bewertet und die beste gewählt (`best_hand`).

### 3.4 Verfahren `2darray`

Nach dem Dokument „2-dim. Arrays, Texas Hold'em hand eval“: Eine Tabelle
`int[5][14]` mit Zeilen = Farben (c, d, h, s) und Spalten = Ränge (2…A).
Zeile 4 enthält die Spaltensummen, Spalte 13 die Zeilensummen. Alle 5–7
Karten werden **in einem Durchgang** eingetragen und die Kategorie direkt
aus den Summen abgelesen:

- Flush: eine Zeilensumme ≥ 5
- Poker / Drilling / Paar: Spaltensumme 4 / 3 / 2
- Straße: in der Summenzeile (bzw. bei Straight Flush in der Flush-Zeile)
  fünf aufeinanderfolgende belegte Spalten. Wie im Dokument wird dafür
  eine Ziffernfolge mit dem Ass vorne und hinten gebildet und nach `11111`
  gesucht.

## 4. Monte-Carlo-Simulation

| ID     | Anforderung |
|--------|-------------|
| S-M1   | Zentrale Funktion: `calcWinProb(playerCards, board, noOfPlayers) float`, in Go als Methode `(*MonteCarlo).CalcWinProb(...) (float64, error)`. |
| S-M2   | Die Anzahl der Iterationen und das Bewertungsverfahren werden beim Erzeugen der `MonteCarlo`-Instanz festgelegt (`NewMonteCarlo(iterations, evaluator)`). |
| S-M3   | Pro Iteration: Die fehlenden Board-Karten und je 2 Karten für jeden Gegner werden zufällig aus dem Restdeck gezogen (ohne die bekannten Karten). |
| S-M4   | Der Spieler gewinnt eine Iteration, wenn sein Score von keinem Gegner übertroffen wird. Teilen sich k Spieler (inkl. Spieler) den besten Score, zählt die Iteration als 1/k Sieg (Split Pot anteilig). |
| S-M5   | Ergebnis = Summe der Siege / Iterationen, also ein Wert in [0, 1]. |
| S-M6   | Ist das Ergebnis deterministisch (vollständiges Board und Spieler hat die unschlagbare Hand), dann ist es exakt (z. B. 1.0 oder 1/n bei Royal Flush auf dem Board). |
| S-M7   | Gleichzeitige Berechnungen sind unabhängig voneinander (jede Instanz hat ihren eigenen Zufallsgenerator). |

### 4.1 Validierung

| ID     | Anforderung |
|--------|-------------|
| S-V1   | `playerCards`: genau 2 gültige Karten. |
| S-V2   | `board`: 0, 3, 4 oder 5 gültige Karten (Pre-Flop, Flop, Turn, River). |
| S-V3   | Keine Karte darf doppelt vorkommen (weder in `playerCards` noch zwischen `playerCards` und `board`). |
| S-V4   | `noOfPlayers`: 2 bis 10 (inklusive des Spielers selbst). |
| S-V5   | `iterations`: 1 bis 1 000 000. Fehlt der Wert oder ist er 0, gilt der Standardwert 10 000. |
| S-V6   | `countMethod`: `norvig` oder `2darray`, Pflichtfeld. |

## 5. HTTP-API

### `POST /winprob`

Request (JSON):

```json
{
  "playerCards": ["Ah", "Kh"],
  "board": ["Qh", "Jh", "2c"],
  "noOfPlayers": 4,
  "iterations": 20000,
  "countMethod": "2darray"
}
```

| ID     | Anforderung |
|--------|-------------|
| S-A1   | Erfolg: Status `200`, `Content-Type: application/json`, Body ist **nur** die Zahl, z. B. `0.6512`. |
| S-A2   | Ungültiger Request (kaputtes JSON, Validierungsfehler aus 4.1): Status `400`, Body `{"error": "<Beschreibung>"}`. |
| S-A3   | Andere Methode als `POST`: Status `405`. |
| S-A4   | Unbekannte JSON-Felder werden abgelehnt (`400`), damit sich Tippfehler wie `noOfPlayer` nicht still auswirken. |

### `GET /stats`

| ID     | Anforderung |
|--------|-------------|
| S-A5   | Liefert die gesammelten Laufzeitstatistiken je Verfahren als JSON: Anzahl Requests, Summe Iterationen, Gesamtdauer, mittlere Dauer pro Iteration in ns. |

### `GET /health`

| ID     | Anforderung |
|--------|-------------|
| S-A6   | Liefert `200` mit Body `ok`. |

## 6. Logging und Timing

| ID     | Anforderung |
|--------|-------------|
| S-L1   | Alle Logs gehen auf stdout, mit Zeitstempel (Mikrosekunden). |
| S-L2   | Jede Zeile eines Requests trägt die `requestid` in eckigen Klammern. |
| S-L3   | `requestid` = `IP:Port` des Callers (aus `RemoteAddr`) + `#` + laufende Nummer des Servers, z. B. `[127.0.0.1:53422#7]`. Die Nummer macht Requests über dieselbe Keep-Alive-Verbindung unterscheidbar. |
| S-L4   | Geloggt werden: Eingang (Methode, Pfad, Parameter), Validierungsfehler, Ergebnis, Dauer der Gesamtbehandlung. |
| S-L5   | Die reine Berechnung (`CalcWinProb`) wird mit `time.Now`/`time.Since` (monotone Uhr, ns-Auflösung) gemessen und geloggt als Gesamtdauer, Dauer pro Iteration und Iterationen pro Sekunde. |
| S-L6   | Nach jeder Berechnung wird eine Vergleichszeile ausgegeben: mittlere ns/Iteration je Verfahren über alle bisherigen Requests und, falls beide Verfahren Daten haben, der Faktor (welches Verfahren wie viel schneller ist). |
| S-L7   | Die Statistik wird in einem thread-sicheren In-Memory-Store (Map + Mutex) gehalten. |

## 7. Tests

| ID     | Anforderung |
|--------|-------------|
| S-T1   | `make test` (bzw. `go test -v -cover ./...`) führt die gesamte Test-Suite aus. |
| S-T2   | Die Tests referenzieren die Spec-IDs im Testnamen oder als Kommentar. |
| S-T3   | `make bench` führt Go-Benchmarks für beide Verfahren aus (Performancevergleich ohne HTTP). |

## 8. Betrieb

- Start: `go run .`. Der Port ist über die Umgebungsvariable `PORT` wählbar (Standard `8080`).
- Keine externen Dependencies, nur die Go-Standardbibliothek.
