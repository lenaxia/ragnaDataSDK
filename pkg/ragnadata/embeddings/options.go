package embeddings

import "time"

// EmbeddingVerbosity controls the detail level of generated embedding text.
// Different verbosity levels produce different token counts, allowing
// optimization for different embedding models and context windows.
type EmbeddingVerbosity int

const (
	// VerbosityMinimal produces ~200 tokens - core facts only.
	// Best for: High-volume ingestion, token-limited models
	VerbosityMinimal EmbeddingVerbosity = iota

	// VerbosityStandard produces ~500 tokens - balanced detail (default).
	// Best for: Most use cases, good balance of detail and cost
	VerbosityStandard

	// VerbosityDetailed produces ~1000 tokens - comprehensive information.
	// Best for: Rich semantic search, detailed context
	VerbosityDetailed

	// VerbosityMaximum produces ~2000 tokens - exhaustive description.
	// Best for: Maximum semantic richness, research applications
	VerbosityMaximum
)

// MonsterEmbeddingOptions configures monster embedding text generation.
//
// All fields are optional. Nil options will use sensible defaults:
//   - Verbosity: VerbosityStandard (~500 tokens)
//   - IncludeDrops: true
//   - IncludeSpawns: false
//   - IncludeUsage: true
//   - MaxDrops: 5
//   - MaxSpawns: 3
//
// Example:
//
//	options := &embeddings.MonsterEmbeddingOptions{
//	    Verbosity: embeddings.VerbosityDetailed,
//	    IncludeDrops: true,
//	    MaxDrops: 10,
//	    IncludeSpawns: true,
//	}
type MonsterEmbeddingOptions struct {
	// Verbosity controls the detail level (Minimal/Standard/Detailed/Maximum).
	// Default: VerbosityStandard
	Verbosity EmbeddingVerbosity

	// IncludeDrops determines whether to include drop information.
	// Default: true
	IncludeDrops bool

	// IncludeSpawns determines whether to include spawn location information.
	// Default: false
	IncludeSpawns bool

	// IncludeUsage determines whether to include usage context and strategic notes.
	// Default: true
	IncludeUsage bool

	// MaxDrops limits the number of drops to include.
	// Default: 5
	MaxDrops int

	// MaxSpawns limits the number of spawn locations to include.
	// Default: 3
	MaxSpawns int
}

// ItemEmbeddingOptions configures item embedding text generation.
type ItemEmbeddingOptions struct {
	// Verbosity controls the detail level.
	// Default: VerbosityStandard
	Verbosity EmbeddingVerbosity

	// IncludeDropSources determines whether to include which monsters drop this item.
	// Default: false (can be expensive for common items)
	IncludeDropSources bool

	// IncludeUsage determines whether to include usage context and recommendations.
	// Default: true
	IncludeUsage bool

	// MaxDropSources limits the number of drop sources to include.
	// Default: 5
	MaxDropSources int
}

// MatchupEmbeddingOptions configures combat matchup embedding text generation.
type MatchupEmbeddingOptions struct {
	// Verbosity controls the detail level.
	// Default: VerbosityStandard
	Verbosity EmbeddingVerbosity

	// IncludeRecommendations determines whether to include strategic recommendations.
	// Note: This includes SDK-generated recommendations (factual risk assessment),
	// not subjective opinions.
	// Default: true
	IncludeRecommendations bool

	// IncludeAlternatives determines whether to suggest alternative targets.
	// Default: false
	IncludeAlternatives bool
}

// BatchOptions configures batch embedding text generation.
type BatchOptions struct {
	// Concurrency controls how many embeddings to generate in parallel.
	// Default: 10
	Concurrency int

	// Timeout specifies the maximum time for the entire batch operation.
	// Zero means no timeout.
	// Default: 5 minutes
	Timeout time.Duration

	// ContinueOnError determines whether to continue processing if one item fails.
	// If false, the batch operation stops at the first error.
	// Default: true
	ContinueOnError bool
}

// BatchResult contains the results of a batch embedding operation.
type BatchResult struct {
	// SuccessCount is the number of successfully generated embeddings.
	SuccessCount int

	// FailureCount is the number of failed embeddings.
	FailureCount int

	// Results contains the generated texts mapped by entity ID.
	// Format: "monster_1002" -> embedding text
	Results map[string]string

	// Errors contains any errors that occurred, mapped by entity ID.
	Errors map[string]error

	// Duration is the total time taken for the batch operation.
	Duration time.Duration
}
