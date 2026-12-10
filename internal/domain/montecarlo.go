package domain

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Grenzen und Standardwerte aus Spec 4.1.
const (
	DefaultIterations = 10_000
	MaxIterations     = 1_000_000
	MinPlayers        = 2
	MaxPlayers        = 10
)

var ErrInvalidInput = errors.New("invalid input")

// MonteCarlo schätzt die Gewinnwahrscheinlichkeit durch zufälliges Ausspielen
// (Spec 4). Iterationen und Bewertungsverfahren werden beim Erzeugen festgelegt (S-M2).
type MonteCarlo struct {
	iterations int
	evaluator  HandEvaluator
	rng        *rand.Rand
}

// NewMonteCarlo erzeugt eine Simulation mit eigenem Zufallsgenerator (S-M7).
// iterations == 0 bedeutet Standardwert (S-V5).
func NewMonteCarlo(iterations int, evaluator HandEvaluator) (*MonteCarlo, error) {
	if iterations == 0 {
		iterations = DefaultIterations
	}
	if iterations < 1 || iterations > MaxIterations {
		return nil, fmt.Errorf("%w: iterations must be between 1 and %d, got %d", ErrInvalidInput, MaxIterations, iterations)
	}
	if evaluator == nil {
		return nil, fmt.Errorf("%w: evaluator is nil", ErrInvalidInput)
	}
	return &MonteCarlo{
		iterations: iterations,
		evaluator:  evaluator,
		rng:        rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}, nil
}

// Seed setzt den Zufallsgenerator für reproduzierbare Tests.
func (m *MonteCarlo) Seed(seed uint64) {
	m.rng = rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15))
}

func (m *MonteCarlo) Iterations() int { return m.iterations }

func (m *MonteCarlo) Method() string { return m.evaluator.Name() }

// CalcWinProb ist die zentrale Funktion calcWinProb(playerCards, board, noOfPlayers) (S-M1).
func (m *MonteCarlo) CalcWinProb(playerCards, board []Card, noOfPlayers int) (float64, error) {
	if err := m.validate(playerCards, board, noOfPlayers); err != nil {
		return 0, err
	}

	// Restdeck ohne die bekannten Karten (S-M3).
	var known [52]bool
	for i := range playerCards {
		known[playerCards[i].Index()] = true
	}
	for i := range board {
		known[board[i].Index()] = true
	}
	deck := make([]Card, 0, 52)
	for _, c := range FullDeck() {
		if !known[c.Index()] {
			deck = append(deck, c)
		}
	}

	opponents := noOfPlayers - 1
	missingBoard := 5 - len(board)
	draw := missingBoard + 2*opponents

	hero := make([]Card, 7)
	copy(hero, playerCards)
	opp := make([]Card, 7)
	fullBoard := make([]Card, 5)
	copy(fullBoard, board)

	wins := 0.0
	for it := 0; it < m.iterations; it++ {
		m.partialShuffle(deck, draw)
		copy(fullBoard[len(board):], deck[:missingBoard])

		copy(hero[2:], fullBoard)
		heroScore := m.evaluator.Evaluate(hero)

		// S-M4: verloren, sobald ein Gegner besser ist; sonst Anteil 1/k.
		tied := 1
		lost := false
		copy(opp[2:], fullBoard)
		for o := 0; o < opponents; o++ {
			opp[0] = deck[missingBoard+2*o]
			opp[1] = deck[missingBoard+2*o+1]
			s := m.evaluator.Evaluate(opp)
			if s > heroScore {
				lost = true
				break
			}
			if s == heroScore {
				tied++
			}
		}
		if !lost {
			wins += 1.0 / float64(tied)
		}
	}
	return wins / float64(m.iterations), nil // S-M5
}

// partialShuffle mischt nur die ersten n Positionen (Fisher-Yates), das reicht zum Ziehen.
func (m *MonteCarlo) partialShuffle(deck []Card, n int) {
	for i := 0; i < n; i++ {
		j := i + m.rng.IntN(len(deck)-i)
		deck[i], deck[j] = deck[j], deck[i]
	}
}

// validate prüft S-V1 bis S-V4.
func (m *MonteCarlo) validate(playerCards, board []Card, noOfPlayers int) error {
	if len(playerCards) != 2 {
		return fmt.Errorf("%w: playerCards must contain exactly 2 cards, got %d", ErrInvalidInput, len(playerCards))
	}
	switch len(board) {
	case 0, 3, 4, 5:
	default:
		return fmt.Errorf("%w: board must contain 0, 3, 4 or 5 cards, got %d", ErrInvalidInput, len(board))
	}
	if noOfPlayers < MinPlayers || noOfPlayers > MaxPlayers {
		return fmt.Errorf("%w: noOfPlayers must be between %d and %d, got %d", ErrInvalidInput, MinPlayers, MaxPlayers, noOfPlayers)
	}
	var seen [52]bool
	for _, list := range [][]Card{playerCards, board} {
		for i := range list {
			idx := list[i].Index()
			if seen[idx] {
				return fmt.Errorf("%w: duplicate card %s", ErrInvalidInput, list[i].String())
			}
			seen[idx] = true
		}
	}
	return nil
}
