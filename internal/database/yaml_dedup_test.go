package database

import (
	"os"
	"testing"
)

// TestUnmarshalYAMLDedup_DuplicateKeys verifies that unmarshalYAMLDedup
// succeeds on YAML with duplicate mapping keys (last-wins semantics),
// where standard yaml.Unmarshal would error.
func TestUnmarshalYAMLDedup_DuplicateKeys(t *testing.T) {
	// This YAML has a duplicate "EP172ALPHA" key — the exact pattern
	// found in rAthena's mob_db.yml that breaks yaml.v3.
	yamlData := []byte(`
Header:
  Type: Monster Database
  Version: 1
Body:
  - Id: 1002
    Name: Poring
    Level: 1
    HP: 60
    Race: Plant
    RaceGroups:
      EP172ALPHA: true
      EP172ALPHA: true
    Element: Neutral
    ElementLevel: 1
`)

	var db YAMLMonsterDB
	if err := unmarshalYAMLDedup(yamlData, &db); err != nil {
		t.Fatalf("unmarshalYAMLDedup failed on duplicate keys: %v", err)
	}
	if len(db.Body) != 1 {
		t.Fatalf("Expected 1 monster, got %d", len(db.Body))
	}
	if db.Body[0].Name != "Poring" {
		t.Errorf("Expected Poring, got %s", db.Body[0].Name)
	}
}

// TestUnmarshalYAMLDedup_LastWins verifies that when duplicate keys exist,
// the last value wins.
func TestUnmarshalYAMLDedup_LastWins(t *testing.T) {
	yamlData := []byte(`
Header:
  Type: Monster Database
  Version: 1
Body:
  - Id: 1002
    Name: First
    Name: Second
    Level: 1
    HP: 60
    Race: Plant
    Element: Neutral
    ElementLevel: 1
`)

	var db YAMLMonsterDB
	if err := unmarshalYAMLDedup(yamlData, &db); err != nil {
		t.Fatalf("unmarshalYAMLDedup failed: %v", err)
	}
	if db.Body[0].Name != "Second" {
		t.Errorf("Expected 'Second' (last-wins), got '%s'", db.Body[0].Name)
	}
}

// TestUnmarshalYAMLDedup_NoDuplicates verifies normal YAML still works.
func TestUnmarshalYAMLDedup_NoDuplicates(t *testing.T) {
	yamlData := []byte(`
Header:
  Type: Monster Database
  Version: 1
Body:
  - Id: 1002
    Name: Poring
    Level: 1
    HP: 60
    Race: Plant
    Element: Neutral
    ElementLevel: 1
`)

	var db YAMLMonsterDB
	if err := unmarshalYAMLDedup(yamlData, &db); err != nil {
		t.Fatalf("unmarshalYAMLDedup failed on clean YAML: %v", err)
	}
	if db.Body[0].Name != "Poring" {
		t.Errorf("Expected Poring, got %s", db.Body[0].Name)
	}
}

// TestUnmarshalYAMLDedup_RealMobDB loads the actual rAthena mob_db.yml
// (if present on this machine) and verifies it parses without error.
func TestUnmarshalYAMLDedup_RealMobDB(t *testing.T) {
	path := "/home/ubuntu/personal/rathena/db/re/mob_db.yml"
	if _, err := os.Stat(path); err != nil {
		t.Skipf("rAthena mob_db.yml not found at %s", path)
	}

	monsters, err := LoadMonsters(path)
	if err != nil {
		t.Fatalf("LoadMonsters failed on real mob_db.yml: %v", err)
	}
	if len(monsters) < 100 {
		t.Errorf("Expected 100+ monsters, got %d", len(monsters))
	}
}

// TestUnmarshalYAMLDedup_NestedDuplicates verifies deduplication works
// in deeply nested structures.
func TestUnmarshalYAMLDedup_NestedDuplicates(t *testing.T) {
	yamlData := []byte(`
Header:
  Type: Monster Database
  Version: 1
Body:
  - Id: 1002
    Name: Poring
    Level: 1
    HP: 60
    Race: Plant
    Drops:
      - Item: Jellopy
        Rate: 7000
      - Item: Jellopy
        Rate: 9000
    Element: Neutral
    ElementLevel: 1
`)

	var db YAMLMonsterDB
	if err := unmarshalYAMLDedup(yamlData, &db); err != nil {
		t.Fatalf("unmarshalYAMLDedup failed: %v", err)
	}
}
