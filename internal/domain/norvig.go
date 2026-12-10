package domain

// NorvigEvaluator bewertet Hände nach Peter Norvig (Spec 3.3):
// jede 5-Karten-Kombination wird über hand_rank beschrieben, bei 7 Karten
// wird die beste der 21 Kombinationen gewählt (best_hand).
type NorvigEvaluator struct{}

func (e *NorvigEvaluator) Name() string { return MethodNorvig }

// Evaluate entspricht Norvigs best_hand: max(combinations(hand, 5), key=hand_rank).
func (e *NorvigEvaluator) Evaluate(cards []Card) HandScore {
	var best HandScore
	var five [5]Card
	n := len(cards)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					for f := d + 1; f < n; f++ {
						five = [5]Card{cards[a], cards[b], cards[c], cards[d], cards[f]}
						if s := e.handRank(&five); s > best {
							best = s
						}
					}
				}
			}
		}
	}
	return best
}

// handRank ist Norvigs hand_rank für genau 5 Karten.
func (e *NorvigEvaluator) handRank(hand *[5]Card) HandScore {
	ranks := e.cardRanks(hand)
	straight := e.straight(ranks)
	flush := e.flush(hand)

	switch {
	case straight && flush:
		if ranks[0] == 14 {
			return NewHandScore(RoyalFlush)
		}
		return NewHandScore(StraightFlush, ranks[0])
	case e.kind(4, ranks) > 0:
		q := e.kind(4, ranks)
		return NewHandScore(Poker, q, e.kind(1, ranks))
	case e.kind(3, ranks) > 0 && e.kind(2, ranks) > 0:
		return NewHandScore(FullHouse, e.kind(3, ranks), e.kind(2, ranks))
	case flush:
		return NewHandScore(Flush, ranks[:]...)
	case straight:
		return NewHandScore(Straight, ranks[0])
	case e.kind(3, ranks) > 0:
		t := e.kind(3, ranks)
		return NewHandScore(ThreeOfAKind, e.withKickers(ranks, t)...)
	}
	if hi, lo := e.twoPair(ranks); hi > 0 {
		return NewHandScore(TwoPairs, e.withKickers(ranks, hi, lo)...)
	}
	if p := e.kind(2, ranks); p > 0 {
		return NewHandScore(OnePair, e.withKickers(ranks, p)...)
	}
	return NewHandScore(HighCard, ranks[:]...)
}

// cardRanks liefert die Ränge absteigend; das Wheel A-2-3-4-5 wird zu 5-4-3-2-1.
func (e *NorvigEvaluator) cardRanks(hand *[5]Card) [5]int {
	var ranks [5]int
	for i, c := range hand {
		ranks[i] = c.Rank
	}
	// Insertion Sort absteigend: bei 5 Werten schnell und ohne Heap-Allokation.
	for i := 1; i < 5; i++ {
		for j := i; j > 0 && ranks[j] > ranks[j-1]; j-- {
			ranks[j], ranks[j-1] = ranks[j-1], ranks[j]
		}
	}
	if ranks == [5]int{14, 5, 4, 3, 2} {
		return [5]int{5, 4, 3, 2, 1}
	}
	return ranks
}

// straight: 5 verschiedene Ränge und max-min == 4 (ranks ist absteigend sortiert).
func (e *NorvigEvaluator) straight(ranks [5]int) bool {
	for i := 1; i < 5; i++ {
		if ranks[i] == ranks[i-1] {
			return false
		}
	}
	return ranks[0]-ranks[4] == 4
}

// flush: alle 5 Karten haben dieselbe Farbe.
func (e *NorvigEvaluator) flush(hand *[5]Card) bool {
	for _, c := range hand[1:] {
		if c.Suit != hand[0].Suit {
			return false
		}
	}
	return true
}

// kind liefert den ersten (höchsten) Rang, der genau n-mal vorkommt, sonst 0.
func (e *NorvigEvaluator) kind(n int, ranks [5]int) int {
	for _, r := range ranks {
		if e.count(ranks, r) == n {
			return r
		}
	}
	return 0
}

// twoPair liefert (hohes Paar, niedriges Paar) oder (0, 0).
func (e *NorvigEvaluator) twoPair(ranks [5]int) (int, int) {
	hi := e.kind(2, ranks)
	lo := 0
	for i := 4; i >= 0; i-- {
		if e.count(ranks, ranks[i]) == 2 {
			lo = ranks[i]
			break
		}
	}
	if hi > 0 && lo != hi {
		return hi, lo
	}
	return 0, 0
}

func (e *NorvigEvaluator) count(ranks [5]int, r int) int {
	n := 0
	for _, x := range ranks {
		if x == r {
			n++
		}
	}
	return n
}

// withKickers liefert die Tiebreaks: zuerst die Gruppen-Ränge, dann die
// übrigen Ränge (absteigend) als Kicker.
func (e *NorvigEvaluator) withKickers(ranks [5]int, groups ...int) []int {
	var out [5]int
	n := copy(out[:], groups)
outer:
	for _, r := range ranks {
		for _, g := range groups {
			if r == g {
				continue outer
			}
		}
		out[n] = r
		n++
	}
	return out[:n]
}
