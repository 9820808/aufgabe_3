package domain

import "fmt"

// HandEvaluator bewertet 5 bis 7 Karten und liefert die beste 5-Karten-Hand.
// Interface, weil es zwei austauschbare Verfahren gibt (norvig, 2darray).
type HandEvaluator interface {
	Evaluate(cards []Card) HandScore
	Name() string
}

// Namen der Verfahren, wie sie im Request als countMethod übergeben werden.
const (
	MethodNorvig  = "norvig"
	Method2DArray = "2darray"
)

// NewEvaluator liefert das Verfahren zum Namen aus dem Request (S-V6).
func NewEvaluator(method string) (HandEvaluator, error) {
	switch method {
	case MethodNorvig:
		return &NorvigEvaluator{}, nil
	case Method2DArray:
		return &ArrayEvaluator{}, nil
	default:
		return nil, fmt.Errorf("unknown countMethod %q (use %q or %q)", method, MethodNorvig, Method2DArray)
	}
}
