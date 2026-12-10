package domain

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func mustCards(t testing.TB, s string) []Card {
	t.Helper()
	cards, err := ParseCards(strings.Fields(s))
	if err != nil {
		t.Fatal(err)
	}
	return cards
}

func evaluators() []HandEvaluator {
	return []HandEvaluator{&NorvigEvaluator{}, &ArrayEvaluator{}}
}

// Erwartete Scores je Kategorie inkl. Tiebreaks (S-H1, S-H3 bis S-H6), für 5 und 7 Karten.
var handCases = []struct {
	name  string
	cards string
	want  HandScore
}{
	// 5 Karten
	{"royal flush (S-H5)", "Ah Kh Qh Jh 10h", NewHandScore(RoyalFlush)},
	{"straight flush", "9s 8s 7s 6s 5s", NewHandScore(StraightFlush, 9)},
	{"steel wheel (S-H4)", "As 2s 3s 4s 5s", NewHandScore(StraightFlush, 5)},
	{"poker", "8c 8d 8h 8s Qc", NewHandScore(Poker, 8, 12)},
	{"full house", "Kc Kh Kd 10c 10s", NewHandScore(FullHouse, 13, 10)},
	{"flush", "3c 4c 6c 8c Qc", NewHandScore(Flush, 12, 8, 6, 4, 3)},
	{"straight", "2d 3c 4s 5d 6h", NewHandScore(Straight, 6)},
	{"wheel (S-H4)", "Ad 2c 3s 4d 5h", NewHandScore(Straight, 5)},
	{"broadway", "Ad Kc Qs Jd 10h", NewHandScore(Straight, 14)},
	{"three of a kind", "7c 7d 7h Ks 2c", NewHandScore(ThreeOfAKind, 7, 13, 2)},
	{"two pairs", "6s 6c 10c 10d Kd", NewHandScore(TwoPairs, 10, 6, 13)},
	{"one pair", "Jc Jd 2h 5s 9c", NewHandScore(OnePair, 11, 9, 5, 2)},
	{"high card", "2c 5d 9h Js Kc", NewHandScore(HighCard, 13, 11, 9, 5, 2)},
	{"no straight around ace", "Qd Kc As 2d 3h", NewHandScore(HighCard, 14, 13, 12, 3, 2)},

	// 7 Karten (S-H6)
	{"7: three pairs -> best two + best kicker", "Ac Ad Kc Kd Qc Qd 2s", NewHandScore(TwoPairs, 14, 13, 12)},
	{"7: two trips -> full house", "9c 9d 9h 5c 5d 5h 2s", NewHandScore(FullHouse, 9, 5)},
	{"7: trips + two pairs -> best pair", "9c 9d 9h 5c 5d 7h 7s", NewHandScore(FullHouse, 9, 7)},
	{"7: flush beats straight", "2h 5h 9h Jh Kh 10c Qd", NewHandScore(Flush, 13, 11, 9, 5, 2)},
	{"7: flush with 6 suited -> top 5", "2h 3h 5h 9h Jh Kh 4c", NewHandScore(Flush, 13, 11, 9, 5, 3)},
	{"7: straight flush + higher plain straight", "5h 6h 7h 8h 9h 10c", NewHandScore(StraightFlush, 9)},
	{"7: straight and flush but no straight flush", "5h 6h 7h 8h 9c 2h Kh", NewHandScore(Flush, 13, 8, 7, 6, 5)},
	{"7: highest straight of six in a row", "4c 5d 6h 7s 8c 9d Ac", NewHandScore(Straight, 9)},
	{"7: wheel plus 6 -> six-high straight", "Ac 2d 3h 4s 5c 6d Kc", NewHandScore(Straight, 6)},
	{"7: poker with best kicker", "8c 8d 8h 8s Qc Ac 3d", NewHandScore(Poker, 8, 14)},
	{"7: poker + trips kicker", "8c 8d 8h 8s Kc Kd Kh", NewHandScore(Poker, 8, 13)},
	{"7: pair with 3 best kickers", "Jc Jd 2h 5s 9c Kd 3h", NewHandScore(OnePair, 11, 13, 9, 5)},
	{"7: royal flush", "Ah Kh Qh Jh 10h 2c 2d", NewHandScore(RoyalFlush)},
}

func TestEvaluators_HandCategories_S_H1_to_S_H6(t *testing.T) {
	for _, ev := range evaluators() {
		for _, tc := range handCases {
			t.Run(ev.Name()+"/"+tc.name, func(t *testing.T) {
				got := ev.Evaluate(mustCards(t, tc.cards))
				if got != tc.want {
					t.Errorf("%s: Evaluate(%s) = %v, want %v", ev.Name(), tc.cards, got, tc.want)
				}
			})
		}
	}
}

// Reihenfolge der Kategorien und Kicker-Vergleiche (S-H2).
func TestEvaluators_Ordering_S_H2(t *testing.T) {
	better := [][2]string{
		{"Ah Kh Qh Jh 10h", "Ks Qs Js 10s 9s"}, // royal > straight flush
		{"6s 5s 4s 3s 2s", "As 2s 3s 4s 5s"},   // 6-high SF > wheel SF
		{"2c 2d 2h 2s 3c", "Ac Ad Ah Kc Kd"},   // poker > full house
		{"Ac Ad Ah 2c 2d", "Kc Kd Kh Ac Ad"},   // full house by trips
		{"2c 3c 4c 5c 7c", "Ad Kc Qs Jd 10h"},  // flush > straight
		{"6d 5c 4s 3d 2h", "Ad 2c 3s 4d 5h"},   // 6-high straight > wheel
		{"2c 2d 2h 3s 4c", "Ac Ad Kh Ks Qc"},   // trips > two pairs
		{"Ac Ad 3h 3s 2c", "Kc Kd Qh Qs Jc"},   // higher top pair wins
		{"Ac Ad 3h 3s 5c", "Ah As 3c 3d 4c"},   // two pairs kicker
		{"Ac Ad Kh 4s 3c", "Ah As Qc Jd 10c"},  // pair kicker
		{"Ac Kd Qh Js 9c", "Ad Kc Qs Jd 8c"},   // high card, 5th card
	}
	for _, ev := range evaluators() {
		for _, p := range better {
			a, b := ev.Evaluate(mustCards(t, p[0])), ev.Evaluate(mustCards(t, p[1]))
			if a <= b {
				t.Errorf("%s: expected %s (%v) > %s (%v)", ev.Name(), p[0], a, p[1], b)
			}
		}
	}
}

func TestEvaluators_TieDifferentSuits_S_H2(t *testing.T) {
	for _, ev := range evaluators() {
		a := ev.Evaluate(mustCards(t, "Ac Kd Qh Js 9c"))
		b := ev.Evaluate(mustCards(t, "Ad Kc Qs Jd 9h"))
		if a != b {
			t.Errorf("%s: equal hands scored differently: %v vs %v", ev.Name(), a, b)
		}
	}
}

// S-H7: Beide Verfahren liefern für zufällige 5-, 6- und 7-Karten-Hände identische Scores.
func TestEvaluators_AgreeOnRandomHands_S_H7(t *testing.T) {
	n := 200_000
	if testing.Short() {
		n = 5_000
	}
	rng := rand.New(rand.NewPCG(42, 4242))
	deck := FullDeck()
	norvig, array := &NorvigEvaluator{}, &ArrayEvaluator{}
	perCategory := map[HandVal]int{}

	for i := 0; i < n; i++ {
		size := 5 + i%3
		for j := 0; j < size; j++ {
			k := j + rng.IntN(len(deck)-j)
			deck[j], deck[k] = deck[k], deck[j]
		}
		hand := deck[:size]
		a, b := norvig.Evaluate(hand), array.Evaluate(hand)
		if a != b {
			t.Fatalf("mismatch for %s: norvig=%v 2darray=%v", CardsString(hand), a, b)
		}
		perCategory[a.HandVal()]++
	}
	t.Logf("%d random hands, both methods agree. Distribution:", n)
	for v := HighCard; v <= RoyalFlush; v++ {
		t.Logf("  %-13s %7d", v, perCategory[v])
	}
}

func TestNewEvaluator_S_V6(t *testing.T) {
	for _, m := range []string{MethodNorvig, Method2DArray} {
		ev, err := NewEvaluator(m)
		if err != nil || ev.Name() != m {
			t.Errorf("NewEvaluator(%q) = %v, %v", m, ev, err)
		}
	}
	for _, m := range []string{"", "Norvig", "2d", "array"} {
		if _, err := NewEvaluator(m); err == nil {
			t.Errorf("NewEvaluator(%q) expected error", m)
		}
	}
}

func TestHandValString(t *testing.T) {
	if RoyalFlush.String() != "ROYALFLUSH" || NotValid.String() != "NOTVALID" {
		t.Errorf("unexpected names: %s %s", RoyalFlush, NotValid)
	}
}

// S-T3: Benchmarks für den Performancevergleich der Verfahren (7 Karten).
func benchmarkEvaluator(b *testing.B, ev HandEvaluator) {
	rng := rand.New(rand.NewPCG(1, 2))
	deck := FullDeck()
	hands := make([][]Card, 1024)
	for i := range hands {
		rng.Shuffle(len(deck), func(x, y int) { deck[x], deck[y] = deck[y], deck[x] })
		hands[i] = append([]Card(nil), deck[:7]...)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ev.Evaluate(hands[i%len(hands)])
	}
}

func BenchmarkEvaluate7_Norvig(b *testing.B)  { benchmarkEvaluator(b, &NorvigEvaluator{}) }
func BenchmarkEvaluate7_2DArray(b *testing.B) { benchmarkEvaluator(b, &ArrayEvaluator{}) }
