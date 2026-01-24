package types

// FormulaMode represents the formula calculation mode
type FormulaMode string

const (
	// FormulaModeRenewal represents Renewal (Re:Start) formulas
	FormulaModeRenewal FormulaMode = "re"

	// FormulaModeClassic represents Pre-Renewal (Classic) formulas
	FormulaModeClassic FormulaMode = "pre-re"
)

// DatabaseMode converts FormulaMode to database directory name
func (f FormulaMode) DatabaseMode() string {
	switch f {
	case FormulaModeRenewal:
		return "re"
	case FormulaModeClassic:
		return "pre-re"
	default:
		return "re"
	}
}
