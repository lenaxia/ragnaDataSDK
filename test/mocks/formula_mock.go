package mocks

import (
	"sync"
)

// CharacterState represents character stats for formula calculations
type CharacterState struct {
	BaseLevel int
	JobLevel  int
	STR       int
	AGI       int
	VIT       int
	INT       int
	DEX       int
	LUK       int
}

// EquipmentSet represents all equipped items
type EquipmentSet struct {
	Weapon     *Item
	OffHand    *Item
	Armor      *Item
	Garment    *Item
	Shoes      *Item
	Accessory1 *Item
	Accessory2 *Item
	HeadTop    *Item
	HeadMid    *Item
	HeadLow    *Item
}

// CombatStats represents calculated combat statistics
type CombatStats struct {
	ATK     int
	MATK    int
	DEF     int
	MDEF    int
	HIT     int
	FLEE    int
	CRIT    int
	ASPD    float64
	Element string
	Race    string
	Size    string
}

// DamageRange represents damage output
type DamageRange struct {
	Min     int
	Max     int
	Average float64
}

// MonsterInfo represents monster data for combat calculations
type MonsterInfo struct {
	ID           int
	Level        int
	HP           int
	ATK1         int
	ATK2         int
	DEF          int
	MDEF         int
	Element      string
	ElementLevel int
	Size         string
	Race         string
	FLEE         int
	HIT          int
}

// MatchupResult represents analysis result
type MatchupResult struct {
	PlayerDamage   DamageRange
	MonsterDamage  DamageRange
	HitRate        float64
	FleeRate       float64
	CritRate       float64
	HitsToKill     int
	TimeToKill     float64
	PlayerSurvival float64
	SuccessRate    float64
}

// MockFormulaProvider provides configurable formula calculations for testing
type MockFormulaProvider struct {
	mu sync.RWMutex

	// Configuration
	region string
	mode   string

	// Preconfigured return values
	atkValue        int
	matkValue       int
	defValue        int
	mdefValue       int
	fleeValue       int
	hitValue        int
	critValue       int
	aspdValue       float64
	elementModifier float64
	sizeModifier    float64
	raceModifier    float64
	physicalDamage  DamageRange
	magicalDamage   DamageRange
	hitRate         float64
	critRate        float64
	successRate     float64

	// Call tracking
	callCount map[string]int
	callArgs  map[string][]interface{}
}

// NewMockFormulaProvider creates a new mock formula provider
func NewMockFormulaProvider(region, mode string) *MockFormulaProvider {
	return &MockFormulaProvider{
		region:          region,
		mode:            mode,
		callCount:       make(map[string]int),
		callArgs:        make(map[string][]interface{}),
		elementModifier: 1.0,
		sizeModifier:    1.0,
		raceModifier:    1.0,
		hitRate:         0.95,
		critRate:        0.05,
		successRate:     0.80,
	}
}

// Region returns the configured region
func (m *MockFormulaProvider) Region() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.region
}

// Mode returns the configured mode
func (m *MockFormulaProvider) Mode() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mode
}

// SetATK configures the ATK return value
func (m *MockFormulaProvider) SetATK(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.atkValue = value
}

// SetMATK configures the MATK return value
func (m *MockFormulaProvider) SetMATK(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.matkValue = value
}

// SetDEF configures the DEF return value
func (m *MockFormulaProvider) SetDEF(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.defValue = value
}

// SetMDEF configures the MDEF return value
func (m *MockFormulaProvider) SetMDEF(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mdefValue = value
}

// SetFLEE configures the FLEE return value
func (m *MockFormulaProvider) SetFLEE(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fleeValue = value
}

// SetHIT configures the HIT return value
func (m *MockFormulaProvider) SetHIT(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hitValue = value
}

// SetCRIT configures the CRIT return value
func (m *MockFormulaProvider) SetCRIT(value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.critValue = value
}

// SetASPD configures the ASPD return value
func (m *MockFormulaProvider) SetASPD(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.aspdValue = value
}

// SetElementModifier configures the element modifier return value
func (m *MockFormulaProvider) SetElementModifier(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.elementModifier = value
}

// SetSizeModifier configures the size modifier return value
func (m *MockFormulaProvider) SetSizeModifier(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sizeModifier = value
}

// SetRaceModifier configures the race modifier return value
func (m *MockFormulaProvider) SetRaceModifier(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.raceModifier = value
}

// SetPhysicalDamage configures the physical damage return value
func (m *MockFormulaProvider) SetPhysicalDamage(damage DamageRange) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.physicalDamage = damage
}

// SetMagicalDamage configures the magical damage return value
func (m *MockFormulaProvider) SetMagicalDamage(damage DamageRange) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.magicalDamage = damage
}

// SetHitRate configures the hit rate return value
func (m *MockFormulaProvider) SetHitRate(rate float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hitRate = rate
}

// SetCritRate configures the crit rate return value
func (m *MockFormulaProvider) SetCritRate(rate float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.critRate = rate
}

// SetSuccessRate configures the success rate return value
func (m *MockFormulaProvider) SetSuccessRate(rate float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.successRate = rate
}

// GetCallCount returns the number of times a method was called
func (m *MockFormulaProvider) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.callCount[method]
}

// GetCallArgs returns the arguments from the last call to a method
func (m *MockFormulaProvider) GetCallArgs(method string) []interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.callArgs[method]
}

// Reset clears all call tracking and resets to defaults
func (m *MockFormulaProvider) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount = make(map[string]int)
	m.callArgs = make(map[string][]interface{})
	m.elementModifier = 1.0
	m.sizeModifier = 1.0
	m.raceModifier = 1.0
	m.hitRate = 0.95
	m.critRate = 0.05
	m.successRate = 0.80
}

// trackCall records a method call
func (m *MockFormulaProvider) trackCall(method string, args ...interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount[method]++
	m.callArgs[method] = args
}

// CalculateATK implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateATK(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateATK", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.atkValue
}

// CalculateMATK implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateMATK(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateMATK", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.matkValue
}

// CalculateDEF implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateDEF(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateDEF", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.defValue
}

// CalculateMDEF implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateMDEF(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateMDEF", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mdefValue
}

// CalculateFLEE implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateFLEE(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateFLEE", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.fleeValue
}

// CalculateHIT implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateHIT(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateHIT", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.hitValue
}

// CalculateCRIT implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateCRIT(char *CharacterState, equipment *EquipmentSet) int {
	m.trackCall("CalculateCRIT", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.critValue
}

// CalculateASPD implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateASPD(char *CharacterState, equipment *EquipmentSet) float64 {
	m.trackCall("CalculateASPD", char, equipment)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.aspdValue
}

// GetElementModifier implements FormulaProvider interface
func (m *MockFormulaProvider) GetElementModifier(attackElement string, defenseElement string, defenseLevel int) float64 {
	m.trackCall("GetElementModifier", attackElement, defenseElement, defenseLevel)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.elementModifier
}

// GetSizeModifier implements FormulaProvider interface
func (m *MockFormulaProvider) GetSizeModifier(weaponType string, targetSize string) float64 {
	m.trackCall("GetSizeModifier", weaponType, targetSize)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sizeModifier
}

// GetRaceModifier implements FormulaProvider interface
func (m *MockFormulaProvider) GetRaceModifier(attackerRace string, defenderRace string) float64 {
	m.trackCall("GetRaceModifier", attackerRace, defenderRace)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.raceModifier
}

// CalculatePhysicalDamage implements FormulaProvider interface
func (m *MockFormulaProvider) CalculatePhysicalDamage(
	attackerStats *CombatStats,
	defenderStats *CombatStats,
	monster *MonsterInfo,
) DamageRange {
	m.trackCall("CalculatePhysicalDamage", attackerStats, defenderStats, monster)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.physicalDamage
}

// CalculateMagicalDamage implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateMagicalDamage(
	attackerStats *CombatStats,
	defenderStats *CombatStats,
	monster *MonsterInfo,
) DamageRange {
	m.trackCall("CalculateMagicalDamage", attackerStats, defenderStats, monster)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.magicalDamage
}

// CalculateHitRate implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateHitRate(attackerHIT int, defenderFLEE int) float64 {
	m.trackCall("CalculateHitRate", attackerHIT, defenderFLEE)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.hitRate
}

// CalculateCritRate implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateCritRate(attackerCRIT int, defenderLUK int) float64 {
	m.trackCall("CalculateCritRate", attackerCRIT, defenderLUK)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.critRate
}

// CalculateSuccessRate implements FormulaProvider interface
func (m *MockFormulaProvider) CalculateSuccessRate(result *MatchupResult) float64 {
	m.trackCall("CalculateSuccessRate", result)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.successRate
}
