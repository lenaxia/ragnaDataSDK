// Example: Generate embedding text for vector search
//
// This example demonstrates how to generate embedding-ready text from
// Ragnarok Online monster data for use with vector databases and LLMs.
//
// Usage:
//
//	go run examples/embeddings/generate_text.go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK/embeddings"
)

func main() {
	// Check if database path is provided
	dbPath := os.Getenv("RATHENA_DB_PATH")
	if dbPath == "" {
		dbPath = "./test/fixtures" // Default to test fixtures
	}

	fmt.Println("=== Ragnarok SDK Embedding Text Generator ===")
	fmt.Printf("Database path: %s\n\n", dbPath)

	// Initialize SDK
	config := ragnarokSDK.DefaultConfig(dbPath)
	sdk, err := ragnarokSDK.NewSDK(config)
	if err != nil {
		log.Fatalf("Failed to initialize SDK: %v", err)
	}
	defer sdk.Close()

	// Create embedding generator
	generator := embeddings.NewGenerator(sdk)

	// Example 1: Generate minimal embedding text for Poring
	fmt.Println("Example 1: Minimal Verbosity (Poring)")
	fmt.Println("----------------------------------------")

	minimalOptions := &embeddings.MonsterEmbeddingOptions{
		Verbosity:    embeddings.VerbosityMinimal,
		IncludeDrops: false,
	}

	text, err := generator.MonsterEmbeddingText(1002, ragnarokSDK.FormulaModeRenewal, minimalOptions)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Printf("%s\n", text)
		fmt.Printf("Character count: %d\n\n", len(text))
	}

	// Example 2: Generate standard embedding text with drops
	fmt.Println("Example 2: Standard Verbosity with Drops (Poring)")
	fmt.Println("---------------------------------------------------")

	standardOptions := &embeddings.MonsterEmbeddingOptions{
		Verbosity:    embeddings.VerbosityStandard,
		IncludeDrops: true,
		IncludeUsage: true,
		MaxDrops:     5,
	}

	text, err = generator.MonsterEmbeddingText(1002, ragnarokSDK.FormulaModeRenewal, standardOptions)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Printf("%s\n", text)
		fmt.Printf("Character count: %d\n\n", len(text))
	}

	// Example 3: Generate detailed embedding text
	fmt.Println("Example 3: Detailed Verbosity (Poring)")
	fmt.Println("---------------------------------------")

	detailedOptions := &embeddings.MonsterEmbeddingOptions{
		Verbosity:    embeddings.VerbosityDetailed,
		IncludeDrops: true,
		IncludeUsage: true,
		MaxDrops:     10,
	}

	text, err = generator.MonsterEmbeddingText(1002, ragnarokSDK.FormulaModeRenewal, detailedOptions)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Printf("%s\n", text)
		fmt.Printf("Character count: %d\n\n", len(text))
	}

	// Example 4: Generate for multiple monsters
	fmt.Println("Example 4: Multiple Monsters (Minimal)")
	fmt.Println("---------------------------------------")

	monsterIDs := []int{1002, 1007, 1113} // Poring, Fabre, Drops
	monsterNames := []string{"Poring", "Fabre", "Drops"}

	for i, id := range monsterIDs {
		text, err := generator.MonsterEmbeddingText(id, ragnarokSDK.FormulaModeRenewal, minimalOptions)
		if err != nil {
			log.Printf("Error generating text for %s: %v", monsterNames[i], err)
			continue
		}

		fmt.Printf("%s:\n%s\n", monsterNames[i], text)
		fmt.Printf("Character count: %d\n\n", len(text))
	}

	// Example 5: Simulate integration with embedding service
	fmt.Println("Example 5: Simulated Embedding Pipeline")
	fmt.Println("----------------------------------------")

	// Generate text for Poring
	embeddingText, err := generator.MonsterEmbeddingText(1002, ragnarokSDK.FormulaModeRenewal, standardOptions)
	if err != nil {
		log.Fatalf("Failed to generate embedding text: %v", err)
	}

	// In a real application, you would:
	// 1. Send this text to an embedding service (OpenAI, Cohere, etc.)
	// 2. Receive back a vector (e.g., []float64 with 1536 dimensions)
	// 3. Store in a vector database with metadata

	fmt.Println("Step 1: Generate embedding text")
	fmt.Printf("Text length: %d characters\n\n", len(embeddingText))

	fmt.Println("Step 2: Send to embedding service (simulated)")
	fmt.Println("  POST https://api.openai.com/v1/embeddings")
	fmt.Println("  { \"model\": \"text-embedding-3-small\", \"input\": \"...\" }")
	fmt.Println()

	fmt.Println("Step 3: Store in vector database (simulated)")
	fmt.Println("  vectorDB.Insert({")
	fmt.Println("    id: \"monster_1002\",")
	fmt.Println("    vector: [0.234, -0.891, ...], // 1536 dimensions")
	fmt.Println("    metadata: {")
	fmt.Println("      id: 1002,")
	fmt.Println("      name: \"Poring\",")
	fmt.Println("      level: 1,")
	fmt.Println("      element: \"Water\",")
	fmt.Println("      race: \"Plant\",")
	fmt.Println("      hp: 55,")
	fmt.Println("      is_aggressive: false")
	fmt.Println("    }")
	fmt.Println("  })")
	fmt.Println()

	fmt.Println("Step 4: Query with semantic search")
	fmt.Println("  Query: \"beginner friendly water monsters\"")
	fmt.Println("  Results: Poring (score: 0.92), ...")
	fmt.Println()

	fmt.Println("=== Example Complete ===")
	fmt.Println("\nNext steps:")
	fmt.Println("1. Integrate with an embedding service (OpenAI, Cohere, etc.)")
	fmt.Println("2. Set up a vector database (Pinecone, Weaviate, Qdrant, Chroma)")
	fmt.Println("3. Batch process all monsters and ingest into vector DB")
	fmt.Println("4. Build semantic search queries for your LLM application")
}
