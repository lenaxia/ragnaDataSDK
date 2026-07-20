// yaml_dedup.go — Resilient YAML unmarshaling that tolerates duplicate
// mapping keys in rAthena database files. Real-world mob_db.yml and
// item_db.yml files occasionally contain duplicate keys (e.g. duplicate
// EP172ALPHA entries in RaceGroups) that cause gopkg.in/yaml.v3 to error.
//
// This file provides unmarshalYAMLDedup which parses YAML into a node tree,
// removes duplicate keys (last-wins semantics), then decodes the cleaned
// tree into the target struct. All database loaders should use this instead
// of yaml.Unmarshal directly.
package database

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// unmarshalYAMLDedup parses YAML data into a node tree, removes any
// duplicate mapping keys (keeping the last occurrence), then decodes
// into the target. This makes the parser resilient to real-world
// rAthena data files that occasionally contain duplicate keys.
func unmarshalYAMLDedup(data []byte, out interface{}) error {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	deduplicateNode(&node)

	if err := node.Decode(out); err != nil {
		return err
	}
	return nil
}

// deduplicateNode recursively walks a YAML node tree and removes
// duplicate keys from mapping nodes. When a duplicate is found, the
// last occurrence wins (its value replaces earlier ones).
func deduplicateNode(node *yaml.Node) {
	if node == nil {
		return
	}

	switch node.Kind {
	case yaml.DocumentNode:
		// Document has one child (the root content node).
		for _, child := range node.Content {
			deduplicateNode(child)
		}

	case yaml.SequenceNode:
		// Sequence: recurse into each element.
		for _, elem := range node.Content {
			deduplicateNode(elem)
		}

	case yaml.MappingNode:
		// Mapping: Content is [key1, val1, key2, val2, ...].
		// Remove duplicate keys (last-wins), then recurse into values.
		node.Content = dedupMappingContent(node.Content)
		for i := 1; i < len(node.Content); i += 2 {
			deduplicateNode(node.Content[i])
		}
	}
}

// dedupMappingContent takes a mapping node's Content slice
// ([key1, val1, key2, val2, ...]) and returns a new slice with
// duplicate keys removed. The last occurrence of each key wins.
func dedupMappingContent(content []*yaml.Node) []*yaml.Node {
	if len(content) == 0 {
		return content
	}

	// Track the index of the last occurrence of each key.
	lastIdx := make(map[string]int)
	for i := 0; i < len(content); i += 2 {
		key := nodeKeyValue(content[i])
		lastIdx[key] = i // last occurrence overwrites
	}

	// Rebuild the Content slice preserving order, keeping only
	// the pairs whose key index matches lastIdx.
	result := make([]*yaml.Node, 0, len(lastIdx)*2)
	for i := 0; i < len(content); i += 2 {
		key := nodeKeyValue(content[i])
		if lastIdx[key] == i {
			result = append(result, content[i], content[i+1])
		}
	}

	return result
}

// nodeKeyValue extracts the string value of a key node. Key nodes in
// YAML mappings are scalars (strings, ints, etc.). We normalize to
// string for comparison.
func nodeKeyValue(node *yaml.Node) string {
	if node == nil {
		return ""
	}
	return node.Value
}
