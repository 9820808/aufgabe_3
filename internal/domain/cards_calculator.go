package domain

import "bytes"

const (
	sumRow = 4  // Zeile mit den Spaltensummen (Anzahl je Rang)
	sumCol = 13 // Spalte mit den Zeilensummen (Anzahl je Farbe)
)

// cardsCalculator ist die Tabelle [Farbe][Rang] mit Summenzeile und -spalte.
type cardsCalculator [5][14]int

// highestRankWithCount liefert den höchsten Rang, der in der Summenzeile
// mindestens n-mal vorkommt und nicht in exclude steht, sonst 0.
func (t *cardsCalculator) highestRankWithCount(n int, exclude ...int) int {
outer:
	for col := 12; col >= 0; col-- {
		if t[sumRow][col] < n {
			continue
		}
		rank := col + 2
		for _, x := range exclude {
			if x == rank {
				continue outer
			}
		}
		return rank
	}
	return 0
}

// topRanksInRow liefert die n höchsten belegten Ränge einer Zeile.
func (t *cardsCalculator) topRanksInRow(row, n int) []int {
	ranks := make([]int, 0, n)
	for col := 12; col >= 0 && len(ranks) < n; col-- {
		if t[row][col] > 0 {
			ranks = append(ranks, col+2)
		}
	}
	return ranks
}

var fiveInARow = []byte("11111")

// straightHigh baut wie im Dokument eine Ziffernfolge der Zeile, mit dem
// Ass vorne (für das Wheel) und hinten, und sucht "11111". Liefert die
// höchste Karte der höchsten Straße oder 0.
func (t *cardsCalculator) straightHigh(row int) int {
	var digits [14]byte
	digits[0] = t.digit(row, 12)
	for col := 0; col < 13; col++ {
		digits[col+1] = t.digit(row, col)
	}
	i := bytes.LastIndex(digits[:], fiveInARow)
	if i < 0 {
		return 0
	}
	// digits[i+4] ist die höchste Karte; Index 0 = Ass als 1, Index k = Rang k+1.
	return i + 5
}

// digit liefert '1', wenn die Zelle belegt ist (bei mehreren gleichen Rängen zählt nur das Vorhandensein).
func (t *cardsCalculator) digit(row, col int) byte {
	if t[row][col] > 0 {
		return '1'
	}
	return '0'
}
