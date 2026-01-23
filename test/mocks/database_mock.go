package mocks

import (
	"fmt"
	"sync"
)

// Monster represents a mock monster entity
type Monster struct {
	ID           int
	AegisName    string
	Name         string
	Level        int
	HP           int
	BaseExp      int
	JobExp       int
	ATK1         int
	ATK2         int
	DEF          int
	MDEF         int
	STR          int
	AGI          int
	VIT          int
	INT          int
	DEX          int
	LUK          int
	AttackRange  int
	SkillRange   int
	Race         string
	RaceGroups   []string
	Element      string
	ElementLevel int
	Size         string
	WalkSpeed    int
	AttackDelay  int
	AttackMotion int
	DamageMotion int
	Modes        []string
	Drops        []Drop
}

// Drop represents an item drop from a monster
type Drop struct {
	ItemID         int
	Rate           float64
	Amount         int
	StealProtected bool
}

// Item represents a mock item entity
type Item struct {
	ID            int
	AegisName     string
	Name          string
	Type          string
	SubType       string
	Buy           int
	Sell          int
	Weight        int
	Attack        int
	MagicAttack   int
	Defense       int
	Range         int
	Slots         int
	Jobs          map[string]bool
	Classes       map[string]bool
	Gender        string
	Locations     map[string]bool
	WeaponLevel   int
	ArmorLevel    int
	EquipLevelMin int
	EquipLevelMax int
	Refineable    bool
	Gradable      bool
	View          int
	AliasName     string
	Flags         map[string]bool
	Delay         *ItemDelay
	Stack         *ItemStack
	NoUse         *ItemNoUse
	Trade         *ItemTrade
	Script        string
	EquipScript   string
	UnEquipScript string
}

// ItemDelay represents item usage delay
type ItemDelay struct {
	Duration int
	Status   string
}

// ItemStack represents item stacking limits
type ItemStack struct {
	Amount       int
	Inventory    bool
	Cart         bool
	Storage      bool
	GuildStorage bool
}

// ItemNoUse represents usage restrictions
type ItemNoUse struct {
	Override int
	Sitting  bool
}

// ItemTrade represents trading restrictions
type ItemTrade struct {
	Override       int
	NoDrop         bool
	NoTrade        bool
	TradePartner   bool
	NoSell         bool
	NoCart         bool
	NoStorage      bool
	NoGuildStorage bool
	NoMail         bool
	NoAuction      bool
}

// ElementTable holds element modifier data
type ElementTable struct {
	// [attackElement][defenseElement][defenseLv-1] = modifier
	Modifiers map[string]map[string][]float64
}

// SizeTable holds size modifier data
type SizeTable struct {
	// [weaponType][targetSize] = modifier
	Modifiers map[string]map[string]float64
}

// MockDatabaseLoader provides in-memory test data
type MockDatabaseLoader struct {
	mu            sync.RWMutex
	monsters      map[int]*Monster
	items         map[int]*Item
	elementTable  *ElementTable
	sizeTable     *SizeTable
	loadError     error
	loadCallCount map[string]int
}

// NewMockDatabaseLoader creates a new mock database loader
func NewMockDatabaseLoader() *MockDatabaseLoader {
	return &MockDatabaseLoader{
		monsters:      make(map[int]*Monster),
		items:         make(map[int]*Item),
		loadCallCount: make(map[string]int),
	}
}

// AddMonster adds a monster to the mock database
func (m *MockDatabaseLoader) AddMonster(monster *Monster) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.monsters[monster.ID] = monster
}

// AddMonsters adds multiple monsters to the mock database
func (m *MockDatabaseLoader) AddMonsters(monsters []*Monster) {
	for _, monster := range monsters {
		m.AddMonster(monster)
	}
}

// AddItem adds an item to the mock database
func (m *MockDatabaseLoader) AddItem(item *Item) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.ID] = item
}

// AddItems adds multiple items to the mock database
func (m *MockDatabaseLoader) AddItems(items []*Item) {
	for _, item := range items {
		m.AddItem(item)
	}
}

// SetElementTable sets the element modifier table
func (m *MockDatabaseLoader) SetElementTable(table *ElementTable) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.elementTable = table
}

// SetSizeTable sets the size modifier table
func (m *MockDatabaseLoader) SetSizeTable(table *SizeTable) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sizeTable = table
}

// SetLoadError configures the loader to return an error
func (m *MockDatabaseLoader) SetLoadError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadError = err
}

// GetLoadCallCount returns the number of times a load method was called
func (m *MockDatabaseLoader) GetLoadCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.loadCallCount[method]
}

// LoadMonsters implements DatabaseLoader interface
func (m *MockDatabaseLoader) LoadMonsters(path string) (map[int]*Monster, error) {
	m.mu.Lock()
	m.loadCallCount["LoadMonsters"]++
	m.mu.Unlock()

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.loadError != nil {
		return nil, m.loadError
	}

	// Return a copy to prevent external modifications
	result := make(map[int]*Monster, len(m.monsters))
	for k, v := range m.monsters {
		result[k] = v
	}

	return result, nil
}

// LoadItems implements DatabaseLoader interface
func (m *MockDatabaseLoader) LoadItems(path string) (map[int]*Item, error) {
	m.mu.Lock()
	m.loadCallCount["LoadItems"]++
	m.mu.Unlock()

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.loadError != nil {
		return nil, m.loadError
	}

	// Return a copy to prevent external modifications
	result := make(map[int]*Item, len(m.items))
	for k, v := range m.items {
		result[k] = v
	}

	return result, nil
}

// LoadElementTable implements DatabaseLoader interface
func (m *MockDatabaseLoader) LoadElementTable(path string) (*ElementTable, error) {
	m.mu.Lock()
	m.loadCallCount["LoadElementTable"]++
	m.mu.Unlock()

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.loadError != nil {
		return nil, m.loadError
	}

	if m.elementTable == nil {
		return nil, fmt.Errorf("element table not configured in mock")
	}

	return m.elementTable, nil
}

// LoadSizeTable implements DatabaseLoader interface
func (m *MockDatabaseLoader) LoadSizeTable(path string) (*SizeTable, error) {
	m.mu.Lock()
	m.loadCallCount["LoadSizeTable"]++
	m.mu.Unlock()

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.loadError != nil {
		return nil, m.loadError
	}

	if m.sizeTable == nil {
		return nil, fmt.Errorf("size table not configured in mock")
	}

	return m.sizeTable, nil
}

// GetMonsterByID retrieves a monster by ID (helper for tests)
func (m *MockDatabaseLoader) GetMonsterByID(id int) (*Monster, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	monster, exists := m.monsters[id]
	return monster, exists
}

// GetItemByID retrieves an item by ID (helper for tests)
func (m *MockDatabaseLoader) GetItemByID(id int) (*Item, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, exists := m.items[id]
	return item, exists
}

// Reset clears all mock data
func (m *MockDatabaseLoader) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.monsters = make(map[int]*Monster)
	m.items = make(map[int]*Item)
	m.elementTable = nil
	m.sizeTable = nil
	m.loadError = nil
	m.loadCallCount = make(map[string]int)
}

// NewDefaultElementTable creates a basic element table for testing
func NewDefaultElementTable() *ElementTable {
	return &ElementTable{
		Modifiers: map[string]map[string][]float64{
			"Neutral": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Water":   {1.0, 1.0, 1.0, 1.0},
				"Earth":   {1.0, 1.0, 1.0, 1.0},
				"Fire":    {1.0, 1.0, 1.0, 1.0},
				"Wind":    {1.0, 1.0, 1.0, 1.0},
				"Poison":  {1.0, 1.0, 1.0, 1.0},
				"Holy":    {1.0, 1.0, 1.0, 1.0},
				"Dark":    {1.0, 1.0, 1.0, 1.0},
				"Ghost":   {0.0, 0.0, 0.0, 0.0},
				"Undead":  {1.0, 1.0, 1.0, 1.0},
			},
			"Fire": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Water":   {0.5, 0.25, 0.0, 0.0},
				"Earth":   {1.5, 1.75, 2.0, 2.0},
				"Fire":    {0.25, 0.0, 0.0, 0.0},
				"Wind":    {0.5, 0.5, 0.5, 0.5},
			},
			"Water": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Water":   {0.25, 0.0, 0.0, 0.0},
				"Earth":   {0.5, 0.5, 0.5, 0.5},
				"Fire":    {1.5, 1.75, 2.0, 2.0},
				"Wind":    {0.5, 0.25, 0.0, 0.0},
			},
			"Earth": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Water":   {0.5, 0.25, 0.0, 0.0},
				"Earth":   {0.25, 0.0, 0.0, 0.0},
				"Fire":    {0.5, 0.5, 0.5, 0.5},
				"Wind":    {1.5, 1.75, 2.0, 2.0},
			},
			"Wind": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Water":   {1.5, 1.75, 2.0, 2.0},
				"Earth":   {0.5, 0.25, 0.0, 0.0},
				"Fire":    {0.5, 0.5, 0.5, 0.5},
				"Wind":    {0.25, 0.0, 0.0, 0.0},
			},
			"Holy": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Holy":    {0.5, 0.5, 0.5, 0.5},
				"Dark":    {1.25, 1.5, 1.75, 2.0},
				"Undead":  {1.5, 1.75, 2.0, 2.0},
			},
			"Dark": {
				"Neutral": {1.0, 1.0, 1.0, 1.0},
				"Holy":    {1.5, 1.75, 2.0, 2.0},
				"Dark":    {0.25, 0.0, 0.0, 0.0},
				"Undead":  {0.5, 0.5, 0.5, 0.5},
			},
		},
	}
}

// NewDefaultSizeTable creates a basic size table for testing
func NewDefaultSizeTable() *SizeTable {
	return &SizeTable{
		Modifiers: map[string]map[string]float64{
			"Dagger": {
				"Small":  1.0,
				"Medium": 0.75,
				"Large":  0.5,
			},
			"Sword": {
				"Small":  0.75,
				"Medium": 1.0,
				"Large":  0.75,
			},
			"TwoHandSword": {
				"Small":  0.75,
				"Medium": 0.75,
				"Large":  1.0,
			},
			"Spear": {
				"Small":  0.75,
				"Medium": 0.75,
				"Large":  1.0,
			},
			"TwoHandSpear": {
				"Small":  0.75,
				"Medium": 0.75,
				"Large":  1.0,
			},
			"Axe": {
				"Small":  0.5,
				"Medium": 0.75,
				"Large":  1.0,
			},
			"TwoHandAxe": {
				"Small":  0.5,
				"Medium": 0.75,
				"Large":  1.0,
			},
			"Mace": {
				"Small":  0.75,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"TwoHandMace": {
				"Small":  0.75,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"Staff": {
				"Small":  1.0,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"Bow": {
				"Small":  1.0,
				"Medium": 1.0,
				"Large":  0.75,
			},
			"Knuckle": {
				"Small":  1.0,
				"Medium": 0.75,
				"Large":  0.5,
			},
			"Musical": {
				"Small":  0.75,
				"Medium": 1.0,
				"Large":  0.75,
			},
			"Whip": {
				"Small":  0.75,
				"Medium": 1.0,
				"Large":  0.5,
			},
			"Book": {
				"Small":  1.0,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"Katar": {
				"Small":  1.0,
				"Medium": 0.75,
				"Large":  0.75,
			},
			"Revolver": {
				"Small":  1.0,
				"Medium": 1.0,
				"Large":  0.75,
			},
			"Rifle": {
				"Small":  0.75,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"Gatling": {
				"Small":  0.75,
				"Medium": 0.75,
				"Large":  1.0,
			},
			"Shotgun": {
				"Small":  1.0,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"Grenade": {
				"Small":  1.0,
				"Medium": 1.0,
				"Large":  1.0,
			},
			"Huuma": {
				"Small":  0.75,
				"Medium": 0.75,
				"Large":  1.0,
			},
		},
	}
}
