package domain

// ArrayEvaluator bewertet Hände mit der 2-dim. Tabelle aus dem Dokument
// (Spec 3.4): Zeilen = Farben, Spalten = Ränge, Zeile 4 und Spalte 13
// enthalten die Summen. Alle Karten werden in einem Durchgang eingetragen.
type ArrayEvaluator struct{}

func (e *ArrayEvaluator) Name() string { return Method2DArray }

func (e *ArrayEvaluator) Evaluate(cards []Card) HandScore {
	var t cardsCalculator
	for _, c := range cards {
		col := c.Rank - 2
		t[c.Suit][col]++
		t[c.Suit][sumCol]++
		t[sumRow][col]++
	}

	// Flush: eine Zeilensumme >= 5. Dann zuerst Straight Flush in dieser Zeile prüfen.
	flushRow := -1
	for row := 0; row < 4; row++ {
		if t[row][sumCol] >= 5 {
			flushRow = row
		}
	}
	if flushRow >= 0 {
		if high := t.straightHigh(flushRow); high > 0 {
			if high == 14 {
				return NewHandScore(RoyalFlush)
			}
			return NewHandScore(StraightFlush, high)
		}
	}

	if q := t.highestRankWithCount(4, 0); q > 0 {
		return NewHandScore(Poker, q, t.highestRankWithCount(1, q))
	}

	if trips := t.highestRankWithCount(3, 0); trips > 0 {
		// Paar für das Full House kann auch ein zweiter Drilling sein.
		if pair := t.highestRankWithCount(2, trips); pair > 0 {
			return NewHandScore(FullHouse, trips, pair)
		}
	}

	if flushRow >= 0 {
		return NewHandScore(Flush, t.topRanksInRow(flushRow, 5)...)
	}

	if high := t.straightHigh(sumRow); high > 0 {
		return NewHandScore(Straight, high)
	}

	if trips := t.highestRankWithCount(3, 0); trips > 0 {
		k1 := t.highestRankWithCount(1, trips)
		k2 := t.highestRankWithCount(1, trips, k1)
		return NewHandScore(ThreeOfAKind, trips, k1, k2)
	}

	if hi := t.highestRankWithCount(2, 0); hi > 0 {
		if lo := t.highestRankWithCount(2, hi); lo > 0 {
			// Bei drei Paaren kann der Kicker auch aus dem dritten Paar stammen.
			return NewHandScore(TwoPairs, hi, lo, t.highestRankWithCount(1, hi, lo))
		}
		k1 := t.highestRankWithCount(1, hi)
		k2 := t.highestRankWithCount(1, hi, k1)
		k3 := t.highestRankWithCount(1, hi, k1, k2)
		return NewHandScore(OnePair, hi, k1, k2, k3)
	}

	return NewHandScore(HighCard, t.topRanksInRow(sumRow, 5)...)
}
