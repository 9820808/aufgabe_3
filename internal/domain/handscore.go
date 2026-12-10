package domain

import "fmt"

// HandScore ist der vergleichbare Wert einer Hand (S-H2):
// Bits 20..23 = Kategorie, darunter 5 Tiebreak-Ränge à 4 Bit.
// Größer = besser, gleich = Unentschieden.
type HandScore uint32

// NewHandScore baut einen Score aus Kategorie und bis zu 5 Tiebreak-Rängen.
func NewHandScore(val HandVal, tiebreaks ...int) HandScore {
	score := uint32(val) << 20
	for i := 0; i < len(tiebreaks) && i < 5; i++ {
		score |= uint32(tiebreaks[i]) << (16 - 4*i)
	}
	return HandScore(score)
}

// HandVal liefert die Kategorie des Scores.
func (s HandScore) HandVal() HandVal {
	return HandVal(s >> 20)
}

// Tiebreaks liefert die 5 Tiebreak-Ränge (nicht belegte Stellen sind 0).
func (s HandScore) Tiebreaks() [5]int {
	var t [5]int
	for i := range t {
		t[i] = int(s>>(16-4*i)) & 0xF
	}
	return t
}

func (s HandScore) String() string {
	return fmt.Sprintf("%s%v", s.HandVal(), s.Tiebreaks())
}
