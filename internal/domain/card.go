package domain

import (
	"fmt"
	"strings"
)

// Card ist eine Spielkarte. Rank verwendet die Norvig-Werte 2..14 (S-C6).
type Card struct {
	Rank int
	Suit Suit
}

// ParseCard liest eine Karte wie "Ah", "10d" oder "Td" (S-C1 bis S-C5).
func ParseCard(s string) (Card, error) {
	raw := strings.TrimSpace(s)
	if len(raw) < 2 || len(raw) > 3 {
		return Card{}, fmt.Errorf("invalid card %q: expected rank+suit like \"Ah\" or \"10d\"", s)
	}
	rankStr := strings.ToUpper(raw[:len(raw)-1])
	suitStr := strings.ToLower(raw[len(raw)-1:])

	rank, ok := rankByString[rankStr]
	if !ok {
		return Card{}, fmt.Errorf("invalid card %q: unknown rank %q", s, rankStr)
	}
	suit := strings.Index(suitLetters, suitStr)
	if suit < 0 {
		return Card{}, fmt.Errorf("invalid card %q: unknown suit %q (use h, c, d, s)", s, suitStr)
	}
	return Card{Rank: rank, Suit: Suit(suit)}, nil
}

// ParseCards liest eine Liste von Karten und bricht beim ersten Fehler ab.
func ParseCards(ss []string) ([]Card, error) {
	cards := make([]Card, 0, len(ss))
	for _, s := range ss {
		c, err := ParseCard(s)
		if err != nil {
			return nil, fmt.Errorf("parse cards: %w", err)
		}
		cards = append(cards, c)
	}
	return cards, nil
}

var rankByString = map[string]int{
	"2": 2, "3": 3, "4": 4, "5": 5, "6": 6, "7": 7, "8": 8, "9": 9,
	"10": 10, "T": 10, "J": 11, "Q": 12, "K": 13, "A": 14,
}

var rankNames = [...]string{2: "2", 3: "3", 4: "4", 5: "5", 6: "6", 7: "7", 8: "8", 9: "9",
	10: "10", 11: "J", 12: "Q", 13: "K", 14: "A"}

// String liefert die kanonische Darstellung, z. B. "Ah" oder "10d" (S-C7).
func (c *Card) String() string {
	return rankNames[c.Rank] + string(suitLetters[c.Suit])
}

// Index liefert eine eindeutige Nummer 0..51 (für Duplikat-Prüfung und Deck).
func (c *Card) Index() int {
	return int(c.Suit)*13 + (c.Rank - 2)
}

// FullDeck liefert alle 52 Karten.
func FullDeck() []Card {
	deck := make([]Card, 0, 52)
	for s := Club; s <= Spade; s++ {
		for r := 2; r <= 14; r++ {
			deck = append(deck, Card{Rank: r, Suit: s})
		}
	}
	return deck
}

// CardsString formatiert Karten für das Logging: [Ah Kh].
func CardsString(cards []Card) string {
	parts := make([]string, len(cards))
	for i := range cards {
		parts[i] = cards[i].String()
	}
	return "[" + strings.Join(parts, " ") + "]"
}
