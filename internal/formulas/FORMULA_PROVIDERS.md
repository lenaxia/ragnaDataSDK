# Formula Providers: Renewal vs Classic (Pre-Renewal)

This SDK supports both **Renewal** and **Classic (Pre-Renewal)** Ragnarok Online formulas through the `FormulaProvider` interface.

## Quick Start

```go
import (
    "github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"     // Renewal
    "github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic" // Pre-Renewal
)

// Use Renewal formulas (iRO, modern servers)
renewalProvider := iro.NewProvider()

// Use Classic formulas (Pre-Renewal, classic servers)
classicProvider := classic.NewProvider()

// Both implement the same FormulaProvider interface
atk := renewalProvider.CalculateATK(99, 99, 0, 150)  // Renewal
atk := classicProvider.CalculateATK(99, 99, 0, 150)  // Classic
```

## Key Differences

### 1. Physical Damage Formula

**Renewal (iRO):**
```
BaseDamage = ATK × (4000 + ATK) ÷ (4000 + DEF × 10)
```
- Uses **diminishing returns** on DEF
- High DEF is less effective (soft cap effect)
- More complex calculation

**Classic (Pre-Renewal):**
```
BaseDamage = ATK - DEF
```
- **Direct subtraction** (much simpler)
- DEF is very powerful (linear reduction)
- Hard DEF reduces by % BEFORE variance
- Soft DEF subtracts directly AFTER Hard DEF

**Example Comparison:**
```
ATK 150, Soft DEF 100:
- Renewal: ~140 damage (diminishing returns)
- Classic: 50 damage (direct subtraction - 66% reduction!)
```

### 2. ATK Calculation

**Renewal:**
```
BaseATK = (BaseLevel / 4) + STR + (STR / 10)²
TotalATK = BaseATK + WeaponATK
```

**Classic:**
```
StatusATK = (BaseLevel / 4) + STR
BaseATK = (STR / 10)² + StatusATK + WeaponATK
```

- Formula structure is different but results are often similar
- Classic separates "Status ATK" concept

### 3. DEF Calculation

**Renewal:**
```
Hard DEF = Equipment DEF (diminishing returns in damage formula)
Soft DEF = VIT + (VIT / 2)
```

**Classic:**
```
Hard DEF = Equipment DEF (% damage reduction)
Soft DEF = VIT + (VIT / 5)
```

**Key Difference:**
- Classic Soft DEF is **lower** (VIT/5 vs VIT/2)
- But Classic Hard DEF is **stronger** (% reduction vs diminishing returns)

**Example:**
```
VIT 50, Equipment 10:
- Renewal: Hard 10, Soft 75
- Classic: Hard 10, Soft 60
```

### 4. MATK Calculation

**Renewal:**
```
MATK = (BaseLevel / 4) + INT + (INT / 2) + (DEX / 5)
```

**Classic:**
```
MATK = (BaseLevel / 4) + INT
```

**Classic MATK is MUCH LOWER** - no INT/2 or DEX bonus!

**Example:**
```
Level 50, INT 80, DEX 50:
- Renewal: 142 MATK
- Classic: 92 MATK (35% lower!)
```

### 5. ASPD Calculation

Both use simplified formulas in this SDK (full job-specific tables to be added later):

**Renewal:**
```
ASPD = BaseASPD + (AGI × 0.2) + (DEX × 0.1)
```

**Classic:**
```
ASPD = BaseASPD + (AGI × 0.15) + (DEX × 0.075)
```

- Classic has slightly lower AGI/DEX impact
- Full Pre-Renewal ASPD is more complex with weapon-specific delays

### 6. Element & Size Modifiers

**SAME for both Renewal and Classic** ✓

Element tables and size modifier tables are identical between the two systems.

### 7. HIT, FLEE, CRIT Formulas

**SAME for both Renewal and Classic** ✓

```
HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
CRIT = (LUK × 0.3 + Bonus) / 100
```

## Which Formula Should I Use?

| Server Type | Formula Provider |
|------------|-----------------|
| **iRO** (International) | Renewal (`iro.NewProvider()`) |
| **kRO** (Korean) | Renewal (same as iRO) |
| **Classic Servers** | Pre-Renewal (`classic.NewProvider()`) |
| **Pre-Renewal Servers** | Pre-Renewal (`classic.NewProvider()`) |
| **Private Servers** | Check server settings (most use Renewal) |

## Usage Examples

### Example 1: Compare Damage Between Systems

```go
package main

import (
    "fmt"
    "github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
    "github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic"
)

func main() {
    renewal := iro.NewProvider()
    classic := classic.NewProvider()
    
    atk := 150
    def := 50
    
    renewalDmg := renewal.CalculatePhysicalDamage(atk, def)
    classicDmg := classic.CalculatePhysicalDamage(atk, def)
    
    fmt.Printf("Renewal: %d-%d (avg: %.1f)\n", 
        renewalDmg.Min, renewalDmg.Max, renewalDmg.Average)
    fmt.Printf("Classic: %d-%d (avg: %.1f)\n",
        classicDmg.Min, classicDmg.Max, classicDmg.Average)
}

// Output:
// Renewal: 137-151 (avg: 144.0)  // Diminishing returns
// Classic: 95-105 (avg: 100.0)   // Direct subtraction
```

### Example 2: Using with Calculator

```go
import (
    "github.com/lenaxia/goKoreCalcSDK/pkg/calculator"
    "github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic"
)

// Create calculator with Classic formulas
calc := calculator.New(
    calculator.WithFormulaProvider(classic.NewProvider()),
)

// Now all calculations use Pre-Renewal formulas
stats := calc.CalculateStats(character)
```

### Example 3: Dynamic Provider Selection

```go
func GetFormulaProvider(serverType string) formulas.FormulaProvider {
    switch serverType {
    case "classic", "pre-renewal":
        return classic.NewProvider()
    case "renewal", "iro", "kro":
        return iro.NewProvider()
    default:
        return iro.NewProvider() // Default to Renewal
    }
}

// Usage
provider := GetFormulaProvider("classic")
atk := provider.CalculateATK(99, 99, 0, 150)
```

## Testing

Both formula providers have comprehensive test coverage:

```bash
# Test Renewal formulas
go test ./internal/formulas/iro/... -v

# Test Classic formulas
go test ./internal/formulas/classic/... -v

# Test both
go test ./internal/formulas/... -v
```

## References

### Renewal Documentation
- https://irowiki.org/wiki/Attack
- https://irowiki.org/wiki/MATK
- https://irowiki.org/wiki/Defense

### Classic (Pre-Renewal) Documentation
- https://irowiki.org/classic/Attack
- https://irowiki.org/classic/MATK
- https://irowiki.org/classic/Defense

### Calculators
- https://ratemyserver.net/index.php?page=calc (has Pre-RE mode)
- https://www.divine-pride.net/database (Renewal)

## Future Enhancements

The following features are planned for future releases:

1. **Full ASPD Tables**: Job-specific base ASPD and weapon delay tables
2. **Magic Damage Formula**: Complete magical damage calculations
3. **Race Modifiers**: Card and racial damage bonuses
4. **kRO Provider**: Korean-specific formula variations (if different from iRO)
5. **jRO Provider**: Japanese-specific formula variations (if different from iRO)
6. **Status Effects**: Buff/debuff formula modifications

## Contributing

When adding new formulas or providers:

1. Implement the `FormulaProvider` interface
2. Add comprehensive tests with known correct values
3. Document formula sources (wiki links, official documentation)
4. Add comparison tests vs existing providers
5. Update this README with the new provider

## License

See the main SDK LICENSE file.
