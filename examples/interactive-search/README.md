# Interactive Search Tool

An interactive command-line tool for searching and analyzing the Ragnarok Online database using slash commands.

## Overview

This is a sample application demonstrating the ragnaDataSDK in action. It provides an interactive REPL (Read-Eval-Print Loop) interface for querying monsters, items, drop sources, and performing combat analysis.

## Features

- 🔍 **Monster Search** - Find monsters by name, ID, level, element, race, or size
- 🗡️ **Item Search** - Find items by name, ID, type, attack, defense, or slots
- 👥 **NPC Search** - Find NPCs by name (with wildcard support), map location, or category
- 📍 **Spawn Location Tracking** - Find where monsters spawn and what spawns on each map
- 💎 **Drop Source Search** - Find which monsters drop specific items
- ⚔️ **Combat Matchup Analysis** - Analyze combat effectiveness against specific monsters
- 🎯 **Suitable Monster Finder** - Find optimal farming targets for your character
- 💬 **Interactive REPL** - User-friendly command-line interface with:
  - Command history (arrow keys to navigate)
  - History search (Ctrl+R)
  - Persistent history across sessions
  - Wildcard pattern matching (`*` and `?`)
  - Combined filters for precise queries

## Building

```bash
go build -o interactive-search main.go
```

## Usage

```bash
./interactive-search --db /path/to/rathena/db [--mode re|pre-re]
```

### Options

- `--db` - Path to rAthena database directory (required)
- `--mode` - Formula mode: `re` (Renewal) or `pre-re` (Classic), default: `re`

### Example

```bash
./interactive-search --db ~/rathena/db --mode re
```

## Available Commands

### Monster Commands

**Look up a specific monster:**
```
/monster Poring
/monster "Orc Warrior"
/monster id:1002
```

**Search monsters by criteria:**
```
/monster level:20-30
/monster element:Fire
/monster race:Demon
/monster level:20-30 element:Fire race:Demon
```

### Spawn Location Commands

**Find where a monster spawns:**
```
/spawns Poring
/spawns "Thief Bug Female"
/spawns id:1002
```

**Find all monsters on a map:**
```
/map prt_fild08
/map gef_dun00
/map prontera
```

These commands show:
- Which maps a monster spawns on
- How many monsters spawn at each location
- Spawn coordinates and areas
- Respawn times
- Total monster counts per map

### Item Commands

**Look up a specific item:**
```
/item Stiletto
/item "Orc Warrior Card"
/item id:1104
```

**Search items by criteria:**
```
/item type:Weapon
/item type:Weapon subtype:Dagger
/item atk:50-100
/item def:10-20 slots:1
```

### NPC Commands

**Look up NPCs:**
```
/npc "Kafra Employee"
/npc "Guild Dealer"
```

**Wildcard search:**
```
/npc kafra*              # Names starting with "kafra"
/npc *employee*          # Names containing "employee"
/npc *staff              # Names ending with "staff"
```

**Find NPCs by location:**
```
/npc map:prontera
/npc map:geffen
```

**Find NPCs by category:**
```
/npc category:cities
/npc category:merchants
```

**Combine name and filters:**
```
/npc Kafra Employee map:prontera       # Find "Kafra Employee" in Prontera
/npc kaf* map:geffen                   # Find all "kaf*" NPCs in Geffen
/npc *merchant* category:merchants     # Find merchants matching "*merchant*"
```

Common categories: `cities`, `merchants`, `quests`, `re`, `pre-re`

### Drop Source Commands

**Find monsters that drop an item:**
```
/drops Jellopy
/drops "Orc Warrior Card"
/drops Jellopy rate:0.5
```

The `rate` filter is the minimum drop rate (0.0-1.0 where 0.01 = 1%).

### Combat Analysis Commands

**Analyze combat matchup:**
```
/matchup character-swordman.json Poring
/matchup character-mage.json "Orc Warrior"
```

**Find suitable monsters:**
```
/find character-swordman.json
/find character-archer.json success:80
/find character-mage.json success:70 ttk:15
/find character-acolyte.json success:80 spawns:100
/find character-merchant.json success:75 map:prt_fild08
/find character-thief.json success:80 spawns:50 maps:5
```

Filters:
- `success:<min>` - Minimum success rate (0-100), default: 70
- `ttk:<max>` - Maximum time to kill in seconds
- `spawns:<min>` - Minimum total spawn count across all maps
- `maps:<min>` - Minimum number of unique maps where monster spawns
- `map:<name>` - Only monsters that spawn on the specified map

### Utility Commands

```
/help       - Show help message with all commands
/exit       - Exit the tool
/quit       - Exit the tool
```

## Example Session

```
$ ./interactive-search --db ~/rathena/db

╔════════════════════════════════════════════════════════════╗
║   ragnaData - Interactive Database Search Tool           ║
║   Type /help for available commands                        ║
╚════════════════════════════════════════════════════════════╝

Database loaded successfully! Mode: re

> /npc Kafra Employee

Found 45 NPC(s) named 'Kafra Employee':
────────────────────────────────────────────────────────────────────────────────
 1. Kafra Employee            at aldebaran       (143,119) | kafras
 2. Kafra Employee            at prontera        (152,326) | kafras
 3. Kafra Employee            at geffen          (120,62 ) | kafras
...

> /npc map:prontera

Found 231 NPC(s) on prontera:
────────────────────────────────────────────────────────────────────────────────
 1. Kafra Employee                 at (152,326) | script
 2. Guild Dealer                   at (151,29 ) | script
 3. Tool Dealer                    at (134,221) | shop
...

> /monster Poring

┌─ Monster Details ──────────────────────────────────────────────────────────
│ Name:      Poring (ID: 1002)
│ Level:     1
│ HP:        50
│ Element:   Water (Lv 1)
│ Race:      Plant
│ Size:      Medium
│ Stats:     STR:1 AGI:1 VIT:1 INT:1 DEX:6 LUK:5
│ ATK:       7~10
│ Defense:   DEF:2 MDEF:5
│ Movement:  Attack Range: 1
│ Behavior:  Aggro: false, Assist: false, Boss: false
│ Rewards:   Base Exp: 2, Job Exp: 1
│
│ Spawn Locations:
│   - prt_fild08
│   - prt_fild01
│   - prt_fild06
│   ... and 17 more map(s) (use /spawns Poring for details)
│
│ Drops (9 items):
│   - Jellopy                      (70.00%)
│   - Sticky Mucus                 (10.00%)
│   - Apple                        (7.50%)
│   - Empty Bottle                 (5.00%)
│   - Poring Card                  (0.01%)
└─────────────────────────────────────────────────────────────────────────────

> /spawns Poring

┌─ Spawn Locations for Poring (ID: 1002) ────────────────────────────────
│ Found on 20 map(s): prt_fild01, prt_fild06, prt_fild08, ...
│
│ Map: prt_fild08 (Total: 110 monsters)
│   - Amount: 20 | Location: Anywhere on map | Respawn: 5s
│   - Amount: 2 | Location: (305,233) ±(10,10) | Respawn: 15s
│   - Amount: 5 | Location: (271,249) ±(20,20) | Respawn: 15s
│
│ Map: prt_fild01 (Total: 42 monsters)
│   - Amount: 42 | Location: Anywhere on map | Respawn: 5s
│
│ Map: prt_fild06 (Total: 32 monsters)
│   - Amount: 32 | Location: Anywhere on map | Respawn: 5s
│
└─────────────────────────────────────────────────────────────────────────────

> /map prt_fild08

┌─ Monster Spawns on prt_fild08 ────────────────────────────────────────
│ Found 6 different monster type(s):
│
│ Monster                                   Count  Spawn Points
│ ───────────────────────────────────────────────────────────────────────
│ Poring                                      110            3
│ Lunatic                                     110            3
│ Fabre                                        60            3
│ Condor                                       20            1
│ Willow                                       10            1
│ Spore                                        10            1
└─────────────────────────────────────────────────────────────────────────────

> /drops Jellopy

Monsters that drop 'Jellopy':
────────────────────────────────────────────────────────────────────────────────
 1. Poring                 [ID:  1002] Lv 1   | Drop:  70.00% | Water/Plant
 2. Drops                  [ID:  1113] Lv 3   | Drop:  55.00% | Water/Plant
 3. Poporing               [ID:  1031] Lv 14  | Drop:  60.00% | Poison/Plant

> /matchup character-swordman.json Poring

┌─ Combat Matchup Analysis ────────────────────────────────────────────────
│ Character: Lv 25 Swordman
│ Monster:   Poring (Lv 1)
│
│ Success Rate:     99.8%
│ Time to Kill:     2.1 seconds
│
│ Player Damage:    85~102 (avg: 93)
│ Player Hit Rate:  100.0%
│
│ Monster Damage:   1~2 (avg: 1)
│ Monster Hit Rate: 5.0%
└─────────────────────────────────────────────────────────────────────────────

✓ Easy fight - Very high success rate

> /find character-swordman.json success:80

Found 20 suitable monster(s) for Lv 25 Swordman:
(Min success: 80%)
──────────────────────────────────────────────────────────────────────────────────
 1. Poring                Lv 1   | Success:  99.8% | TTK:   2.1s | Exp/s:   0.95 | Water
 2. Fabre                 Lv 2   | Success:  99.5% | TTK:   2.3s | Exp/s:   1.30 | Earth
 3. Drops                 Lv 3   | Success:  99.2% | TTK:   2.5s | Exp/s:   1.60 | Water
 4. Lunatic               Lv 3   | Success:  99.0% | TTK:   2.4s | Exp/s:   1.67 | Neutral
 5. Pupa                  Lv 2   | Success:  98.5% | TTK:   3.2s | Exp/s:   0.94 | Earth
...

> /exit
Goodbye!
```

## Tips

1. **Use quotes for multi-word names:**
   ```
   /monster "Orc Warrior"
   /item "Orc Warrior Card"
   /npc "Kafra Employee"
   ```

2. **Use wildcards for flexible searches:**
   ```
   /npc kafra*              # All NPCs starting with "kafra"
   /npc *employee*          # All NPCs containing "employee"
   /monster por*            # All monsters starting with "por"
   ```
   
   Supported wildcards:
   - `*` matches any number of characters
   - `?` matches a single character

3. **Combine filters for precise searches:**
   ```
   /monster level:20-30 element:Fire race:Demon
   /item type:Weapon atk:50-100 slots:1
   /npc kaf* map:prontera
   ```

4. **Use arrow keys for command history:**
   - Press **Up/Down** to navigate through previous commands
   - Press **Ctrl+R** to search command history
   - Command history is saved between sessions

5. **Experiment with different character builds:**
   - Modify the example character JSON files
   - Test different stat distributions
   - Try various equipment combinations

6. **Drop rates are normalized:**
   - Use 0.0-1.0 range (0.01 = 1%, 0.5 = 50%, 1.0 = 100%)
   - Filter by minimum rate: `/drops Jellopy rate:0.5`

7. **Success rates are percentages:**
   - Use 0-100 range (80 = 80%, 100 = 100%)
   - Filter suitable monsters: `/find character.json success:80`

## Character File Format

Character files are JSON with the following structure:

```json
{
  "base_level": 25,
  "job_level": 15,
  "job_class": "Swordman",
  "str": 35,
  "agi": 20,
  "vit": 25,
  "int": 1,
  "dex": 25,
  "luk": 1,
  "max_hp": 1200,
  "equipment": {
    "weapon": {
      "id": 1104
    },
    "armor": {
      "id": 2301
    }
  }
}
```

All fields are required except `equipment`, which is optional.

## Troubleshooting

**Error: "Database not found"**
- Ensure the `--db` path points to a valid rAthena database directory
- The directory should contain `re/` and `pre-re/` subdirectories
- Required files: `mob_db.yml`, `item_db_equip.yml`

**Error: "Monster/Item not found"**
- Check spelling (names are case-insensitive but must be exact)
- Try searching with partial names using filters
- Use ID lookup if you know the numeric ID

**Error: "Character file not found"**
- Ensure the character JSON file exists
- Use relative or absolute paths
- Check JSON syntax (use a validator if needed)

## SDK Integration Example

This tool demonstrates several key SDK features:

```go
// Initialize SDK
sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
    RathenaDBPath: dbPath,
    Mode:          ragnarokSDK.FormulaModeRenewal,
    Region:        "iro",
    Cache: ragnarokSDK.CacheConfig{
        Enabled: true,
        MaxSize: 1000,
    },
})

// Monster lookup
monster, err := sdk.GetMonsterByName("Poring", mode)

// Monster search
results, err := sdk.SearchMonsters(query, mode)

// Drop source search
droppers, err := sdk.GetMonstersDroppingByName("Jellopy", minRate, mode)

// Combat analysis
matchup, err := sdk.AnalyzeMatchup(character, monsterID, mode)

// Suitable monster finder
suitable, err := sdk.FindSuitableMonsters(character, criteria, mode)
```

## License

This example tool is part of the ragnaDataSDK project and is released under the MIT License.

## See Also

- [ragnaDataSDK Documentation](../../README.md)
- [SDK API Reference](https://pkg.go.dev/github.com/lenaxia/ragnaDataSDK)
- [rAthena Project](https://github.com/rathena/rathena)
