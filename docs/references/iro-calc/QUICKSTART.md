# goKoreCalcSDK - Quick Start

## Location
```bash
cd ~/personal/goKoreCalcSDK
```

## Project Status
**Phase 1 Complete**: Database loader implemented and tested
**Next Phase**: Combat calculator (damage formulas)

## Run Tests
```bash
# All tests
go test ./...

# With coverage
go test ./... -cover

# Specific package
go test ./internal/database -v
```

## Project Structure
```
goKoreCalcSDK/
├── README-LLM.md              ← LLM implementation guide (READ THIS FIRST)
├── pkg/ragnarokSDK/           ← Public API
│   ├── types.go               ← Data structures
│   └── sdk.go                 ← SDK interface
├── internal/database/         ← Database loader (COMPLETE)
│   ├── loader.go              ← Implementation
│   └── loader_test.go         ← 23 tests (all passing)
├── test/fixtures/re/          ← Test data
├── docs/
│   └── SDK_PURE_DATA_DESIGN.md ← API specification
└── worklog/
    └── SESSION_1.md            ← What we did today
```

## What Works Right Now

✅ Load rAthena database from YAML  
✅ Get monster by ID/name/AegisName  
✅ Get item by ID/name/AegisName  
✅ Search monsters (by level, element, race, size, etc.)  
✅ Search items (by type, name, attack, etc.)  
✅ Find monsters that drop specific items  
✅ 23 tests, all passing  

## Example Usage

```go
package main

import (
    "fmt"
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    // Initialize SDK
    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/home/mikekao/personal/rathena/db",
        Mode:          "re",
    })
    if err != nil {
        panic(err)
    }
    
    // Get a monster
    poring, _ := sdk.GetMonster("Poring")
    fmt.Printf("%s (Lv %d) - HP: %d\n", poring.Name, poring.Level, poring.HP)
    
    // Find monsters that drop an item
    sources, _ := sdk.GetMonstersDropping("Jellopy")
    for _, source := range sources {
        fmt.Printf("%s drops %s (rate: %d)\n", 
            source.MonsterName, source.ItemName, source.DropRate)
    }
    
    // Search monsters
    results, _ := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
        MinLevel: 10,
        MaxLevel: 20,
        Elements: []string{"Fire"},
    })
    fmt.Printf("Found %d fire monsters level 10-20\n", len(results))
}
```

## Next Steps (Phase 2)

1. Create `internal/calculator/` package
2. Implement damage formulas (see docs/SDK_PURE_DATA_DESIGN.md)
3. Write formula validation tests
4. Implement `CalculateMatchup()` fully

## Important Files to Read

1. **README-LLM.md** - Hard rules for development (TDD, type safety, etc.)
2. **docs/SDK_PURE_DATA_DESIGN.md** - API specification and formula reference
3. **worklog/SESSION_1.md** - What we accomplished today

## Git Remote
```bash
git remote -v
# origin: ssh://git@git.thekao.cloud:2222/mike/goKoreCalcSDK.git
```

## Dependencies
- `gopkg.in/yaml.v3` - YAML parsing
- `github.com/stretchr/testify` - Testing assertions

---

**Ready for Phase 2!** All foundation work complete, tests passing, clean architecture established.
