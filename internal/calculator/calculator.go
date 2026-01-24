package calculator

import (
	"fmt"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/lenaxia/goKoreCalcSDK/internal/types"
)

// Re-export FormulaMode from types package for backward compatibility
type FormulaMode = types.FormulaMode

const (
	// FormulaModeRenewal represents Renewal (Re:Start) formulas
	FormulaModeRenewal = types.FormulaModeRenewal

	// FormulaModeClassic represents Pre-Renewal (Classic) formulas
	FormulaModeClassic = types.FormulaModeClassic
)

// Calculator provides methods to compute character combat statistics.
// It holds multiple FormulaProviders and selects the appropriate one based on FormulaMode.
// Calculator is safe for concurrent use and should be created via NewCalculator.
type Calculator struct {
	providers map[FormulaMode]formulas.FormulaProvider
}

// NewCalculator creates a new Calculator with both Renewal and Classic formula providers
func NewCalculator() *Calculator {
	return &Calculator{
		providers: map[FormulaMode]formulas.FormulaProvider{
			FormulaModeRenewal: iro.NewProvider(),
			FormulaModeClassic: classic.NewProvider(),
		},
	}
}

// validateFormulaMode validates that the formula mode is supported
func (c *Calculator) validateFormulaMode(mode FormulaMode) error {
	if _, ok := c.providers[mode]; !ok {
		return fmt.Errorf("unsupported formula mode: %s (supported: %s, %s)",
			mode, FormulaModeRenewal, FormulaModeClassic)
	}
	return nil
}

// getProvider returns the formula provider for the given mode
func (c *Calculator) getProvider(mode FormulaMode) formulas.FormulaProvider {
	return c.providers[mode]
}
