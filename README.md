# Texas Hold'em Gewinnwahrscheinlichkeit – Backend

Go-HTTP-Backend, das per Monte-Carlo-Simulation die Gewinnwahrscheinlichkeit
eines Spielers bei Texas Hold'em berechnet. Für die Handbewertung stehen zwei
Verfahren zur Wahl (`norvig`, `2darray`), deren Performance im Log
verglichen wird. Die maßgebliche Spezifikation steht in [spec.md](spec.md).

## Voraussetzungen

- Go ≥ 1.24 (laut `go.mod`; keine externen Dependencies)
- optional `make` und `curl`

## Starten

```sh
go run .                 # Port 8080
PORT=9000 go run .       # anderer Port
```

## Verwendung

### Gewinnwahrscheinlichkeit berechnen: `POST /winprob`

```sh
curl -X POST localhost:8080/winprob -d '{
  "playerCards": ["Ah", "Kh"],
  "board":       ["Qh", "7h", "2c"],
  "noOfPlayers": 4,
  "iterations":  50000,
  "countMethod": "2darray"
}'
```

Antwort (Status `200`): nur die Wahrscheinlichkeit als Zahl zwischen 0 und 1:

```
0.5193133333333331
```

| Feld          | Pflicht | Beschreibung |
|---------------|---------|--------------|
| `playerCards` | ja      | genau 2 Karten des Spielers |
| `board`       | nein    | 0, 3, 4 oder 5 offene Karten (Pre-Flop, Flop, Turn, River) |
| `noOfPlayers` | ja      | 2–10, inklusive des Spielers selbst |
| `iterations`  | nein    | 1–1 000 000, Standard 10 000 |
| `countMethod` | ja      | `norvig` oder `2darray` |

**Kartenformat:** Rang + Farbe, z. B. `Ah`, `10d`, `7c`.

- Ränge: `2 3 4 5 6 7 8 9 10 J Q K A`, die Zehn auch als `T` (`Th` = `10h`)
- Farben: `h` Herz, `c` Kreuz, `d` Karo, `s` Pik
- Groß-/Kleinschreibung ist egal.

**Unentschieden:** Teilen sich k Spieler den Pot, zählt das Spiel als 1/k Sieg.

**Fehler:** Status `400` mit Beschreibung, z. B.

```json
{"error":"invalid input: duplicate card Ah"}
```

Andere HTTP-Methoden als `POST` liefern `405`, unbekannte JSON-Felder
(z. B. Tippfehler wie `noOfPlayer`) werden mit `400` abgelehnt.

### Laufzeitstatistik: `GET /stats`

```sh
curl localhost:8080/stats
```

```json
{"2darray":{"requests":1,"iterations":50000,"totalDurationNs":47976161,"nsPerIteration":959.52},
 "norvig":{"requests":1,"iterations":50000,"totalDurationNs":1146812212,"nsPerIteration":22936.24}}
```

### Health-Check: `GET /health`

Liefert `ok`.

## Logging

Alle Logs gehen auf stdout. Jede Zeile trägt die `requestid`, die sich aus
IP und Port des Callers plus einer laufenden Nummer zusammensetzt:

```
[::1:53636#2] --> POST /winprob
[::1:53636#2]     params: playerCards=[Ah Kh] board=[Qh 7h 2c] noOfPlayers=4 iterations=50000 countMethod="2darray"
[::1:53636#2]     calc:   [Ah Kh] [Qh 7h 2c] vs 3 opponent(s), method=2darray, iterations=50000
[::1:53636#2]     result: winProb=0.5193 (51.93%)
[::1:53636#2]     timing: 2darray  | total     47.976ms |      959ns/iter |    1,042,184 iter/s
[::1:53636#2]     compare: 2darray avg 960 ns/iter (1 req) | norvig avg 22936 ns/iter (1 req) | => 2darray is 23.90x faster
[::1:53636#2] <-- 200 OK, total 48.154ms
```

Die `compare`-Zeile fasst alle bisherigen Requests je Verfahren zusammen.

## Tests und Benchmarks

```sh
make test        # komplette Test-Suite (go test -v -cover ./...)
make test-race   # mit Race-Detektor (-short, ohne statistische Langläufer)
make bench       # Performancevergleich norvig vs. 2darray ohne HTTP
```

Die Testnamen verweisen auf die Anforderungs-IDs aus `spec.md` (z. B. `S-H7`).

## Projektstruktur

```
main.go                  Einstieg, HTTP-Server
internal/domain/         Karten, Handbewertung (norvig, 2darray), Monte-Carlo
internal/store/          thread-sichere Laufzeitstatistik (In-Memory)
internal/handler/        HTTP-Handler, Validierung, Logging
spec.md                  Spezifikation (maßgebliche Quelle)
```
