package domain

// Suit ist die Farbe einer Karte. Die Reihenfolge entspricht den Zeilen
// der 2-dim. Tabelle: c, d, h, s.
type Suit int

const (
	Club Suit = iota
	Diamond
	Heart
	Spade
)

const suitLetters = "cdhs"
