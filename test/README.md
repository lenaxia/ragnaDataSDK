# Test Infrastructure Documentation

This directory contains the comprehensive test infrastructure for goKoreCalcSDK.

## Directory Structure

```
test/
├── fixtures/           # Test data files
│   ├── re/            # Renewal mode rAthena database files
│   ├── pre-re/        # Pre-renewal mode files (if needed)
│   └── validation/    # Formula validation scenarios
├── mocks/             # Mock implementations
├── helpers/           # Test helper utilities
│   ├── builders/      # Fluent builders for test data
│   └── assertions/    # Custom assertions
├── example_test.go    # Example tests demonstrating patterns
└── README.md          # This file
```

## Test Infrastructure Components

### 1. Mocks (`test/mocks/`)

Mock implementations for testing without external dependencies.

#### MockDatabaseLoader (`database_mock.go`)

In-memory database implementation for testing.

**Usage:**
```go
mockDB := mocks.NewMockDatabaseLoader()

// Add test data
mockDB.AddMonster(builders.Poring())
mockDB.AddItem(builders.Knife())

// Set lookup tables
mockDB.SetElementTable(mocks.NewDefaultElementTable())
mockDB.SetSizeTable(mocks.NewDefaultSizeTable())

// Use like real database
monsters, err := mockDB.LoadMonsters("")
items, err := mockDB.LoadItems("")
```

**Features:**
- Thread-safe operations
- Call tracking for verification
- Configurable error injection
- Pre-built element and size tables

#### MockFormulaProvider (`formula_mock.go`)

Mock formula calculations with configurable return values.

**Usage:**
```go
provider := mocks.NewMockFormulaProvider("iro", "re")

// Configure expected return values
provider.SetATK(100)
provider.SetPhysicalDamage(mocks.DamageRange{Min: 80, Max: 120, Average: 100})

// Use in tests
atk := provider.CalculateATK(char, equip)
damage := provider.CalculatePhysicalDamage(attackerStats, defenderStats, monster)

// Verify calls
assert.Equal(t, 1, provider.GetCallCount("CalculateATK"))
```

**Features:**
- Configurable return values for all formulas
- Call tracking and argument capture
- Thread-safe
- Easy to reset between tests

#### MockCache (`cache_mock.go`)

In-memory cache with testing features.

**Usage:**
```go
cache := mocks.NewMockCache(5*time.Minute, 100) // TTL, max size

// Basic operations
cache.Set("key", value, 0)
value, found := cache.Get("key")
cache.Delete("key")

// Testing features
cache.SetSimulateFailure(true)
cache.SetFailureRate(0.1) // 10% failure rate
cache.SetLatency(10 * time.Millisecond)

// Statistics
stats := cache.GetStats()
fmt.Printf("Hit rate: %.2f%%\n", stats.HitRate * 100)
```

**Features:**
- LRU eviction
- TTL expiration
- Failure simulation
- Latency simulation
- Performance statistics
- Multi-layer cache support

### 2. Builders (`test/helpers/builders/`)

Fluent API for constructing test data.

#### MonsterBuilder (`monster_builder.go`)

**Usage:**
```go
// Custom monster
monster := builders.NewMonster().
    ID(1234).
    Name("Test Monster").
    Level(50).
    HP(10000).
    ATK(100, 150).
    DEF(50).
    Element("Fire", 3).
    Size("Large").
    Race("Dragon").
    Build()

// Pre-built monsters
poring := builders.Poring()
orcWarrior := builders.OrcWarrior()
ghostring := builders.Ghostring()
```

#### ItemBuilder (`item_builder.go`)

**Usage:**
```go
// Custom item
item := builders.NewItem().
    ID(5000).
    Name("Test Weapon").
    Type("Weapon").
    SubType("Sword").
    Attack(100).
    Slots(2).
    AllJobs().
    Location("Right_Hand").
    Build()

// Pre-built items
knife := builders.Knife()
falchion := builders.Falchion()
chainMail := builders.ChainMail()
```

#### CharacterBuilder (`character_builder.go`)

**Usage:**
```go
// Custom character
char, equip := builders.NewCharacter().
    BaseLevel(50).
    JobLevel(30).
    Stats(60, 40, 50, 20, 55, 25). // STR, AGI, VIT, INT, DEX, LUK
    Weapon(builders.Falchion()).
    Armor(builders.ChainMail()).
    Build()

// Pre-built characters
novice := builders.Novice()
lowSwordman := builders.LowLevelSwordman()
midSwordman := builders.MidLevelSwordman()
```

### 3. Assertions (`test/helpers/assertions/`)

Custom assertions for RO-specific testing.

#### DamageAssertion

**Usage:**
```go
damageAssert := assertions.NewDamageAssertion(t)

// Range checks
damageAssert.InRange(damage, 50, 100, "Damage should be 50-100")

// Tolerance checks
damageAssert.WithinTolerance(damage, 75, 10.0, "Within 10% of 75")

// Damage range
damageAssert.RangeEquals(damageRange, 50, 100)
damageAssert.AverageWithinTolerance(damageRange, 75.0, 5.0)
```

#### StatAssertion

**Usage:**
```go
statAssert := assertions.NewStatAssertion(t)

statAssert.Equals(atk, 100, "ATK")
statAssert.WithinRange(def, 50, 75, "DEF")
statAssert.GreaterThan(hit, 150, "HIT")
```

#### RateAssertion

**Usage:**
```go
rateAssert := assertions.NewRateAssertion(t)

rateAssert.InRange(hitRate, 0.80, 0.95, "Hit Rate")
rateAssert.Approximately(critRate, 0.05, "Crit Rate")
rateAssert.GreaterThan(successRate, 0.70, "Success Rate")
```

#### MatchupAssertion

**Usage:**
```go
matchupAssert := assertions.NewMatchupAssertion(t)

matchupAssert.Favorable(result)
matchupAssert.Unfavorable(result)
matchupAssert.SuccessRateInRange(result, 0.6, 0.8)
matchupAssert.TimeToKillLessThan(result, 30.0)
matchupAssert.HitsToKillEquals(result, 5)
```

#### ModifierAssertion

**Usage:**
```go
modifierAssert := assertions.NewModifierAssertion(t)

modifierAssert.Equals(elementMod, 1.5, "Element")
modifierAssert.GreaterThanOne(elementMod, "Element") // Advantage
modifierAssert.LessThanOne(sizeMod, "Size")          // Disadvantage
modifierAssert.Neutral(raceMod, "Race")              // Neutral
```

### 4. Loaders (`test/helpers/loaders.go`)

Utilities for loading test fixtures.

**Usage:**
```go
// Load validation formulas
formulas, err := helpers.LoadValidationFormulas()

// Use validation data in tests
for _, test := range formulas.StatCalculations {
    // Test against real implementation
}

// Load mock database with fixtures
mockDB, err := helpers.LoadMockDatabase("minimal") // or "rathena"
```

## Test Fixtures

### Validation Data (`test/fixtures/validation/iro_formulas.json`)

Comprehensive formula validation scenarios including:
- Stat calculations (ATK, DEF, HIT, FLEE, etc.)
- Damage calculations with various matchups
- Element modifiers
- Size modifiers
- Hit rate calculations
- Complete combat scenarios

### Database Files (`test/fixtures/re/`)

Real rAthena database files for integration testing:
- `mob_db.yml` - 4,056 monsters
- `item_db.yml` - 8,867 items
- `item_combo_db.yml` - 476 item combos
- `item_group.yml` - Item groups
- `attr_fix.yml` - Element modifier table
- `size_fix.yml` - Size modifier table

## Testing Patterns

### Unit Testing Pattern

```go
func TestCalculateATK(t *testing.T) {
    // ARRANGE
    char, equip := builders.NewCharacter().
        BaseLevel(25).
        STR(35).
        Build()
    
    provider := formulas.NewIROFormulas("re")
    
    // ACT
    atk := provider.CalculateATK(char, equip)
    
    // ASSERT
    statAssert := assertions.NewStatAssertion(t)
    statAssert.Equals(atk, 53, "ATK", "Level 25 with 35 STR")
}
```

### Integration Testing Pattern

```go
func TestDatabaseLoader_LoadMonsters(t *testing.T) {
    // ARRANGE
    loader := database.NewYAMLLoader("re")
    
    // ACT
    monsters, err := loader.LoadMonsters("test/fixtures/re/mob_db.yml")
    
    // ASSERT
    require.NoError(t, err)
    assert.NotEmpty(t, monsters)
    
    poring, exists := monsters[1002]
    require.True(t, exists)
    assert.Equal(t, "Poring", poring.Name)
}
```

### Table-Driven Testing Pattern

```go
func TestElementModifiers(t *testing.T) {
    testCases := []struct {
        name     string
        attack   string
        defense  string
        level    int
        expected float64
    }{
        {"Fire vs Earth", "Fire", "Earth", 1, 1.5},
        {"Fire vs Water", "Fire", "Water", 1, 0.5},
        {"Fire vs Fire", "Fire", "Fire", 1, 0.25},
    }
    
    provider := formulas.NewIROFormulas("re")
    modAssert := assertions.NewModifierAssertion(t)
    
    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            modifier := provider.GetElementModifier(tc.attack, tc.defense, tc.level)
            modAssert.Equals(modifier, tc.expected, "Element", tc.name)
        })
    }
}
```

### Validation-Driven Testing

```go
func TestFormulasAgainstValidation(t *testing.T) {
    // Load validation data
    formulas, err := helpers.LoadValidationFormulas()
    require.NoError(t, err)
    
    provider := formulas.NewIROFormulas("re")
    statAssert := assertions.NewStatAssertion(t)
    
    // Test all stat calculations from validation data
    for _, test := range formulas.StatCalculations {
        t.Run(test.TestName, func(t *testing.T) {
            char := &CharacterState{
                BaseLevel: test.Character.BaseLevel,
                STR:       test.Character.STR,
            }
            
            atk := provider.CalculateATK(char, nil)
            statAssert.Equals(atk, test.Expected.BaseATK, "ATK", test.Expected.Comment)
        })
    }
}
```

## TDD Workflow

1. **Write the test first** - Define what you want the code to do
2. **Run the test** - It should fail (red)
3. **Write minimal code** - Make the test pass
4. **Run the test** - It should pass (green)
5. **Refactor** - Improve code while keeping tests green
6. **Repeat** - Move to next feature

## Coverage Goals

- **Unit Tests**: 80-90% coverage
- **Integration Tests**: Critical paths covered
- **Validation Tests**: All formulas verified against known values

## Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./...

# Run specific test
go test -run TestCalculateATK ./...

# Run with race detection
go test -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Next Steps

With this test infrastructure in place, you can now:

1. **Begin TDD implementation** starting with the Database layer
2. **Use validation data** to verify formula correctness
3. **Leverage builders** for quick test data creation
4. **Apply custom assertions** for RO-specific verifications
5. **Mock dependencies** to isolate units under test

See `test/example_test.go` for complete examples of each testing pattern.
