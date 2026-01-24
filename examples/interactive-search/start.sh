#!/bin/bash

# Quick start script for interactive-search tool
# This script helps you launch the tool with common configurations

# Default rAthena database path (update this to match your system)
DEFAULT_DB_PATH="$HOME/personal/rathena/db"

# Check if database path exists
if [ -z "$RATHENA_DB" ]; then
    RATHENA_DB="$DEFAULT_DB_PATH"
fi

if [ ! -d "$RATHENA_DB" ]; then
    echo "Error: rAthena database not found at: $RATHENA_DB"
    echo ""
    echo "Please either:"
    echo "  1. Set RATHENA_DB environment variable: export RATHENA_DB=/path/to/rathena/db"
    echo "  2. Edit this script and update DEFAULT_DB_PATH"
    echo "  3. Run directly: ./interactive-search --db /path/to/rathena/db"
    exit 1
fi

# Default to Renewal mode
MODE="${1:-re}"

echo "Starting Interactive Search Tool..."
echo "Database: $RATHENA_DB"
echo "Mode: $MODE"
echo ""

./interactive-search --db "$RATHENA_DB" --mode "$MODE"
