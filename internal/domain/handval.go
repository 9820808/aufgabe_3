package domain

import "fmt"

// HandVal ist die Kategorie einer Hand (Aufzähltyp aus dem Dokument, Spec 3.1).
type HandVal int

const (
	HighCard HandVal = iota
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	Poker
	StraightFlush
	RoyalFlush
	NotValid
)

var handValNames = [...]string{
	"HIGHCARD", "ONEPAIR", "TWOPAIRS", "THREEOFAKIND", "STRAIGHT",
	"FLUSH", "FULLHOUSE", "POKER", "STRAIGHTFLUSH", "ROYALFLUSH", "NOTVALID",
}

func (v HandVal) String() string {
	if v < 0 || int(v) >= len(handValNames) {
		return fmt.Sprintf("HandVal(%d)", int(v))
	}
	return handValNames[v]
}
