# CLAUDE.md

## Projekt

Plane die Entwicklung einer App, die es erlaubt, die Gewinnwahrscheinlichkeit
bei Texas Hold'em zu berechnen. Die App soll in ein Frontend und Backend
unterteilt sein. Das Backend soll in Go 'objektorientiert' implementiert
werden, das Frontend in Dart/Flutter.

In dieser Session wird lediglich das Backend entwickelt. Das Frontend kommt
zu einem späteren Zeitpunkt.

## Nebenbedingungen

Das Backend implementiert die Ermittlung mittels Monte-Carlo Methode und
übernimmt über http einen Request, der

* Spielerkarten (playerCards)
* offene Karten am Tisch (board)
* Anzahl der Spieler (noOfPlayers)
* Anzahl Iterationen für Monte-Carlo

enthält. Der Rückgabewert ist ein float mit der Gewinnwahrscheinlichkeit
zwischen 0..1

Die zentrale Funktion, die von der API aufgerufen wird ist:
`calcWinProb(playerCards, board, noOfPlayers) float`

Die Anzahl der Iterationen wird in der Monte-Carlo Methode initialisiert.

### Datenformate

Die Karten sind als Strings zu übergeben, die aus zwei Zeichen bestehen.
1. Rang (2, 3, 4, 5, 6, 7, 8, 9, 10, J, Q, K, A)
2. Farbe (h, c, d, s)

### Umsetzung

Das Berechnen der Gewinnwahrscheinlichkeit soll mit zwei unterschiedlichen
Methoden implementiert werden. Diese beiden Methoden sind, die Performance
betreffend, zu vergleichen. Zu diesem Zweck soll ein weiterer Parameter im
Request eingeführt werden: `countMethod` mit den Optionen `norvig` und
`2darray`. Als Basis für die Umsetzung der beiden Methoden dient das
Dokument `2026-11-30 2-dim.Arrays, Texas Hold'em hand eval.pdf`.

Es ist ein aussagekräftiges logging auf stdout auszugeben. Dabei ist eine
Zuordnung der einzelnen Requests mittels "requestid" umzusetzen. Die
"requestid" soll aus IP und Port des callers abgeleitet werden. Die
Berechnung soll für den Performancevergleich genau getimed werden und das im
logging anschaulich dargestellt werden.

## Arbeitsweise

Es wird Spec-Driven Development für die Entwicklung angewendet. Das
bedeutet, dass spec.md die maßgebliche Quelle ist und Code und Tests daraus
abgeleitet werden, nicht umgekehrt.

Der Code ist über entsprechende Tests zu verfizieren. Die test-suite soll
über einen Kommandozeilenbefehl komplett durchführbar sein und eine
aufschlussreiche Ausgabe liefern.

## Konventionen

- Die Implementierungssprache ist go
- Wende go "objektorientiert" an, verwende structs und methoden
- Zuweisung der Funktionen zu structs über Pointer
- Nur eine "Klasse" (struct, Typ oder Interface) pro File, inkl. ihrer
  Methoden, des Konstruktors und zugehöriger Konstanten
- Interfaces nur bei echtem Bedarf
- Keine neuen Dependencies ohne Nachfrage
- Keine Secrets im Code (auch bei Prototypen nicht)
- In-Memory-Store muss thread-safe sein

## Regeln

- Keine generierten Dateien von Hand editieren
- Commit-Messages: kurz und imperativ
- Bei Unklarheit fragen statt raten
- Prototyp-Fokus: lieber einfach und klar als elegant und komplex
