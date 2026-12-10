package domain

import (
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
)

func newMC(t testing.TB, iterations int, method string) *MonteCarlo {
	t.Helper()
	ev, err := NewEvaluator(method)
	if err != nil {
		t.Fatal(err)
	}
	mc, err := NewMonteCarlo(iterations, ev)
	if err != nil {
		t.Fatal(err)
	}
	mc.Seed(7)
	return mc
}

func cardsOrNil(t testing.TB, s string) []Card {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return mustCards(t, s)
}

func TestNewMonteCarlo_Iterations_S_M2_S_V5(t *testing.T) {
	ev := &ArrayEvaluator{}
	mc, err := NewMonteCarlo(0, ev)
	if err != nil || mc.Iterations() != DefaultIterations {
		t.Errorf("iterations=0: got %v, %v; want default %d", mc, err, DefaultIterations)
	}
	for _, n := range []int{-1, MaxIterations + 1} {
		if _, err := NewMonteCarlo(n, ev); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("iterations=%d: expected ErrInvalidInput, got %v", n, err)
		}
	}
	if _, err := NewMonteCarlo(10, nil); err == nil {
		t.Error("nil evaluator: expected error")
	}
}

// S-M6: Deterministische Situationen liefern exakte Werte.
func TestCalcWinProb_Deterministic_S_M4_S_M6(t *testing.T) {
	tests := []struct {
		name    string
		player  string
		board   string
		players int
		want    float64
	}{
		{"hero has royal flush", "Ah Kh", "Qh Jh 10h 2c 3d", 6, 1.0},
		{"royal flush on board, 3-way split", "2c 3d", "Ah Kh Qh Jh 10h", 3, 1.0 / 3},
		{"royal flush on board, 10-way split", "2c 3d", "Ah Kh Qh Jh 10h", 10, 1.0 / 10},
		{"hero has nut quads, no SF possible", "Ac Ad", "Ah As 7c 2d 9h", 4, 1.0},
	}
	for _, method := range []string{MethodNorvig, Method2DArray} {
		for _, tt := range tests {
			t.Run(method+"/"+tt.name, func(t *testing.T) {
				mc := newMC(t, 2000, method)
				got, err := mc.CalcWinProb(mustCards(t, tt.player), mustCards(t, tt.board), tt.players)
				if err != nil {
					t.Fatal(err)
				}
				if math.Abs(got-tt.want) > 1e-12 {
					t.Errorf("got %.6f, want %.6f", got, tt.want)
				}
			})
		}
	}
}

// Bekannte Referenzwerte (Equity inkl. anteiliger Splits), Toleranz für Monte-Carlo-Streuung.
func TestCalcWinProb_KnownEquities_S_M3_S_M5(t *testing.T) {
	if testing.Short() {
		t.Skip("statistical test skipped in -short mode")
	}
	tests := []struct {
		name    string
		player  string
		board   string
		players int
		want    float64
		tol     float64
	}{
		{"AA vs 1 random preflop", "Ah As", "", 2, 0.852, 0.01},
		{"72o vs 1 random preflop", "7c 2d", "", 2, 0.346, 0.01},
		{"AKs vs 1 random preflop", "Ah Kh", "", 2, 0.670, 0.01},
		{"AA vs 4 random preflop", "Ah As", "", 5, 0.557, 0.012},
		{"flush draw on flop vs 1", "Ah Kh", "Qh 7h 2c", 2, 0.72, 0.03},
	}
	for _, method := range []string{MethodNorvig, Method2DArray} {
		for _, tt := range tests {
			t.Run(method+"/"+tt.name, func(t *testing.T) {
				mc := newMC(t, 40_000, method)
				got, err := mc.CalcWinProb(mustCards(t, tt.player), cardsOrNil(t, tt.board), tt.players)
				if err != nil {
					t.Fatal(err)
				}
				if got < 0 || got > 1 {
					t.Fatalf("result %.4f out of [0,1]", got)
				}
				if math.Abs(got-tt.want) > tt.tol {
					t.Errorf("got %.4f, want %.3f ± %.3f", got, tt.want, tt.tol)
				}
				t.Logf("%-28s %.4f (reference %.3f)", tt.name, got, tt.want)
			})
		}
	}
}

// S-H7 indirekt: Mit gleichem Seed liefern beide Verfahren exakt dasselbe Ergebnis.
func TestCalcWinProb_MethodsIdenticalWithSameSeed_S_H7(t *testing.T) {
	player, board := mustCards(t, "Qs Jd"), mustCards(t, "10c 9h 2s")
	a, _ := newMC(t, 5000, MethodNorvig).CalcWinProb(player, board, 4)
	b, _ := newMC(t, 5000, Method2DArray).CalcWinProb(player, board, 4)
	if a != b {
		t.Errorf("norvig=%.6f 2darray=%.6f, expected identical with same seed", a, b)
	}
}

func TestCalcWinProb_Validation_S_V1_to_S_V4(t *testing.T) {
	tests := []struct {
		name    string
		player  string
		board   string
		players int
	}{
		{"S-V1 one player card", "Ah", "", 2},
		{"S-V1 three player cards", "Ah Kh Qh", "", 2},
		{"S-V2 board with 1 card", "Ah Kh", "2c", 2},
		{"S-V2 board with 2 cards", "Ah Kh", "2c 3c", 2},
		{"S-V2 board with 6 cards", "Ah Kh", "2c 3c 4c 5c 6c 7c", 2},
		{"S-V3 duplicate in player cards", "Ah Ah", "", 2},
		{"S-V3 duplicate player/board", "Ah Kh", "Ah 2c 3c", 2},
		{"S-V3 duplicate on board", "Ah Kh", "2c 2c 3c", 2},
		{"S-V4 one player", "Ah Kh", "", 1},
		{"S-V4 eleven players", "Ah Kh", "", 11},
	}
	mc := newMC(t, 10, Method2DArray)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := mc.CalcWinProb(cardsOrNil(t, tt.player), cardsOrNil(t, tt.board), tt.players)
			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

// S-M7: parallele Instanzen stören sich nicht (sinnvoll mit `go test -race`).
func TestCalcWinProb_Concurrent_S_M7(t *testing.T) {
	var wg sync.WaitGroup
	results := make([]float64, 8)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ev := &ArrayEvaluator{}
			mc, _ := NewMonteCarlo(2000, ev)
			results[i], _ = mc.CalcWinProb(mustCards(t, "Ah Kh"), mustCards(t, "Qh Jh 10h 2c 3d"), 3)
		}(i)
	}
	wg.Wait()
	for i, r := range results {
		if r != 1.0 {
			t.Errorf("goroutine %d: got %.4f, want 1.0", i, r)
		}
	}
}

// S-T3: Monte-Carlo-Benchmark für beide Verfahren (Preflop, 4 Spieler, 1000 Iterationen).
func benchmarkMonteCarlo(b *testing.B, method string) {
	mc := newMC(b, 1000, method)
	player := mustCards(b, "Ah Kd")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := mc.CalcWinProb(player, nil, 4); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMonteCarlo1000_Norvig(b *testing.B)  { benchmarkMonteCarlo(b, MethodNorvig) }
func BenchmarkMonteCarlo1000_2DArray(b *testing.B) { benchmarkMonteCarlo(b, Method2DArray) }
