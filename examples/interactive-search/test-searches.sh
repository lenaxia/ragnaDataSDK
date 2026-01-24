#!/bin/bash
# Test script for NPC search functionality

echo "Testing NPC Search Functionality"
echo "================================="
echo ""

RATHENA_DB="$HOME/personal/rathena/db"

if [ ! -d "$RATHENA_DB" ]; then
    echo "Error: rAthena database not found at $RATHENA_DB"
    exit 1
fi

echo "Test 1: Wildcard search - kafra*"
echo "/npc kafra*" | ./interactive-search --db "$RATHENA_DB" 2>&1 | grep -A 5 "Found"

echo ""
echo "Test 2: Combined filter - Kafra Employee map:prontera"
echo "/npc Kafra Employee map:prontera" | ./interactive-search --db "$RATHENA_DB" 2>&1 | grep -A 5 "Found"

echo ""
echo "Test 3: Wildcard with filter - kaf* map:prontera"
echo "/npc kaf* map:prontera" | ./interactive-search --db "$RATHENA_DB" 2>&1 | grep -A 5 "Found"

echo ""
echo "Test 4: Map filter only"
echo "/npc map:prontera" | ./interactive-search --db "$RATHENA_DB" 2>&1 | grep -A 5 "Found"

echo ""
echo "Test 5: Category filter only"
echo "/npc category:kafras" | ./interactive-search --db "$RATHENA_DB" 2>&1 | grep -A 5 "Found"

echo ""
echo "All tests completed!"
