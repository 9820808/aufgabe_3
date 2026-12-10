package domain

import "testing"

func TestParseCard_Valid_S_C1_C2_C3_C4_C6(t *testing.T) {
	tests := []struct {
		in   string
		rank int
		suit Suit
	}{
		{"2c", 2, Club}, {"9d", 9, Diamond}, {"10h", 10, Heart}, {"Th", 10, Heart},
		{"Js", 11, Spade}, {"Qc", 12, Club}, {"Kd", 13, Diamond}, {"Ah", 14, Heart},
		{"ah", 14, Heart}, {"AH", 14, Heart}, {"tS", 10, Spade}, {" Kd ", 13, Diamond},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			c, err := ParseCard(tt.in)
			if err != nil {
				t.Fatalf("ParseCard(%q) error: %v", tt.in, err)
			}
			if c.Rank != tt.rank || c.Suit != tt.suit {
				t.Errorf("ParseCard(%q) = rank %d suit %d, want rank %d suit %d", tt.in, c.Rank, c.Suit, tt.rank, tt.suit)
			}
		})
	}
}

func TestParseCard_Invalid_S_C5(t *testing.T) {
	for _, in := range []string{"", "A", "1h", "11h", "Ax", "Ahh", "Zh", "100h", "h", "  "} {
		t.Run(in, func(t *testing.T) {
			if _, err := ParseCard(in); err == nil {
				t.Errorf("ParseCard(%q) expected error, got nil", in)
			}
		})
	}
}

func TestCardString_S_C7(t *testing.T) {
	for in, want := range map[string]string{"ah": "Ah", "Th": "10h", "10D": "10d", "2s": "2s"} {
		c, err := ParseCard(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.String(); got != want {
			t.Errorf("String(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFullDeck_UniqueIndices(t *testing.T) {
	deck := FullDeck()
	if len(deck) != 52 {
		t.Fatalf("deck has %d cards, want 52", len(deck))
	}
	seen := map[int]bool{}
	for i := range deck {
		idx := deck[i].Index()
		if idx < 0 || idx > 51 || seen[idx] {
			t.Fatalf("card %s has invalid or duplicate index %d", deck[i].String(), idx)
		}
		seen[idx] = true
	}
}

func TestParseCards_ErrorWraps(t *testing.T) {
	if _, err := ParseCards([]string{"Ah", "Xx"}); err == nil {
		t.Fatal("expected error for invalid card in list")
	}
}
