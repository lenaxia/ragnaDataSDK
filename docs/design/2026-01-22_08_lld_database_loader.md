# Low-Level Design: Database/Loader Domain

**Document:** 2026-01-22_08_lld_database_loader.md  
**Domain:** Database/Loader (`internal/database`)  
**Status:** Design - Authoritative  
**Related:** 
- 2026-01-22_01_sdk_pure_data_design.md (HLDS)
- 2026-01-22_07_test_architecture_strategy.md (Test Strategy)

---

## Purpose

The Database/Loader domain is responsible for:
1. Loading rAthena YAML database files (monsters, items, skills, maps)
2. Parsing YAML into strongly-typed Go structs
3. Building indices for fast lookups (by ID, name, AegisName)
4. Creating drop tables (item → monsters mapping)
5. Providing thread-safe read access to game data

This domain is **data-only** - no business logic, no calculations, just data loading and access.

---

## Architecture

### Component Structure

```
internal/database/
├── loader.go          # Main Database struct, initialization
├── yaml_loader.go     # YAML parsing implementation
├── monsters.go        # Monster data structures and parsing
├── items.go           # Item data structures and parsing
├── skills.go          # Skill data structures (future)
├── maps.go            # Map/spawn data structures (future)
├── indices.go         # Index building and lookup
├── drops.go           # Drop table generation
├── types.go           # Shared data structures
└── errors.go          # Domain-specific errors
```

### Package Visibility

```go
package database // internal/database - NOT exported from SDK
```

All types and functions are internal. Only the SDK layer (`pkg/iroanalyzer`) exposes public types.

---

## Core Types

### Database Struct

```go
// Database holds all parsed game data with optimized indices
type Database struct {
    mode string // "re" or "pre-re"
    
    // Raw data maps (by ID)
    monsters map[int]*Monster
    items    map[int]*Item
    skills   map[int]*Skill // future
    
    // Lookup indices
    monstersByName     map[string]*Monster
    monstersByAegis    map[string]*Monster
    itemsByName        map[string]*Item
    itemsByAegis       map[string]*Item
    
    // Drop indices (item name → monsters that drop it)
    dropIndex map[string][]*DropSource
    
    // Map spawn data (future)
    mapSpawns map[string]*MapSpawnInfo
    
    // Modifier tables
    elementTable *ElementTable
    sizeTable    *SizeTable
    
    // Thread safety (read-only after initialization)
    initialized bool
}

// Monster represents a monster from mob_db.yml
type Monster struct {
    // Identity
    ID        int    `yaml:"Id"`
    AegisName string `yaml:"AegisName"`
    Name      string `yaml:"Name"`
    
    // Stats
    Level         int `yaml:"Level"`
    HP            int `yaml:"Hp"`
    SP            int `yaml:"Sp"`
    BaseExp       int `yaml:"BaseExp"`
    JobExp        int `yaml:"JobExp"`
    
    // Combat Stats
    Attack        int `yaml:"Attack"`
    Attack2       int `yaml:"Attack2"`  // MATK in Renewal
    Defense       int `yaml:"Defense"`
    MagicDefense  int `yaml:"MagicDefense"`
    
    // Base Stats
    Str int `yaml:"Str"`
    Agi int `yaml:"Agi"`
    Vit int `yaml:"Vit"`
    Int int `yaml:"Int"`
    Dex int `yaml:"Dex"`
    Luk int `yaml:"Luk"`
    
    // Properties
    AttackRange   int    `yaml:"AttackRange"`
    SkillRange    int    `yaml:"SkillRange"`
    ChaseRange    int    `yaml:"ChaseRange"`
    Size          string `yaml:"Size"`          // Small, Medium, Large
    Race          string `yaml:"Race"`          // Demi-Human, Brute, etc.
    Element       string `yaml:"Element"`       // Fire, Water, etc.
    ElementLevel  int    `yaml:"ElementLevel"`  // 1-4
    
    // Timing
    WalkSpeed     int `yaml:"WalkSpeed"`
    AttackDelay   int `yaml:"AttackDelay"`
    AttackMotion  int `yaml:"AttackMotion"`
    DamageMotion  int `yaml:"DamageMotion"`
    
    // Behavior
    Ai    string      `yaml:"Ai"`
    Class string      `yaml:"Class"` // Normal, Boss, Guardian
    Modes MonsterMode `yaml:"Modes"`
    
    // Drops
    Drops []Drop `yaml:"Drops"`
}

// MonsterMode defines monster behavior flags
type MonsterMode struct {
    CanMove      bool `yaml:"CanMove"`
    Looter       bool `yaml:"Looter"`
    Aggressive   bool `yaml:"Aggressive"`
    Assist       bool `yaml:"Assist"`
    CastSensor   bool `yaml:"CastSensor"`
    Boss         bool `yaml:"Boss"`
    Plant        bool `yaml:"Plant"`
    CanAttack    bool `yaml:"CanAttack"`
    Detector     bool `yaml:"Detector"`
    CastSensorChase bool `yaml:"CastSensorChase"`
    ChangeChase  bool `yaml:"ChangeChase"`
    Angry        bool `yaml:"Angry"`
    ChangeTargetMelee bool `yaml:"ChangeTargetMelee"`
    ChangeTargetChase bool `yaml:"ChangeTargetChase"`
    TargetWeak   bool `yaml:"TargetWeak"`
    RandomTarget bool `yaml:"RandomTarget"`
}

// Drop represents an item drop entry
type Drop struct {
    Item   string `yaml:"Item"`   // Item AegisName
    Rate   int    `yaml:"Rate"`   // Drop rate (1-10000, divide by 100 for %)
    Amount int    `yaml:"Amount"` // Quantity (default 1)
}

// Item represents an item from item_db_*.yml
type Item struct {
    // Identity
    ID        int    `yaml:"Id"`
    AegisName string `yaml:"AegisName"`
    Name      string `yaml:"Name"`
    
    // Type
    Type    string `yaml:"Type"`    // Healing, Usable, Etc, Weapon, Armor, Card
    SubType string `yaml:"SubType"` // For weapons: Dagger, Sword, etc.
    
    // Economy
    Buy  int `yaml:"Buy"`
    Sell int `yaml:"Sell"`
    
    // Properties
    Weight int    `yaml:"Weight"`
    Attack int    `yaml:"Attack,omitempty"`        // Weapon ATK
    MagicAttack int `yaml:"MagicAttack,omitempty"` // Weapon MATK
    Defense int    `yaml:"Defense,omitempty"`      // Armor DEF
    Range   int    `yaml:"Range,omitempty"`        // Weapon range
    Slots   int    `yaml:"Slots,omitempty"`        // Card slots
    
    // Equipment Requirements
    Jobs          JobRestriction `yaml:"Jobs,omitempty"`
    Classes       []string       `yaml:"Classes,omitempty"`
    Gender        string         `yaml:"Gender,omitempty"`
    Locations     ItemLocation   `yaml:"Locations,omitempty"`
    WeaponLevel   int            `yaml:"WeaponLevel,omitempty"`
    ArmorLevel    int            `yaml:"ArmorLevel,omitempty"`
    EquipLevelMin int            `yaml:"EquipLevelMin,omitempty"`
    EquipLevelMax int            `yaml:"EquipLevelMax,omitempty"`
    
    // Scripts (bonus effects)
    Script         string `yaml:"Script,omitempty"`
    EquipScript    string `yaml:"EquipScript,omitempty"`
    UnEquipScript  string `yaml:"UnEquipScript,omitempty"`
    
    // Flags
    Flags ItemFlags `yaml:"Flags,omitempty"`
}

// JobRestriction defines which jobs can use an item
type JobRestriction struct {
    All       bool `yaml:"All,omitempty"`
    Novice    bool `yaml:"Novice,omitempty"`
    Swordman  bool `yaml:"Swordman,omitempty"`
    Magician  bool `yaml:"Magician,omitempty"`
    Archer    bool `yaml:"Archer,omitempty"`
    Acolyte   bool `yaml:"Acolyte,omitempty"`
    Merchant  bool `yaml:"Merchant,omitempty"`
    Thief     bool `yaml:"Thief,omitempty"`
    // ... extended classes
}

// ItemLocation defines where item can be equipped
type ItemLocation struct {
    Head_Top    bool `yaml:"Head_Top,omitempty"`
    Head_Mid    bool `yaml:"Head_Mid,omitempty"`
    Head_Low    bool `yaml:"Head_Low,omitempty"`
    Armor       bool `yaml:"Armor,omitempty"`
    Right_Hand  bool `yaml:"Right_Hand,omitempty"`
    Left_Hand   bool `yaml:"Left_Hand,omitempty"`
    Garment     bool `yaml:"Garment,omitempty"`
    Shoes       bool `yaml:"Shoes,omitempty"`
    Accessory   bool `yaml:"Accessory,omitempty"`
    Both_Hand   bool `yaml:"Both_Hand,omitempty"`
}

// ItemFlags defines item behavior flags
type ItemFlags struct {
    BuyingStore    bool `yaml:"BuyingStore,omitempty"`
    DeadBranch     bool `yaml:"DeadBranch,omitempty"`
    Container      bool `yaml:"Container,omitempty"`
    UniqueId       bool `yaml:"UniqueId,omitempty"`
    BindOnEquip    bool `yaml:"BindOnEquip,omitempty"`
    DropAnnounce   bool `yaml:"DropAnnounce,omitempty"`
    NoConsume      bool `yaml:"NoConsume,omitempty"`
    DropEffect     string `yaml:"DropEffect,omitempty"`
}

// DropSource represents a monster that drops an item
type DropSource struct {
    MonsterID    int
    MonsterName  string
    MonsterLevel int
    ItemName     string
    DropRate     float64 // 0.0-1.0 (percentage)
    DropAmount   int
}

// ElementTable holds element modifier data
type ElementTable struct {
    Modifiers map[string]map[string][]float64
    // [attackElement][defenseElement][defenseLv] = modifier
}

// SizeTable holds size modifier data
type SizeTable struct {
    Modifiers map[string]map[string]float64
    // [weaponType][targetSize] = modifier
}
```

---

## Interfaces

### DatabaseLoader Interface (for testing)

```go
// DatabaseLoader defines interface for loading game data
type DatabaseLoader interface {
    LoadMonsters(path string) (map[int]*Monster, error)
    LoadItems(path string) (map[int]*Item, error)
    LoadElementTable(path string) (*ElementTable, error)
    LoadSizeTable(path string) (*SizeTable, error)
}

// YAMLLoader implements DatabaseLoader using filesystem
type YAMLLoader struct {
    mode string // "re" or "pre-re"
}

func NewYAMLLoader(mode string) *YAMLLoader {
    return &YAMLLoader{mode: mode}
}
```

This interface allows mocking filesystem access in tests.

---

## Core Functions

### Database Initialization

```go
// LoadDatabase loads rAthena database from filesystem
func LoadDatabase(dbPath string, mode string) (*Database, error) {
    loader := NewYAMLLoader(mode)
    return LoadDatabaseWithLoader(dbPath, mode, loader)
}

// LoadDatabaseWithLoader allows custom loader (for testing)
func LoadDatabaseWithLoader(dbPath string, mode string, loader DatabaseLoader) (*Database, error) {
    if dbPath == "" {
        return nil, errors.New("database path cannot be empty")
    }
    
    if mode != "re" && mode != "pre-re" {
        return nil, fmt.Errorf("invalid mode: %s (must be 're' or 'pre-re')", mode)
    }
    
    db := &Database{
        mode:               mode,
        monsters:           make(map[int]*Monster),
        items:              make(map[int]*Item),
        monstersByName:     make(map[string]*Monster),
        monstersByAegis:    make(map[string]*Monster),
        itemsByName:        make(map[string]*Item),
        itemsByAegis:       make(map[string]*Item),
        dropIndex:          make(map[string][]*DropSource),
    }
    
    // Load monsters
    monstersPath := filepath.Join(dbPath, mode, "mob_db.yml")
    monsters, err := loader.LoadMonsters(monstersPath)
    if err != nil {
        return nil, fmt.Errorf("failed to load monsters: %w", err)
    }
    db.monsters = monsters
    
    // Load items
    itemPaths := []string{
        filepath.Join(dbPath, mode, "item_db.yml"),
        filepath.Join(dbPath, mode, "item_db_equip.yml"),
        filepath.Join(dbPath, mode, "item_db_etc.yml"),
    }
    items, err := loader.LoadItems(itemPaths[0]) // Start with base
    if err != nil {
        return nil, fmt.Errorf("failed to load items: %w", err)
    }
    db.items = items
    
    // Load modifier tables
    elementTablePath := filepath.Join(dbPath, mode, "attr_fix.yml")
    db.elementTable, err = loader.LoadElementTable(elementTablePath)
    if err != nil {
        return nil, fmt.Errorf("failed to load element table: %w", err)
    }
    
    sizeTablePath := filepath.Join(dbPath, mode, "size_fix.yml")
    db.sizeTable, err = loader.LoadSizeTable(sizeTablePath)
    if err != nil {
        return nil, fmt.Errorf("failed to load size table: %w", err)
    }
    
    // Build indices
    db.buildIndices()
    
    // Build drop index
    db.buildDropIndex()
    
    db.initialized = true
    
    return db, nil
}
```

### Monster Lookup

```go
// GetMonster retrieves monster by ID, name, or AegisName
func (db *Database) GetMonster(identifier string) (*Monster, error) {
    if !db.initialized {
        return nil, errors.New("database not initialized")
    }
    
    if identifier == "" {
        return nil, errors.New("identifier cannot be empty")
    }
    
    // Try as ID (numeric string)
    if id, err := strconv.Atoi(identifier); err == nil {
        if monster, exists := db.monsters[id]; exists {
            return monster, nil
        }
    }
    
    // Try as Name
    if monster, exists := db.monstersByName[identifier]; exists {
        return monster, nil
    }
    
    // Try as AegisName
    if monster, exists := db.monstersByAegis[identifier]; exists {
        return monster, nil
    }
    
    return nil, fmt.Errorf("monster not found: %s", identifier)
}

// GetMonsters retrieves multiple monsters
func (db *Database) GetMonsters(identifiers []string) ([]*Monster, error) {
    results := make([]*Monster, 0, len(identifiers))
    
    for _, id := range identifiers {
        monster, err := db.GetMonster(id)
        if err != nil {
            return nil, fmt.Errorf("failed to get monster %s: %w", id, err)
        }
        results = append(results, monster)
    }
    
    return results, nil
}

// ListAllMonsters returns all monsters
func (db *Database) ListAllMonsters() []*Monster {
    results := make([]*Monster, 0, len(db.monsters))
    for _, monster := range db.monsters {
        results = append(results, monster)
    }
    return results
}
```

### Item Lookup

```go
// GetItem retrieves item by ID, name, or AegisName
func (db *Database) GetItem(identifier string) (*Item, error) {
    if !db.initialized {
        return nil, errors.New("database not initialized")
    }
    
    if identifier == "" {
        return nil, errors.New("identifier cannot be empty")
    }
    
    // Try as ID
    if id, err := strconv.Atoi(identifier); err == nil {
        if item, exists := db.items[id]; exists {
            return item, nil
        }
    }
    
    // Try as Name
    if item, exists := db.itemsByName[identifier]; exists {
        return item, nil
    }
    
    // Try as AegisName
    if item, exists := db.itemsByAegis[identifier]; exists {
        return item, nil
    }
    
    return nil, fmt.Errorf("item not found: %s", identifier)
}

// GetItems retrieves multiple items
func (db *Database) GetItems(identifiers []string) ([]*Item, error) {
    results := make([]*Item, 0, len(identifiers))
    
    for _, id := range identifiers {
        item, err := db.GetItem(id)
        if err != nil {
            return nil, fmt.Errorf("failed to get item %s: %w", id, err)
        }
        results = append(results, item)
    }
    
    return results, nil
}
```

### Drop Index

```go
// buildDropIndex creates item → monsters mapping
func (db *Database) buildDropIndex() {
    for _, monster := range db.monsters {
        for _, drop := range monster.Drops {
            // Resolve item name from AegisName
            item, err := db.GetItem(drop.Item)
            if err != nil {
                continue // Skip invalid drops
            }
            
            dropSource := &DropSource{
                MonsterID:    monster.ID,
                MonsterName:  monster.Name,
                MonsterLevel: monster.Level,
                ItemName:     item.Name,
                DropRate:     float64(drop.Rate) / 10000.0, // Convert to 0.0-1.0
                DropAmount:   drop.Amount,
            }
            
            if dropSource.DropAmount == 0 {
                dropSource.DropAmount = 1 // Default
            }
            
            db.dropIndex[item.Name] = append(db.dropIndex[item.Name], dropSource)
        }
    }
}

// GetMonstersDropping returns all monsters that drop an item
func (db *Database) GetMonstersDropping(itemName string) ([]*DropSource, error) {
    if !db.initialized {
        return nil, errors.New("database not initialized")
    }
    
    sources, exists := db.dropIndex[itemName]
    if !exists || len(sources) == 0 {
        return nil, fmt.Errorf("no monsters drop item: %s", itemName)
    }
    
    return sources, nil
}
```

### Index Building

```go
// buildIndices creates lookup indices for fast access
func (db *Database) buildIndices() {
    // Monster indices
    for _, monster := range db.monsters {
        db.monstersByName[monster.Name] = monster
        db.monstersByAegis[monster.AegisName] = monster
    }
    
    // Item indices
    for _, item := range db.items {
        db.itemsByName[item.Name] = item
        db.itemsByAegis[item.AegisName] = item
    }
}
```

### Modifier Tables

```go
// GetElementModifier returns damage modifier for element matchup
func (db *Database) GetElementModifier(attackElement, defenseElement string, defenseLv int) (float64, error) {
    if db.elementTable == nil {
        return 1.0, errors.New("element table not loaded")
    }
    
    attackMods, exists := db.elementTable.Modifiers[attackElement]
    if !exists {
        return 1.0, fmt.Errorf("unknown attack element: %s", attackElement)
    }
    
    defenseMods, exists := attackMods[defenseElement]
    if !exists {
        return 1.0, fmt.Errorf("unknown defense element: %s", defenseElement)
    }
    
    if defenseLv < 1 || defenseLv > len(defenseMods) {
        return 1.0, fmt.Errorf("invalid defense level: %d", defenseLv)
    }
    
    return defenseMods[defenseLv-1], nil
}

// GetSizeModifier returns damage modifier for weapon vs size
func (db *Database) GetSizeModifier(weaponType, targetSize string) (float64, error) {
    if db.sizeTable == nil {
        return 1.0, errors.New("size table not loaded")
    }
    
    weaponMods, exists := db.sizeTable.Modifiers[weaponType]
    if !exists {
        return 1.0, fmt.Errorf("unknown weapon type: %s", weaponType)
    }
    
    modifier, exists := weaponMods[targetSize]
    if !exists {
        return 1.0, fmt.Errorf("unknown target size: %s", targetSize)
    }
    
    return modifier, nil
}
```

---

## YAML Parsing Implementation

### YAMLLoader Methods

```go
// LoadMonsters parses mob_db.yml
func (l *YAMLLoader) LoadMonsters(path string) (map[int]*Monster, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }
    
    var yamlData struct {
        Header struct {
            Type    string `yaml:"Type"`
            Version int    `yaml:"Version"`
        } `yaml:"Header"`
        Body []*Monster `yaml:"Body"`
    }
    
    err = yaml.Unmarshal(data, &yamlData)
    if err != nil {
        return nil, fmt.Errorf("failed to parse YAML: %w", err)
    }
    
    // Validate header
    if yamlData.Header.Type != "MOB_DB" {
        return nil, fmt.Errorf("invalid file type: %s", yamlData.Header.Type)
    }
    
    // Build map
    monsters := make(map[int]*Monster)
    for _, monster := range yamlData.Body {
        if monster.ID == 0 {
            continue // Skip invalid entries
        }
        monsters[monster.ID] = monster
    }
    
    return monsters, nil
}

// LoadItems parses item_db*.yml files
func (l *YAMLLoader) LoadItems(path string) (map[int]*Item, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }
    
    var yamlData struct {
        Header struct {
            Type    string `yaml:"Type"`
            Version int    `yaml:"Version"`
        } `yaml:"Header"`
        Body []*Item `yaml:"Body"`
    }
    
    err = yaml.Unmarshal(data, &yamlData)
    if err != nil {
        return nil, fmt.Errorf("failed to parse YAML: %w", err)
    }
    
    // Build map
    items := make(map[int]*Item)
    for _, item := range yamlData.Body {
        if item.ID == 0 {
            continue
        }
        items[item.ID] = item
    }
    
    return items, nil
}

// LoadElementTable parses attr_fix.yml
func (l *YAMLLoader) LoadElementTable(path string) (*ElementTable, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }
    
    var yamlData map[string]map[string][]float64
    err = yaml.Unmarshal(data, &yamlData)
    if err != nil {
        return nil, fmt.Errorf("failed to parse YAML: %w", err)
    }
    
    return &ElementTable{Modifiers: yamlData}, nil
}

// LoadSizeTable parses size_fix.yml
func (l *YAMLLoader) LoadSizeTable(path string) (*SizeTable, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }
    
    var yamlData map[string]map[string]float64
    err = yaml.Unmarshal(data, &yamlData)
    if err != nil {
        return nil, fmt.Errorf("failed to parse YAML: %w", err)
    }
    
    return &SizeTable{Modifiers: yamlData}, nil
}
```

---

## Error Handling

### Domain-Specific Errors

```go
// errors.go

var (
    ErrDatabaseNotInitialized = errors.New("database not initialized")
    ErrEmptyIdentifier        = errors.New("identifier cannot be empty")
    ErrMonsterNotFound        = errors.New("monster not found")
    ErrItemNotFound           = errors.New("item not found")
    ErrInvalidMode            = errors.New("invalid mode (must be 're' or 'pre-re')")
    ErrInvalidYAML            = errors.New("invalid YAML format")
)

// NotFoundError wraps not found errors with context
type NotFoundError struct {
    Type       string // "monster", "item", "skill"
    Identifier string
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s not found: %s", e.Type, e.Identifier)
}

func NewMonsterNotFoundError(identifier string) error {
    return &NotFoundError{Type: "monster", Identifier: identifier}
}

func NewItemNotFoundError(identifier string) error {
    return &NotFoundError{Type: "item", Identifier: identifier}
}
```

---

## Testing Strategy

### Test Coverage Goals
- **Target:** 90%+ coverage
- **Critical paths:** 100% (YAML parsing, index building)

### Unit Tests

```go
// loader_test.go

func TestYAMLLoader_LoadMonsters_Success(t *testing.T) {
    loader := NewYAMLLoader("re")
    
    monsters, err := loader.LoadMonsters("../../test/fixtures/re/mob_db.yml")
    
    assert.NoError(t, err)
    assert.NotEmpty(t, monsters)
    
    // Verify Poring
    poring, exists := monsters[1002]
    require.True(t, exists)
    assert.Equal(t, "Poring", poring.Name)
    assert.Equal(t, "PORING", poring.AegisName)
    assert.Equal(t, 1, poring.Level)
    assert.Equal(t, 50, poring.HP)
}

func TestYAMLLoader_LoadMonsters_FileNotFound(t *testing.T) {
    loader := NewYAMLLoader("re")
    
    _, err := loader.LoadMonsters("/nonexistent/path.yml")
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "failed to read file")
}

func TestYAMLLoader_LoadMonsters_InvalidYAML(t *testing.T) {
    loader := NewYAMLLoader("re")
    
    // Create temp file with invalid YAML
    tmpfile := createTempFile(t, "invalid: yaml: content:")
    defer os.Remove(tmpfile)
    
    _, err := loader.LoadMonsters(tmpfile)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "failed to parse YAML")
}

func TestDatabase_GetMonster_ByID(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    monster, err := db.GetMonster("1002")
    
    assert.NoError(t, err)
    assert.Equal(t, "Poring", monster.Name)
}

func TestDatabase_GetMonster_ByName(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    monster, err := db.GetMonster("Poring")
    
    assert.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
}

func TestDatabase_GetMonster_ByAegisName(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    monster, err := db.GetMonster("PORING")
    
    assert.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
}

func TestDatabase_GetMonster_NotFound(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    _, err := db.GetMonster("NonexistentMonster")
    
    assert.Error(t, err)
    var notFoundErr *NotFoundError
    assert.ErrorAs(t, err, &notFoundErr)
}

func TestDatabase_GetMonstersDropping_Success(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    sources, err := db.GetMonstersDropping("Jellopy")
    
    assert.NoError(t, err)
    assert.NotEmpty(t, sources)
    
    // Poring should drop Jellopy
    found := false
    for _, source := range sources {
        if source.MonsterName == "Poring" {
            found = true
            assert.Equal(t, 0.70, source.DropRate) // 70%
        }
    }
    assert.True(t, found)
}

func TestDatabase_BuildIndices(t *testing.T) {
    loader := NewYAMLLoader("re")
    monsters := map[int]*Monster{
        1002: {ID: 1002, Name: "Poring", AegisName: "PORING"},
        1004: {ID: 1004, Name: "Hornet", AegisName: "HORNET"},
    }
    
    db := &Database{
        monsters:         monsters,
        monstersByName:   make(map[string]*Monster),
        monstersByAegis:  make(map[string]*Monster),
    }
    
    db.buildIndices()
    
    // Verify name index
    assert.NotNil(t, db.monstersByName["Poring"])
    assert.NotNil(t, db.monstersByName["Hornet"])
    
    // Verify aegis index
    assert.NotNil(t, db.monstersByAegis["PORING"])
    assert.NotNil(t, db.monstersByAegis["HORNET"])
}
```

### Integration Tests

```go
// integration/database_test.go

func TestDatabase_FullLoad_RenewalMode(t *testing.T) {
    db, err := LoadDatabase("../../test/fixtures/re", "re")
    
    require.NoError(t, err)
    assert.True(t, db.initialized)
    assert.NotEmpty(t, db.monsters)
    assert.NotEmpty(t, db.items)
    assert.NotNil(t, db.elementTable)
    assert.NotNil(t, db.sizeTable)
}

func TestDatabase_ItemHuntWorkflow(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    // 1. Find item
    item, err := db.GetItem("Jellopy")
    require.NoError(t, err)
    
    // 2. Find monsters that drop it
    sources, err := db.GetMonstersDropping(item.Name)
    require.NoError(t, err)
    assert.NotEmpty(t, sources)
    
    // 3. Get full monster details
    for _, source := range sources {
        monster, err := db.GetMonster(strconv.Itoa(source.MonsterID))
        require.NoError(t, err)
        assert.Equal(t, source.MonsterName, monster.Name)
    }
}
```

### Mock Usage

```go
// calculator_test.go (using database mock)

func TestCalculator_WithMockDatabase(t *testing.T) {
    // Create mock
    mockDB := database.NewMockDatabase()
    mockDB.AddMonster(&database.Monster{
        ID:   1002,
        Name: "Poring",
        HP:   50,
        // ... minimal test data
    })
    
    // Use mock in calculator
    calc := NewCalculator(mockDB, nil, nil)
    
    result, err := calc.CalculateMatchup(MatchupRequest{
        MonsterName: "Poring",
        Character:   testChar,
    })
    
    require.NoError(t, err)
    assert.NotNil(t, result)
}
```

---

## Performance Considerations

### Memory Usage
- Full rAthena database: ~75MB in memory
- Indices add ~10% overhead
- Trade-off: Memory for lookup speed (O(1) vs O(n))

### Optimization Strategies
1. **Lazy loading** - Load tables on-demand (future)
2. **Index compression** - Use integer IDs for indices (future)
3. **Read-only after init** - No locks needed for concurrent reads

### Benchmarks

```go
func BenchmarkDatabase_GetMonster_ByID(b *testing.B) {
    db := setupBenchmarkDB(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = db.GetMonster("1002")
    }
}

func BenchmarkDatabase_GetMonster_ByName(b *testing.B) {
    db := setupBenchmarkDB(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = db.GetMonster("Poring")
    }
}

// Expected: <0.1ms per lookup
```

---

## Thread Safety

### Immutability After Init
```go
// Database is read-only after initialization
// No locks needed for concurrent reads
```

### Concurrent Access Pattern
```go
// Safe: Multiple goroutines reading
go func() {
    monster, _ := db.GetMonster("Poring")
    // ...
}()

go func() {
    item, _ := db.GetItem("Jellopy")
    // ...
}()
```

---

## Future Enhancements

### Phase 2 (Future)
- Map spawn data parsing
- Skill database loading
- Script parsing for equipment bonuses

### Phase 3 (Future)
- Lazy loading for memory optimization
- Database versioning/updates
- Custom server database support

---

## Alignment with HLDS

### HLDS Requirements Met
✅ Load rAthena YAML files  
✅ Strong typing (no `map[string]interface{}`)  
✅ Fast lookups (O(1) with indices)  
✅ Drop index for item hunting  
✅ Error handling (explicit errors, no panics)  
✅ Thread-safe (read-only after init)  

### HLDS Deviations
None. This LLD fully implements HLDS specifications.

---

## Summary

The Database/Loader domain provides:
- **Robust YAML parsing** with validation
- **Fast lookups** via multiple indices (ID, name, AegisName)
- **Drop table generation** for item hunting
- **Type-safe** strongly-typed structs
- **Testable** via DatabaseLoader interface
- **Thread-safe** read-only access after initialization
- **90%+ test coverage** with comprehensive unit and integration tests

**Status:** Ready for implementation.
