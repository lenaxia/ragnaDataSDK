// Package embeddings provides vector embedding text generation for Ragnarok Online game data.
//
// This package generates rich, natural language descriptions of structured game data
// (monsters, items, combat results) optimized for embedding models like OpenAI's text-embedding-3.
//
// The generated text is designed for semantic search and LLM consumption via RAG patterns.
//
// Example:
//
//	sdk, _ := ragnarokSDK.NewSDK(config)
//	generator := embeddings.NewGenerator(sdk)
//
//	// Generate embedding text for a monster
//	text, _ := generator.MonsterEmbeddingText(1002, ragnarokSDK.FormulaModeRenewal, nil)
//	// text: "Poring (ID: 1002) - Level 1 Monster\n\nType: Small plant-type creature..."
//
//	// Use with external embedding service
//	embedding := openai.CreateEmbedding(text)
//	vectorDB.Insert("monster_1002", embedding, metadata)
package embeddings

import (
	"fmt"
	"strings"

	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
)

// Generator creates embedding-ready text from SDK data.
// All methods are thread-safe and can be called concurrently.
type Generator struct {
	sdk *ragnarokSDK.SDK
}

// NewGenerator creates a new embedding text generator.
// The provided SDK must be initialized and ready for use.
func NewGenerator(sdk *ragnarokSDK.SDK) *Generator {
	return &Generator{
		sdk: sdk,
	}
}

// MonsterEmbeddingText generates embedding-ready text for a monster.
//
// The generated text contains:
//   - Identity: Name, ID, level, type
//   - Stats: HP, ATK, DEF with semantic qualifiers ("tanky", "high threat")
//   - Characteristics: Element, race, size, behavior
//   - Drops: Top drops with rates and qualifiers
//   - Spawns: Primary spawn locations
//   - Usage context: Difficulty tier, farming value, strategic notes
//
// Parameters:
//   - monsterID: The monster ID (from mob_db.yml)
//   - mode: Formula mode (Renewal or Classic)
//   - options: Optional configuration (nil for defaults)
//
// Example:
//
//	text, err := generator.MonsterEmbeddingText(1002, ragnarokSDK.FormulaModeRenewal, nil)
//	if err != nil {
//	    // Handle error
//	}
//	// Use text with embedding service
//
// Returns:
//   - Rich natural language description optimized for embeddings
//   - Error if monster not found or invalid parameters
func (g *Generator) MonsterEmbeddingText(monsterID int, mode ragnarokSDK.FormulaMode, options *MonsterEmbeddingOptions) (string, error) {
	// Apply defaults
	opts := g.applyMonsterDefaults(options)

	// Fetch monster data
	monster, err := g.sdk.GetMonsterByID(monsterID, mode)
	if err != nil {
		return "", fmt.Errorf("failed to get monster %d: %w", monsterID, err)
	}

	// Generate text based on verbosity
	switch opts.Verbosity {
	case VerbosityMinimal:
		return g.generateMinimalMonsterText(monster, opts), nil
	case VerbosityDetailed:
		return g.generateDetailedMonsterText(monster, opts), nil
	case VerbosityMaximum:
		return g.generateMaximumMonsterText(monster, opts), nil
	default: // VerbosityStandard
		return g.generateStandardMonsterText(monster, opts), nil
	}
}

// generateMinimalMonsterText creates ~200 token compact description
func (g *Generator) generateMinimalMonsterText(monster *ragnarokSDK.MonsterInfo, opts *MonsterEmbeddingOptions) string {
	_ = opts // Reserved for future minimal-specific options
	var b strings.Builder

	// Header
	fmt.Fprintf(&b, "%s (ID: %d) - Level %d Monster\n\n", monster.Name, monster.ID, monster.Level)

	// Basic type
	fmt.Fprintf(&b, "Type: %s %s-type %s element creature.\n\n",
		strings.ToLower(monster.Size),
		strings.ToLower(monster.Race),
		strings.ToLower(monster.Element))

	// Core stats
	fmt.Fprintf(&b, "Stats: %d HP, %d-%d ATK, %d DEF\n\n",
		monster.HP, monster.ATK, monster.ATK2, monster.DEF)

	// Difficulty
	difficulty := calculateDifficultyTier(monster)
	fmt.Fprintf(&b, "Difficulty: %s\n", difficulty)

	return b.String()
}

// generateStandardMonsterText creates ~500 token balanced description (default)
func (g *Generator) generateStandardMonsterText(monster *ragnarokSDK.MonsterInfo, opts *MonsterEmbeddingOptions) string {
	var b strings.Builder

	// ===== Header =====
	fmt.Fprintf(&b, "%s (ID: %d) - Level %d Monster\n\n", monster.Name, monster.ID, monster.Level)

	// ===== Type Classification =====
	fmt.Fprintf(&b, "Type: %s %s-type creature with %s element (level %d).\n\n",
		capitalizeFirst(monster.Size),
		strings.ToLower(monster.Race),
		strings.ToLower(monster.Element),
		monster.ElementLevel)

	// ===== Stats Profile =====
	b.WriteString("Stats Profile:\n")
	fmt.Fprintf(&b, "- Health: %s HP %s\n",
		formatNumber(monster.HP),
		hpQualifier(monster.HP, monster.Level))
	fmt.Fprintf(&b, "- Attack: %d-%d damage %s\n",
		monster.ATK,
		monster.ATK2,
		atkQualifier(monster.ATK, monster.Level))
	fmt.Fprintf(&b, "- Defense: %d DEF %s\n",
		monster.DEF,
		defQualifier(monster.DEF))
	fmt.Fprintf(&b, "- Magic Defense: %d MDEF\n",
		monster.MDEF)
	fmt.Fprintf(&b, "- Primary Stats: %d STR, %d AGI, %d DEX, %d LUK\n\n",
		monster.STR, monster.AGI, monster.DEX, monster.LUK)

	// ===== Combat Characteristics =====
	b.WriteString("Combat Characteristics:\n")
	fmt.Fprintf(&b, "- %s\n", aggroDescription(monster.IsAggressive))
	fmt.Fprintf(&b, "- %s\n", assistDescription(monster.CanAssist))
	fmt.Fprintf(&b, "- %s size\n", capitalizeFirst(monster.Size))
	fmt.Fprintf(&b, "- %s element: %s\n\n",
		capitalizeFirst(monster.Element),
		elementWeakness(monster.Element))

	// ===== Drops (if enabled) =====
	if opts.IncludeDrops && len(monster.Drops) > 0 {
		b.WriteString("Drops:\n")
		maxDrops := min(opts.MaxDrops, len(monster.Drops))
		for i := 0; i < maxDrops; i++ {
			drop := monster.Drops[i]
			fmt.Fprintf(&b, "- %s: %.1f%% drop rate %s\n",
				drop.ItemName,
				drop.Rate*100,
				dropQualifier(drop.Rate))
		}
		b.WriteString("\n")
	}

	// ===== Experience =====
	b.WriteString("Experience:\n")
	fmt.Fprintf(&b, "- Base EXP: %s %s\n",
		formatNumber(monster.BaseExp),
		expQualifier(monster.BaseExp, monster.Level))
	fmt.Fprintf(&b, "- Job EXP: %s %s\n\n",
		formatNumber(monster.JobExp),
		expQualifier(monster.JobExp, monster.Level))

	// ===== Usage Context (if enabled) =====
	if opts.IncludeUsage {
		difficulty := calculateDifficultyTier(monster)
		farmingValue := calculateFarmingValue(monster)

		b.WriteString("Usage Context:\n")
		fmt.Fprintf(&b, "%s\n\n", generateUsageContext(monster, difficulty, farmingValue))

		fmt.Fprintf(&b, "Difficulty: %s\n", difficulty)
		fmt.Fprintf(&b, "Farming Value: %s\n", farmingValue)
	}

	return b.String()
}

// generateDetailedMonsterText creates ~1000 token comprehensive description
func (g *Generator) generateDetailedMonsterText(monster *ragnarokSDK.MonsterInfo, opts *MonsterEmbeddingOptions) string {
	// Start with standard text
	text := g.generateStandardMonsterText(monster, opts)

	// Add spawn information if enabled
	if opts.IncludeSpawns {
		text += g.generateSpawnSection(monster, opts.MaxSpawns)
	}

	// Add detailed behavioral notes
	text += g.generateBehavioralSection(monster)

	// Add element interactions
	text += g.generateElementSection(monster)

	return text
}

// generateMaximumMonsterText creates ~2000 token exhaustive description
func (g *Generator) generateMaximumMonsterText(monster *ragnarokSDK.MonsterInfo, opts *MonsterEmbeddingOptions) string {
	// Start with detailed text
	text := g.generateDetailedMonsterText(monster, opts)

	// Add all remaining drops
	if len(monster.Drops) > opts.MaxDrops {
		text += g.generateAllDropsSection(monster, opts.MaxDrops)
	}

	// Add strategic notes
	text += g.generateStrategicSection(monster)

	return text
}

// applyMonsterDefaults applies default options if nil
func (g *Generator) applyMonsterDefaults(options *MonsterEmbeddingOptions) *MonsterEmbeddingOptions {
	if options == nil {
		return &MonsterEmbeddingOptions{
			Verbosity:     VerbosityStandard,
			IncludeDrops:  true,
			IncludeSpawns: false,
			IncludeUsage:  true,
			MaxDrops:      5,
			MaxSpawns:     3,
		}
	}

	// Apply field defaults if zero values
	if options.MaxDrops == 0 {
		options.MaxDrops = 5
	}
	if options.MaxSpawns == 0 {
		options.MaxSpawns = 3
	}

	return options
}

// Helper function to get minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
