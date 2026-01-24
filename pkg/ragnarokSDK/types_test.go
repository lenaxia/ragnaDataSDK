package ragnarokSDK

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// JSON Serialization Tests
// =============================================================================

// TestMonsterInfo_JSONSerialization tests that MonsterInfo can be marshaled
// to JSON and unmarshaled back without data loss.
func TestMonsterInfo_JSONSerialization(t *testing.T) {
	// Create a sample MonsterInfo
	monster := MonsterInfo{
		ID:           1002,
		AegisName:    "PORING",
		Name:         "Poring",
		Level:        1,
		HP:           50,
		SP:           0,
		BaseExp:      10,
		JobExp:       5,
		ATK:          7,
		ATK2:         10,
		DEF:          0,
		MDEF:         5,
		STR:          1,
		AGI:          1,
		VIT:          1,
		INT:          1,
		DEX:          6,
		LUK:          30,
		AttackRange:  1,
		ChaseRange:   10,
		Size:         "Medium",
		Race:         "Plant",
		Element:      "Water",
		ElementLevel: 1,
		IsAggressive: false,
		CanAssist:    false,
		IsBoss:       false,
		IsPlant:      true,
		WalkSpeed:    400,
		AttackDelay:  1872,
		Drops: []ItemDrop{
			{ItemID: 909, ItemName: "Jellopy", Rate: 0.70, Amount: 1},
			{ItemID: 938, ItemName: "Sticky Mucus", Rate: 0.40, Amount: 1},
		},
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(monster)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("MonsterInfo JSON: %s", string(jsonData))

	// Unmarshal back to MonsterInfo
	var decoded MonsterInfo
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, monster.ID, decoded.ID, "ID should match")
	assert.Equal(t, monster.AegisName, decoded.AegisName, "AegisName should match")
	assert.Equal(t, monster.Name, decoded.Name, "Name should match")
	assert.Equal(t, monster.Level, decoded.Level, "Level should match")
	assert.Equal(t, monster.HP, decoded.HP, "HP should match")
	assert.Equal(t, monster.Element, decoded.Element, "Element should match")
	assert.Equal(t, monster.IsAggressive, decoded.IsAggressive, "IsAggressive should match")
	assert.Len(t, decoded.Drops, 2, "Drops length should match")

	// Verify drop data
	if len(decoded.Drops) > 0 {
		assert.Equal(t, monster.Drops[0].ItemID, decoded.Drops[0].ItemID, "First drop ItemID should match")
		assert.Equal(t, monster.Drops[0].Rate, decoded.Drops[0].Rate, "First drop Rate should match")
	}
}

// TestItemInfo_Weapon_JSONSerialization tests that ItemInfo (weapon) can be marshaled
// to JSON and unmarshaled back without data loss.
func TestItemInfo_Weapon_JSONSerialization(t *testing.T) {
	// Create a sample ItemInfo (weapon)
	item := ItemInfo{
		ID:            1201,
		AegisName:     "Knife",
		Name:          "Knife",
		Type:          "Weapon",
		SubType:       "Dagger",
		Buy:           50,
		Sell:          25,
		Weight:        400,
		ATK:           17,
		Range:         1,
		Slots:         3,
		WeaponLevel:   1,
		EquipLevelMin: 0,
		Refineable:    true,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(item)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("ItemInfo JSON: %s", string(jsonData))

	// Unmarshal back to ItemInfo
	var decoded ItemInfo
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, item.ID, decoded.ID, "ID should match")
	assert.Equal(t, item.AegisName, decoded.AegisName, "AegisName should match")
	assert.Equal(t, item.Name, decoded.Name, "Name should match")
	assert.Equal(t, item.Type, decoded.Type, "Type should match")
	assert.Equal(t, item.SubType, decoded.SubType, "SubType should match")
	assert.Equal(t, item.ATK, decoded.ATK, "ATK should match")
	assert.Equal(t, item.Weight, decoded.Weight, "Weight should match")
	assert.Equal(t, item.Refineable, decoded.Refineable, "Refineable should match")
}

// TestCharacterInput_JSONSerialization tests that CharacterInput can be marshaled
// to JSON and unmarshaled back without data loss.
func TestCharacterInput_JSONSerialization(t *testing.T) {
	// Create a sample CharacterInput
	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1200,
		Equipment: EquipmentInput{
			Weapon: &ItemInput{
				ID:         1104,
				Name:       "Falchion",
				Refinement: 4,
			},
		},
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(char)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("CharacterInput JSON: %s", string(jsonData))

	// Unmarshal back to CharacterInput
	var decoded CharacterInput
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, char.BaseLevel, decoded.BaseLevel, "BaseLevel should match")
	assert.Equal(t, char.JobLevel, decoded.JobLevel, "JobLevel should match")
	assert.Equal(t, char.JobClass, decoded.JobClass, "JobClass should match")
	assert.Equal(t, char.STR, decoded.STR, "STR should match")
	assert.Equal(t, char.MaxHP, decoded.MaxHP, "MaxHP should match")

	// Verify equipment
	require.NotNil(t, decoded.Equipment.Weapon, "Weapon should not be nil")
	assert.Equal(t, char.Equipment.Weapon.ID, decoded.Equipment.Weapon.ID, "Weapon ID should match")
	assert.Equal(t, char.Equipment.Weapon.Refinement, decoded.Equipment.Weapon.Refinement, "Weapon Refinement should match")
}

// TestMatchupResult_JSONSerialization tests that MatchupResult can be marshaled
// to JSON and unmarshaled back without data loss.
func TestMatchupResult_JSONSerialization(t *testing.T) {
	// Create a sample MatchupResult
	result := MatchupResult{
		MonsterID:   1002,
		MonsterName: "Poring",
		PlayerDamage: DamageRange{
			Min:     45,
			Max:     55,
			Average: 50.0,
		},
		PlayerCritDamage: DamageRange{
			Min:     63,
			Max:     77,
			Average: 70.0,
		},
		MonsterDamage: DamageRange{
			Min:     1,
			Max:     5,
			Average: 3.0,
		},
		PlayerHitRate:     0.95,
		PlayerFleeRate:    0.85,
		PlayerCritRate:    0.10,
		MonsterHitRate:    0.30,
		MonsterFleeRate:   0.05,
		TimeToKill:        5.2,
		HitsToKill:        1,
		ActualHits:        1.05,
		EffectiveDamage:   52.0,
		SurvivalRate:      0.99,
		TimeUntilDeath:    400.0,
		HitsToTakeDeath:   400,
		ExpectedHitsTaken: 0.26,
		SuccessRate:       0.94,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(result)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("MatchupResult JSON: %s", string(jsonData))

	// Unmarshal back to MatchupResult
	var decoded MatchupResult
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, result.MonsterID, decoded.MonsterID, "MonsterID should match")
	assert.Equal(t, result.MonsterName, decoded.MonsterName, "MonsterName should match")
	assert.Equal(t, result.PlayerDamage.Min, decoded.PlayerDamage.Min, "PlayerDamage Min should match")
	assert.Equal(t, result.PlayerHitRate, decoded.PlayerHitRate, "PlayerHitRate should match")
	assert.Equal(t, result.TimeToKill, decoded.TimeToKill, "TimeToKill should match")
	assert.Equal(t, result.SuccessRate, decoded.SuccessRate, "SuccessRate should match")
}

// TestMonsterSearchQuery_JSONSerialization tests that MonsterSearchQuery can be marshaled
// to JSON and unmarshaled back without data loss.
func TestMonsterSearchQuery_JSONSerialization(t *testing.T) {
	// Create a sample MonsterSearchQuery with all fields
	aggressive := true
	query := MonsterSearchQuery{
		NameContains: "por",
		MinLevel:     1,
		MaxLevel:     10,
		Elements:     []string{"Fire", "Water"},
		Races:        []string{"Demon"},
		Sizes:        []string{"Small"},
		MinBaseExp:   10,
		MaxBaseExp:   100,
		IsAggressive: &aggressive,
		Limit:        20,
		Offset:       0,
		SortBy:       "level",
		SortOrder:    "asc",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(query)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("MonsterSearchQuery JSON: %s", string(jsonData))

	// Unmarshal back to MonsterSearchQuery
	var decoded MonsterSearchQuery
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, query.NameContains, decoded.NameContains, "NameContains should match")
	assert.Equal(t, query.MinLevel, decoded.MinLevel, "MinLevel should match")
	assert.Equal(t, query.MaxLevel, decoded.MaxLevel, "MaxLevel should match")
	assert.Equal(t, query.Elements, decoded.Elements, "Elements should match")
	assert.Equal(t, query.Limit, decoded.Limit, "Limit should match")
	assert.Equal(t, query.SortBy, decoded.SortBy, "SortBy should match")
	require.NotNil(t, decoded.IsAggressive, "IsAggressive should not be nil")
	assert.Equal(t, *query.IsAggressive, *decoded.IsAggressive, "IsAggressive value should match")
}

// TestConfig_Complete_JSONSerialization tests that Config can be marshaled
// to JSON and unmarshaled back without data loss.
func TestConfig_Complete_JSONSerialization(t *testing.T) {
	// Create a sample Config
	config := Config{
		RathenaDBPath: "/path/to/rathena/db",
		Mode:          FormulaModeRenewal,
		Region:        "iro",
		Cache: CacheConfig{
			Enabled:    true,
			MaxSize:    1000,
			DefaultTTL: 300000000000, // 5 minutes in nanoseconds
		},
		DamageVariance: 0.05,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(config)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("Config JSON: %s", string(jsonData))

	// Unmarshal back to Config
	var decoded Config
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, config.RathenaDBPath, decoded.RathenaDBPath, "RathenaDBPath should match")
	assert.Equal(t, config.Mode, decoded.Mode, "Mode should match")
	assert.Equal(t, config.Region, decoded.Region, "Region should match")
	assert.Equal(t, config.Cache.Enabled, decoded.Cache.Enabled, "Cache.Enabled should match")
	assert.Equal(t, config.DamageVariance, decoded.DamageVariance, "DamageVariance should match")
}

// TestSuitableMonster_JSONSerialization tests that SuitableMonster can be marshaled
// to JSON and unmarshaled back without data loss.
func TestSuitableMonster_JSONSerialization(t *testing.T) {
	// Create a sample SuitableMonster
	suitable := SuitableMonster{
		Monster: MonsterInfo{
			ID:      1002,
			Name:    "Poring",
			Level:   1,
			BaseExp: 10,
		},
		Matchup: MatchupResult{
			MonsterID:   1002,
			MonsterName: "Poring",
			TimeToKill:  5.2,
			SuccessRate: 0.94,
		},
		Efficiency:   1.8,
		ExpPerSecond: 1.92,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(suitable)
	require.NoError(t, err, "marshaling should succeed")
	require.NotEmpty(t, jsonData, "JSON data should not be empty")

	// Verify JSON structure
	t.Logf("SuitableMonster JSON: %s", string(jsonData))

	// Unmarshal back to SuitableMonster
	var decoded SuitableMonster
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err, "unmarshaling should succeed")

	// Verify critical fields
	assert.Equal(t, suitable.Monster.ID, decoded.Monster.ID, "Monster.ID should match")
	assert.Equal(t, suitable.Monster.Name, decoded.Monster.Name, "Monster.Name should match")
	assert.Equal(t, suitable.Matchup.TimeToKill, decoded.Matchup.TimeToKill, "Matchup.TimeToKill should match")
	assert.Equal(t, suitable.Efficiency, decoded.Efficiency, "Efficiency should match")
	assert.Equal(t, suitable.ExpPerSecond, decoded.ExpPerSecond, "ExpPerSecond should match")
}

// =============================================================================
// Zero Value Tests
// =============================================================================

// TestMonsterInfo_ZeroValue tests that zero value MonsterInfo can be serialized
func TestMonsterInfo_ZeroValue(t *testing.T) {
	var monster MonsterInfo

	// Should be able to marshal zero value
	jsonData, err := json.Marshal(monster)
	require.NoError(t, err)

	// Should be able to unmarshal back
	var decoded MonsterInfo
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)

	// Zero values should match
	assert.Equal(t, 0, decoded.ID)
	assert.Equal(t, "", decoded.Name)
	assert.Equal(t, false, decoded.IsAggressive)
}

// TestItemInfo_ZeroValue tests that zero value ItemInfo can be serialized
func TestItemInfo_ZeroValue(t *testing.T) {
	var item ItemInfo

	// Should be able to marshal zero value
	jsonData, err := json.Marshal(item)
	require.NoError(t, err)

	// Should be able to unmarshal back
	var decoded ItemInfo
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)

	// Zero values should match
	assert.Equal(t, 0, decoded.ID)
	assert.Equal(t, "", decoded.Name)
	assert.Equal(t, false, decoded.Refineable)
}

// =============================================================================
// Omitempty Field Tests
// =============================================================================

// TestMonsterInfo_OmitEmpty tests that omitempty fields are not included when empty
func TestMonsterInfo_OmitEmpty(t *testing.T) {
	monster := MonsterInfo{
		ID:    1002,
		Name:  "Poring",
		Level: 1,
		// MvpExp is omitempty and should not appear in JSON when 0
		// Drops is omitempty and should not appear when nil/empty
	}

	jsonData, err := json.Marshal(monster)
	require.NoError(t, err)

	jsonStr := string(jsonData)
	t.Logf("JSON with omitempty: %s", jsonStr)

	// Verify omitempty fields are not present
	assert.NotContains(t, jsonStr, "mvp_exp", "mvp_exp should be omitted when zero")
	assert.NotContains(t, jsonStr, "drops", "drops should be omitted when empty")
}

// TestItemInfo_OmitEmpty tests that omitempty fields are not included when empty
func TestItemInfo_OmitEmpty(t *testing.T) {
	item := ItemInfo{
		ID:   1201,
		Name: "Knife",
		Type: "Weapon",
		// SubType is omitempty
		// ATK is omitempty
	}

	jsonData, err := json.Marshal(item)
	require.NoError(t, err)

	jsonStr := string(jsonData)
	t.Logf("JSON with omitempty: %s", jsonStr)

	// Verify omitempty fields are not present when zero
	assert.NotContains(t, jsonStr, "atk", "atk should be omitted when zero")
}
