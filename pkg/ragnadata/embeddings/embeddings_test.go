package embeddings_test

import (
	"testing"

	"github.com/lenaxia/ragnaDataSDK/pkg/ragnadata"
	"github.com/lenaxia/ragnaDataSDK/pkg/ragnadata/embeddings"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGenerator(t *testing.T) {
	// Create SDK with test fixtures
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	// Create generator
	generator := embeddings.NewGenerator(sdk)
	assert.NotNil(t, generator)
}

func TestMonsterEmbeddingText_Minimal(t *testing.T) {
	// Setup
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	// Test Poring (ID: 1002) with minimal verbosity
	options := &embeddings.MonsterEmbeddingOptions{
		Verbosity:    embeddings.VerbosityMinimal,
		IncludeDrops: false,
	}

	text, err := generator.MonsterEmbeddingText(1002, ragnadata.FormulaModeRenewal, options)

	// Assertions
	require.NoError(t, err)
	assert.NotEmpty(t, text)
	assert.Contains(t, text, "Poring")
	assert.Contains(t, text, "Level 1")
	assert.Contains(t, text, "Monster")

	// Should be compact
	assert.Less(t, len(text), 500, "Minimal text should be under 500 characters")

	t.Logf("Minimal embedding text:\n%s", text)
}

func TestMonsterEmbeddingText_Standard(t *testing.T) {
	// Setup
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	// Test Poring with standard verbosity (default)
	text, err := generator.MonsterEmbeddingText(1002, ragnadata.FormulaModeRenewal, nil)

	// Assertions
	require.NoError(t, err)
	assert.NotEmpty(t, text)

	// Should contain key sections
	assert.Contains(t, text, "Poring")
	assert.Contains(t, text, "Stats Profile")
	assert.Contains(t, text, "Combat Characteristics")
	assert.Contains(t, text, "Experience")

	// Check for semantic qualifiers
	assert.Contains(t, text, "durability")
	assert.Contains(t, text, "threat")

	// Check for element information
	assert.Contains(t, text, "element")

	t.Logf("Standard embedding text (%d chars):\n%s", len(text), text)
}

func TestMonsterEmbeddingText_WithDrops(t *testing.T) {
	// Setup
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	// Test with drops included
	options := &embeddings.MonsterEmbeddingOptions{
		Verbosity:    embeddings.VerbosityStandard,
		IncludeDrops: true,
		MaxDrops:     5,
	}

	text, err := generator.MonsterEmbeddingText(1002, ragnadata.FormulaModeRenewal, options)

	// Assertions
	require.NoError(t, err)
	assert.Contains(t, text, "Drops:")

	t.Logf("Embedding text with drops:\n%s", text)
}

func TestMonsterEmbeddingText_Detailed(t *testing.T) {
	// Setup
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	// Test detailed verbosity
	options := &embeddings.MonsterEmbeddingOptions{
		Verbosity:    embeddings.VerbosityDetailed,
		IncludeDrops: true,
		MaxDrops:     10,
	}

	text, err := generator.MonsterEmbeddingText(1002, ragnadata.FormulaModeRenewal, options)

	// Assertions
	require.NoError(t, err)
	assert.NotEmpty(t, text)

	// Should contain detailed sections
	assert.Contains(t, text, "Detailed Behavior")
	assert.Contains(t, text, "Elemental Interactions")

	// Should be longer than standard
	assert.Greater(t, len(text), 1000, "Detailed text should be substantial")

	t.Logf("Detailed embedding text (%d chars):\n%s", len(text), text)
}

func TestMonsterEmbeddingText_NotFound(t *testing.T) {
	// Setup
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	// Test with non-existent monster ID
	text, err := generator.MonsterEmbeddingText(999999, ragnadata.FormulaModeRenewal, nil)

	// Should error
	assert.Error(t, err)
	assert.Empty(t, text)
}

func TestMonsterEmbeddingText_MultipleMonsters(t *testing.T) {
	// Setup
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, err := ragnadata.NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	// Test multiple common monsters
	monsterIDs := []int{1002, 1007, 1113} // Poring, Fabre, Drops

	for _, id := range monsterIDs {
		text, err := generator.MonsterEmbeddingText(id, ragnadata.FormulaModeRenewal, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, text)
		assert.Contains(t, text, "Monster")

		t.Logf("Monster ID %d text length: %d characters", id, len(text))
	}
}

// Benchmark embedding text generation
func BenchmarkMonsterEmbeddingText_Minimal(b *testing.B) {
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, _ := ragnadata.NewSDK(config)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)
	options := &embeddings.MonsterEmbeddingOptions{
		Verbosity: embeddings.VerbosityMinimal,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = generator.MonsterEmbeddingText(1002, ragnadata.FormulaModeRenewal, options)
	}
}

func BenchmarkMonsterEmbeddingText_Standard(b *testing.B) {
	config := ragnadata.DefaultConfig("../../../test/fixtures")
	sdk, _ := ragnadata.NewSDK(config)
	defer sdk.Close()

	generator := embeddings.NewGenerator(sdk)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = generator.MonsterEmbeddingText(1002, ragnadata.FormulaModeRenewal, nil)
	}
}
