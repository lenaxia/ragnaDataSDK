package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/chzyer/readline"
	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
)

const banner = `
╔════════════════════════════════════════════════════════════╗
║   ragnaData - Interactive Database Search Tool           ║
║   Type /help for available commands                        ║
╚════════════════════════════════════════════════════════════╝
`

type SearchTool struct {
	sdk  *ragnarokSDK.SDK
	mode string
	rl   *readline.Instance
}

func main() {
	dbPath := flag.String("db", "", "Path to rAthena database directory")
	mode := flag.String("mode", "re", "Formula mode: re (Renewal) or pre-re (Classic)")
	flag.Parse()

	if *dbPath == "" {
		fmt.Println("Error: --db flag is required")
		fmt.Println("Usage: interactive-search --db /path/to/rathena/db [--mode re|pre-re]")
		os.Exit(1)
	}

	fmt.Println("Loading database...")
	sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
		RathenaDBPath: *dbPath,
		Mode:          ragnarokSDK.FormulaMode(*mode),
		Region:        "iro",
		Cache: ragnarokSDK.CacheConfig{
			Enabled: true,
			MaxSize: 1000,
		},
	})
	if err != nil {
		fmt.Printf("Error initializing SDK: %v\n", err)
		os.Exit(1)
	}
	defer sdk.Close()

	fmt.Print(banner)
	fmt.Printf("Database loaded successfully! Mode: %s\n", *mode)
	fmt.Printf("Loaded %d NPCs\n", sdk.GetNPCCount())
	fmt.Println()

	// Create readline instance with history
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "> ",
		HistoryFile:     "/tmp/.ragnadata_history",
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		fmt.Printf("Error initializing readline: %v\n", err)
		os.Exit(1)
	}
	defer rl.Close()

	tool := &SearchTool{
		sdk:  sdk,
		mode: *mode,
		rl:   rl,
	}

	tool.run()
}

func (t *SearchTool) run() {
	for {
		line, err := t.rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt {
				if len(line) == 0 {
					break
				} else {
					continue
				}
			} else if err == io.EOF {
				break
			}
			break
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		if input == "/exit" || input == "/quit" {
			fmt.Println("Goodbye!")
			break
		}

		t.handleCommand(input)
		fmt.Println()
	}
}

// parseArgs splits a command line into arguments, respecting quoted strings.
// Example: `/drops "Orc Warrior Card" rate:0.01` returns ["/drops", "Orc Warrior Card", "rate:0.01"]
func parseArgs(input string) []string {
	var args []string
	var current strings.Builder
	inQuotes := false

	for i := 0; i < len(input); i++ {
		c := input[i]

		switch c {
		case '"':
			inQuotes = !inQuotes
		case ' ', '\t':
			if inQuotes {
				current.WriteByte(c)
			} else if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(c)
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	return args
}

func (t *SearchTool) handleCommand(input string) {
	parts := parseArgs(input)
	if len(parts) == 0 {
		return
	}

	command := parts[0]
	args := parts[1:]

	switch command {
	case "/help":
		t.showHelp()
	case "/monster":
		t.searchMonster(args)
	case "/item":
		t.searchItem(args)
	case "/drops":
		t.searchDrops(args)
	case "/npc":
		t.searchNPC(args)
	case "/spawns":
		t.searchSpawns(args)
	case "/map":
		t.searchMap(args)
	case "/matchup":
		t.analyzeMatchup(args)
	case "/find":
		t.findSuitable(args)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Type /help for available commands")
	}
}

func (t *SearchTool) showHelp() {
	help := `
Available Commands:
══════════════════

Monster Commands:
  /monster <name>                    - Look up monster by name
  /monster id:<id>                   - Look up monster by ID
  /monster level:<min>-<max>         - Search by level range
  /monster element:<element>         - Search by element
  /monster race:<race>               - Search by race

Item Commands:
  /item <name>                       - Look up item by name
  /item id:<id>                      - Look up item by ID
  /item type:<type>                  - Search by item type
  /item atk:<min>-<max>              - Search by attack range

Spawn Location Commands:
  /spawns <monster-name>             - Show where a monster spawns
  /spawns id:<monster-id>            - Show spawn locations by ID
  /map <map-name>                    - Show all monsters on a map

NPC Commands:
  /npc <name>                        - Look up NPCs by name
  /npc map:<map-name>                - Find all NPCs on a map
  /npc category:<category>           - Find NPCs by category

Drop Source Commands:
  /drops <item-name>                 - Find monsters that drop an item
  /drops <item-name> rate:<min%>     - Filter by minimum drop rate (percentage)

Combat Analysis:
  /matchup <char-file> <monster>     - Analyze combat matchup
  /find <char-file>                  - Find suitable monsters for character
  /find <char-file> success:<min>    - Filter by min success rate (0-100)
  /find <char-file> ttk:<max>        - Filter by max time to kill (seconds)
  /find <char-file> spawns:<min>     - Filter by min total spawn count
  /find <char-file> maps:<min>       - Filter by min number of maps
  /find <char-file> map:<name>       - Filter to specific map

Utility:
  /help                              - Show this help message
  /exit, /quit                       - Exit the tool

Examples:
  /monster Poring
  /monster level:20-30
  /monster element:Fire race:Demon
  /item Stiletto
  /spawns Poring                      # See where Porings spawn
  /spawns "Thief Bug Female"          # Quotes for multi-word names
  /map prt_fild08                     # All monsters on Prontera Field 08
  /npc "Kafra Employee"
  /npc map:prontera
  /npc category:kafras
  /drops Jellopy
  /drops "Orc Warrior Card" rate:0.01   # Cards drop at 0.01%
  /drops Jellopy rate:5                 # Common drops at 5%+
  /matchup character.json "Orc Warrior"
  /find character.json success:80
  /find character.json success:80 spawns:100 map:prt_fild08

Tips:
  - Use quotes for names with spaces: /monster "Orc Warrior"
  - Combine filters: /monster level:20-30 element:Fire
  - Drop rates are percentages (0.01 = 0.01%, 5 = 5%)
  - Success rates are 0-100 (80 = 80%)
`
	fmt.Println(help)
}

func (t *SearchTool) searchMonster(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /monster <name> or /monster <filter>")
		fmt.Println("Examples:")
		fmt.Println("  /monster Poring")
		fmt.Println("  /monster id:1002")
		fmt.Println("  /monster level:20-30")
		fmt.Println("  /monster element:Fire")
		return
	}

	mode := ragnarokSDK.FormulaMode(t.mode)

	// Check if first arg is a direct lookup (no colon)
	if !strings.Contains(args[0], ":") {
		name := strings.Join(args, " ")
		t.lookupMonster(name, mode)
		return
	}

	// Parse filters
	query := ragnarokSDK.MonsterSearchQuery{
		Limit: 20,
	}

	for _, arg := range args {
		parts := strings.SplitN(arg, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		switch key {
		case "id":
			if id, err := strconv.Atoi(value); err == nil {
				t.lookupMonsterByID(id, mode)
				return
			}
		case "level":
			if lvls := strings.Split(value, "-"); len(lvls) == 2 {
				if min, err := strconv.Atoi(lvls[0]); err == nil {
					query.MinLevel = min
				}
				if max, err := strconv.Atoi(lvls[1]); err == nil {
					query.MaxLevel = max
				}
			}
		case "element":
			query.Elements = append(query.Elements, value)
		case "race":
			query.Races = append(query.Races, value)
		case "size":
			query.Sizes = append(query.Sizes, value)
		case "limit":
			if limit, err := strconv.Atoi(value); err == nil {
				query.Limit = limit
			}
		}
	}

	// Execute search
	results, err := t.sdk.SearchMonsters(query, mode)
	if err != nil {
		fmt.Printf("Error searching monsters: %v\n", err)
		return
	}

	if len(results) == 0 {
		fmt.Println("No monsters found matching criteria")
		return
	}

	fmt.Printf("Found %d monster(s):\n", len(results))
	fmt.Println(strings.Repeat("─", 80))
	for i, m := range results {
		fmt.Printf("%2d. %-20s [ID: %5d] Lv %-3d | %s%d/%s/%s | HP: %-7d | Exp: %d/%d\n",
			i+1, m.Name, m.ID, m.Level,
			m.Element, m.ElementLevel, m.Race, m.Size,
			m.HP, m.BaseExp, m.JobExp)
	}
}

func (t *SearchTool) lookupMonster(name string, mode ragnarokSDK.FormulaMode) {
	monster, err := t.sdk.GetMonsterByName(name, mode)
	if err != nil {
		fmt.Printf("Monster not found: %s\n", name)
		return
	}

	t.printMonsterDetail(monster)
}

func (t *SearchTool) lookupMonsterByID(id int, mode ragnarokSDK.FormulaMode) {
	monster, err := t.sdk.GetMonsterByID(id, mode)
	if err != nil {
		fmt.Printf("Monster not found: %d\n", id)
		return
	}

	t.printMonsterDetail(monster)
}

func (t *SearchTool) printMonsterDetail(m *ragnarokSDK.MonsterInfo) {
	fmt.Printf("\n┌─ Monster Details %s\n", strings.Repeat("─", 60))
	fmt.Printf("│ Name:      %s (ID: %d)\n", m.Name, m.ID)
	fmt.Printf("│ Level:     %d\n", m.Level)
	fmt.Printf("│ HP:        %d\n", m.HP)
	fmt.Printf("│ Element:   %s (Lv %d)\n", m.Element, m.ElementLevel)
	fmt.Printf("│ Race:      %s\n", m.Race)
	fmt.Printf("│ Size:      %s\n", m.Size)
	fmt.Printf("│ Stats:     STR:%d AGI:%d VIT:%d INT:%d DEX:%d LUK:%d\n",
		m.STR, m.AGI, m.VIT, m.INT, m.DEX, m.LUK)
	fmt.Printf("│ ATK:       %d~%d\n", m.ATK, m.ATK2)
	fmt.Printf("│ Defense:   DEF:%d MDEF:%d\n", m.DEF, m.MDEF)
	fmt.Printf("│ Movement:  Attack Range: %d\n", m.AttackRange)
	fmt.Printf("│ Behavior:  Aggro: %v, Assist: %v, Boss: %v\n", m.IsAggressive, m.CanAssist, m.IsBoss)
	fmt.Printf("│ Rewards:   Base Exp: %d, Job Exp: %d\n", m.BaseExp, m.JobExp)

	// Show spawn locations
	mode := ragnarokSDK.FormulaMode(t.mode)
	locations, err := t.sdk.GetMonsterSpawnLocations(m.ID, mode)
	if err == nil && len(locations.Spawns) > 0 {
		fmt.Printf("│\n│ Spawn Locations:\n")
		if len(locations.Maps) <= 3 {
			// Show all maps if 3 or fewer
			for _, mapName := range locations.Maps {
				fmt.Printf("│   - %s\n", mapName)
			}
		} else {
			// Show first 3 maps and indicate there are more
			for i := 0; i < 3; i++ {
				fmt.Printf("│   - %s\n", locations.Maps[i])
			}
			fmt.Printf("│   ... and %d more map(s) (use /spawns %s for details)\n",
				len(locations.Maps)-3, m.Name)
		}
	}

	if len(m.Drops) > 0 {
		fmt.Printf("│\n│ Drops (%d items):\n", len(m.Drops))
		for _, drop := range m.Drops {
			fmt.Printf("│   - %-30s (%.2f%%)\n", drop.ItemName, drop.Rate*100)
		}
	}
	fmt.Printf("└%s\n", strings.Repeat("─", 77))
}

func (t *SearchTool) searchItem(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /item <name> or /item <filter>")
		fmt.Println("Examples:")
		fmt.Println("  /item Stiletto")
		fmt.Println("  /item id:1104")
		fmt.Println("  /item type:Weapon")
		fmt.Println("  /item atk:50-100")
		return
	}

	mode := ragnarokSDK.FormulaMode(t.mode)

	// Check if first arg is a direct lookup
	if !strings.Contains(args[0], ":") {
		name := strings.Join(args, " ")
		t.lookupItem(name, mode)
		return
	}

	// Parse filters
	query := ragnarokSDK.ItemSearchQuery{
		Limit: 20,
	}

	for _, arg := range args {
		parts := strings.SplitN(arg, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		switch key {
		case "id":
			if id, err := strconv.Atoi(value); err == nil {
				t.lookupItemByID(id, mode)
				return
			}
		case "type":
			query.Type = value
		case "subtype":
			query.SubType = value
		case "atk":
			if vals := strings.Split(value, "-"); len(vals) == 2 {
				if min, err := strconv.Atoi(vals[0]); err == nil {
					query.MinAttack = min
				}
				if max, err := strconv.Atoi(vals[1]); err == nil {
					query.MaxAttack = max
				}
			}
		case "def":
			if vals := strings.Split(value, "-"); len(vals) == 2 {
				if min, err := strconv.Atoi(vals[0]); err == nil {
					query.MinDefense = min
				}
				if max, err := strconv.Atoi(vals[1]); err == nil {
					query.MaxDefense = max
				}
			}
		case "slots":
			if slots, err := strconv.Atoi(value); err == nil {
				query.MinSlots = slots
			}
		case "limit":
			if limit, err := strconv.Atoi(value); err == nil {
				query.Limit = limit
			}
		}
	}

	// Execute search
	results, err := t.sdk.SearchItems(query, mode)
	if err != nil {
		fmt.Printf("Error searching items: %v\n", err)
		return
	}

	if len(results) == 0 {
		fmt.Println("No items found matching criteria")
		return
	}

	fmt.Printf("Found %d item(s):\n", len(results))
	fmt.Println(strings.Repeat("─", 80))
	for i, item := range results {
		stats := ""
		if item.ATK > 0 {
			stats = fmt.Sprintf("ATK:%d", item.ATK)
		}
		if item.DEF > 0 {
			if stats != "" {
				stats += " "
			}
			stats += fmt.Sprintf("DEF:%d", item.DEF)
		}
		if item.Slots > 0 {
			if stats != "" {
				stats += " "
			}
			stats += fmt.Sprintf("[%d]", item.Slots)
		}

		fmt.Printf("%2d. %-30s [ID: %5d] %s | %s\n",
			i+1, item.Name, item.ID, item.Type, stats)
	}
}

func (t *SearchTool) lookupItem(name string, mode ragnarokSDK.FormulaMode) {
	item, err := t.sdk.GetItemByName(name, mode)
	if err != nil {
		fmt.Printf("Item not found: %s\n", name)
		return
	}

	t.printItemDetail(item)
}

func (t *SearchTool) lookupItemByID(id int, mode ragnarokSDK.FormulaMode) {
	item, err := t.sdk.GetItemByID(id, mode)
	if err != nil {
		fmt.Printf("Item not found: %d\n", id)
		return
	}

	t.printItemDetail(item)
}

func (t *SearchTool) printItemDetail(item *ragnarokSDK.ItemInfo) {
	fmt.Printf("\n┌─ Item Details %s\n", strings.Repeat("─", 63))
	fmt.Printf("│ Name:        %s (ID: %d)\n", item.Name, item.ID)
	fmt.Printf("│ AegisName:   %s\n", item.AegisName)
	fmt.Printf("│ Type:        %s", item.Type)
	if item.SubType != "" {
		fmt.Printf(" (%s)", item.SubType)
	}
	fmt.Println()

	if item.ATK > 0 {
		fmt.Printf("│ Attack:      %d\n", item.ATK)
	}
	if item.MATK > 0 {
		fmt.Printf("│ Magic ATK:   %d\n", item.MATK)
	}
	if item.DEF > 0 {
		fmt.Printf("│ Defense:     %d\n", item.DEF)
	}
	if item.Weight > 0 {
		fmt.Printf("│ Weight:      %d\n", item.Weight)
	}
	if item.Slots > 0 {
		fmt.Printf("│ Slots:       [%d]\n", item.Slots)
	}
	if item.Range > 0 {
		fmt.Printf("│ Range:       %d\n", item.Range)
	}

	if len(item.Jobs) > 0 {
		jobs := []string{}
		for job := range item.Jobs {
			jobs = append(jobs, job)
		}
		fmt.Printf("│ Jobs:        %s\n", strings.Join(jobs, ", "))
	}

	if item.Buy > 0 || item.Sell > 0 {
		fmt.Printf("│ Price:       Buy: %dz, Sell: %dz\n", item.Buy, item.Sell)
	}

	fmt.Printf("└%s\n", strings.Repeat("─", 77))
}

func (t *SearchTool) searchDrops(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /drops <item-name> [rate:<min-rate-percentage>]")
		fmt.Println("Examples:")
		fmt.Println("  /drops Jellopy")
		fmt.Println("  /drops \"Orc Warrior Card\" rate:0.01    # 0.01% drop rate")
		fmt.Println("  /drops Jellopy rate:5                    # 5% drop rate")
		return
	}

	mode := ragnarokSDK.FormulaMode(t.mode)
	minRate := 0.0
	itemName := ""

	// Parse arguments
	for _, arg := range args {
		if strings.HasPrefix(arg, "rate:") {
			rateStr := strings.TrimPrefix(arg, "rate:")
			if rate, err := strconv.ParseFloat(rateStr, 64); err == nil {
				// User inputs percentage (e.g., 0.01 for 0.01%, 5 for 5%)
				// Convert to decimal for internal use (divide by 100)
				minRate = rate / 100.0
			}
		} else {
			if itemName != "" {
				itemName += " "
			}
			itemName += arg
		}
	}

	if itemName == "" {
		fmt.Println("Error: item name required")
		return
	}

	// Search for drop sources
	results, err := t.sdk.GetMonstersDroppingByName(itemName, minRate, mode)
	if err != nil {
		fmt.Printf("Error searching drops: %v\n", err)
		return
	}

	if len(results) == 0 {
		fmt.Printf("No monsters found that drop '%s'", itemName)
		if minRate > 0 {
			fmt.Printf(" with rate >= %.4f%%", minRate*100)
		}
		fmt.Println()
		return
	}

	fmt.Printf("Monsters that drop '%s':\n", itemName)
	if minRate > 0 {
		fmt.Printf("(Minimum drop rate: %.4f%%)\n", minRate*100)
	}
	fmt.Println(strings.Repeat("─", 80))

	for i, drop := range results {
		fmt.Printf("%2d. %-25s [ID: %5d] Lv %-3d | Drop: %6.4f%% | %s%d/%s\n",
			i+1,
			drop.Monster.Name,
			drop.Monster.ID,
			drop.Monster.Level,
			drop.DropRate*100,
			drop.Monster.Element,
			drop.Monster.ElementLevel,
			drop.Monster.Race)
	}
}

func (t *SearchTool) analyzeMatchup(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: /matchup <character-file> <monster-name>")
		fmt.Println("Example: /matchup character.json \"Orc Warrior\"")
		return
	}

	charFile := args[0]
	monsterName := strings.Join(args[1:], " ")
	mode := ragnarokSDK.FormulaMode(t.mode)

	// Load character
	char, err := loadCharacter(charFile)
	if err != nil {
		fmt.Printf("Error loading character: %v\n", err)
		return
	}

	// Get monster
	monster, err := t.sdk.GetMonsterByName(monsterName, mode)
	if err != nil {
		fmt.Printf("Monster not found: %s\n", monsterName)
		return
	}

	// Analyze matchup
	result, err := t.sdk.AnalyzeMatchup(*char, monster.ID, mode)
	if err != nil {
		fmt.Printf("Error analyzing matchup: %v\n", err)
		return
	}

	// Print results
	fmt.Printf("\n┌─ Combat Matchup Analysis %s\n", strings.Repeat("─", 52))
	fmt.Printf("│ Character: Lv %d %s\n", char.BaseLevel, char.JobClass)
	fmt.Printf("│ Monster:   %s (Lv %d)\n", monster.Name, monster.Level)
	fmt.Printf("│\n")
	fmt.Printf("│ Success Rate:     %.1f%%\n", result.SuccessRate*100)
	fmt.Printf("│ Time to Kill:     %.1f seconds\n", result.TimeToKill)
	fmt.Printf("│\n")
	fmt.Printf("│ Player Damage:    %d~%d (avg: %.0f)\n",
		result.PlayerDamage.Min, result.PlayerDamage.Max, result.PlayerDamage.Average)
	fmt.Printf("│ Player Hit Rate:  %.1f%%\n", result.PlayerHitRate*100)
	fmt.Printf("│\n")
	fmt.Printf("│ Monster Damage:   %d~%d (avg: %.0f)\n",
		result.MonsterDamage.Min, result.MonsterDamage.Max, result.MonsterDamage.Average)
	fmt.Printf("│ Monster Hit Rate: %.1f%%\n", result.MonsterHitRate*100)
	fmt.Printf("└%s\n", strings.Repeat("─", 77))

	// Show verdict
	if result.SuccessRate >= 0.90 {
		fmt.Println("\n✓ Easy fight - Very high success rate")
	} else if result.SuccessRate >= 0.70 {
		fmt.Println("\n✓ Moderate fight - Good success rate")
	} else if result.SuccessRate >= 0.50 {
		fmt.Println("\n⚠ Challenging fight - Use caution")
	} else {
		fmt.Println("\n✗ Dangerous fight - Low success rate")
	}
}

func (t *SearchTool) findSuitable(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /find <character-file> [success:<min>] [ttk:<max>] [spawns:<min>] [maps:<min>] [map:<name>]")
		fmt.Println("Example: /find character.json success:80 ttk:15 spawns:100 map:prt_fild08")
		return
	}

	charFile := args[0]
	mode := ragnarokSDK.FormulaMode(t.mode)
	minSuccess := 70.0
	maxTTK := 0.0
	minSpawns := 0
	minMaps := 0
	spawnMap := ""

	// Parse filters
	for _, arg := range args[1:] {
		if strings.HasPrefix(arg, "success:") {
			if val, err := strconv.ParseFloat(strings.TrimPrefix(arg, "success:"), 64); err == nil {
				minSuccess = val
			}
		} else if strings.HasPrefix(arg, "ttk:") {
			if val, err := strconv.ParseFloat(strings.TrimPrefix(arg, "ttk:"), 64); err == nil {
				maxTTK = val
			}
		} else if strings.HasPrefix(arg, "spawns:") {
			if val, err := strconv.Atoi(strings.TrimPrefix(arg, "spawns:")); err == nil {
				minSpawns = val
			}
		} else if strings.HasPrefix(arg, "maps:") {
			if val, err := strconv.Atoi(strings.TrimPrefix(arg, "maps:")); err == nil {
				minMaps = val
			}
		} else if strings.HasPrefix(arg, "map:") {
			spawnMap = strings.TrimPrefix(arg, "map:")
		}
	}

	// Load character
	char, err := loadCharacter(charFile)
	if err != nil {
		fmt.Printf("Error loading character: %v\n", err)
		return
	}

	// Find suitable monsters
	criteria := ragnarokSDK.SuitabilityCriteria{
		MinSuccessRate: minSuccess / 100.0,
		MaxTimeToKill:  maxTTK,
		MaxResults:     20,
	}

	results, err := t.sdk.FindSuitableMonsters(*char, criteria, mode)
	if err != nil {
		fmt.Printf("Error finding monsters: %v\n", err)
		return
	}

	// Apply spawn location filters if specified
	if minSpawns > 0 || minMaps > 0 || spawnMap != "" {
		filtered := make([]ragnarokSDK.SuitableMonster, 0)
		for _, result := range results {
			// Check minimum spawn count
			if minSpawns > 0 && result.Monster.TotalSpawnCount < minSpawns {
				continue
			}
			// Check minimum map count
			if minMaps > 0 && result.Monster.SpawnMapCount < minMaps {
				continue
			}
			// Check specific map
			if spawnMap != "" {
				found := false
				for _, spawn := range result.Monster.SpawnLocations {
					if spawn.Map == spawnMap {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}
			filtered = append(filtered, result)
		}
		results = filtered
	}

	if len(results) == 0 {
		fmt.Println("No suitable monsters found matching criteria")
		return
	}

	fmt.Printf("Found %d suitable monster(s) for Lv %d %s:\n",
		len(results), char.BaseLevel, char.JobClass)
	fmt.Printf("(Min success: %.0f%%", minSuccess)
	if maxTTK > 0 {
		fmt.Printf(", Max TTK: %.0fs", maxTTK)
	}
	if minSpawns > 0 {
		fmt.Printf(", Min spawns: %d", minSpawns)
	}
	if minMaps > 0 {
		fmt.Printf(", Min maps: %d", minMaps)
	}
	if spawnMap != "" {
		fmt.Printf(", Map: %s", spawnMap)
	}
	fmt.Println(")")
	fmt.Println(strings.Repeat("─", 90))

	for i, result := range results {
		fmt.Printf("%2d. %-20s Lv %-3d | Success: %5.1f%% | TTK: %5.1fs | Exp/s: %6.1f | %s%d\n",
			i+1,
			result.Monster.Name,
			result.Monster.Level,
			result.Matchup.SuccessRate*100,
			result.Matchup.TimeToKill,
			result.ExpPerSecond,
			result.Monster.Element,
			result.Monster.ElementLevel)
	}
}

func loadCharacter(filename string) (*ragnarokSDK.CharacterInput, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var char ragnarokSDK.CharacterInput
	if err := json.Unmarshal(data, &char); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &char, nil
}

// matchesPattern checks if a text matches a wildcard pattern (case-insensitive)
// Supports: * (any characters), ? (single character)
func matchesPattern(text, pattern string) bool {
	text = strings.ToLower(text)
	pattern = strings.ToLower(pattern)

	// If no wildcards, do simple string contains check
	if !strings.ContainsAny(pattern, "*?") {
		return strings.Contains(text, pattern)
	}

	// Simple wildcard matching logic
	// For patterns like "kafra*", "*employee", "*kaf*"
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		// *text* - contains
		inner := strings.Trim(pattern, "*")
		return strings.Contains(text, inner)
	} else if strings.HasPrefix(pattern, "*") {
		// *text - ends with
		suffix := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(text, suffix)
	} else if strings.HasSuffix(pattern, "*") {
		// text* - starts with
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(text, prefix)
	}

	// For more complex patterns with ? or multiple *, use simple matching
	// This is a simplified implementation - for production, use filepath.Match or regexp
	return wildcardMatch(text, pattern)
}

// wildcardMatch performs recursive wildcard matching
func wildcardMatch(text, pattern string) bool {
	// Empty pattern matches empty text
	if pattern == "" {
		return text == ""
	}

	// Pattern with * at start
	if pattern[0] == '*' {
		// Match zero or more characters
		for i := 0; i <= len(text); i++ {
			if wildcardMatch(text[i:], pattern[1:]) {
				return true
			}
		}
		return false
	}

	// Pattern with ? or regular character
	if text == "" {
		return false
	}

	if pattern[0] == '?' || pattern[0] == text[0] {
		return wildcardMatch(text[1:], pattern[1:])
	}

	return false
}

func (t *SearchTool) searchNPC(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /npc <name> or /npc <filter>")
		fmt.Println("Examples:")
		fmt.Println("  /npc \"Kafra Employee\"")
		fmt.Println("  /npc kafra*")
		fmt.Println("  /npc map:prontera")
		fmt.Println("  /npc category:kafras")
		fmt.Println("  /npc Kafra Employee map:prontera")
		return
	}

	// Parse arguments into name and filters
	var nameArgs []string
	filterMap := make(map[string]string)

	for _, arg := range args {
		// Check if it's a filter (contains : and is a known filter key)
		if strings.Contains(arg, ":") {
			parts := strings.SplitN(arg, ":", 2)
			if len(parts) == 2 {
				key := parts[0]
				value := parts[1]

				// Only treat as filter if it's a known filter key
				if key == "map" || key == "category" {
					filterMap[key] = value
					continue
				}
			}
		}
		// Not a filter, it's part of the name
		nameArgs = append(nameArgs, arg)
	}

	name := strings.Join(nameArgs, " ")

	// Determine search strategy based on what we have
	hasName := name != ""
	hasMapFilter := filterMap["map"] != ""
	hasCategoryFilter := filterMap["category"] != ""

	if !hasName && !hasMapFilter && !hasCategoryFilter {
		fmt.Println("Error: Please provide a name or filter")
		return
	}

	// If only filters (no name), delegate to specific filter searches
	if !hasName {
		if hasMapFilter && !hasCategoryFilter {
			t.searchNPCByMap(filterMap["map"])
			return
		}
		if hasCategoryFilter && !hasMapFilter {
			t.searchNPCByCategory(filterMap["category"])
			return
		}
		// Both filters - combine results
		fmt.Println("Error: Cannot combine map and category filters without a name")
		return
	}

	// We have a name - search with optional filters
	t.searchNPCByNameWithFilters(name, filterMap)
}

func (t *SearchTool) searchNPCByName(name string) {
	npcs, err := t.sdk.GetNPCsByName(name)
	if err != nil {
		fmt.Printf("NPC not found: %s\n", name)
		return
	}

	if len(npcs) == 1 {
		// Single NPC - show detailed view
		t.printNPCDetail(npcs[0])
		return
	}

	// Multiple NPCs - show list
	fmt.Printf("Found %d NPC(s) named '%s':\n", len(npcs), name)
	fmt.Println(strings.Repeat("─", 80))
	for i, npc := range npcs {
		fmt.Printf("%2d. %-25s at %-15s (%3d,%-3d) | %s\n",
			i+1, npc.Name, npc.Map, npc.X, npc.Y, npc.Category)
	}
}

// searchNPCByNameWithFilters searches NPCs by name pattern with optional filters
func (t *SearchTool) searchNPCByNameWithFilters(namePattern string, filters map[string]string) {
	// First, get all NPCs based on filters or search space
	var allNPCs []*ragnarokSDK.NPCInfo

	mapFilter := filters["map"]
	categoryFilter := filters["category"]

	// Determine search space
	if mapFilter != "" {
		npcs, err := t.sdk.GetNPCsByMap(mapFilter)
		if err != nil {
			fmt.Printf("No NPCs found on map: %s\n", mapFilter)
			return
		}
		allNPCs = npcs
	} else if categoryFilter != "" {
		allNPCs = t.sdk.GetNPCsByCategory(categoryFilter)
	} else {
		// No filters - need to search all NPCs
		// Try exact name match first
		npcs, err := t.sdk.GetNPCsByName(namePattern)
		if err == nil && len(npcs) > 0 && !strings.ContainsAny(namePattern, "*?") {
			// Exact match found and no wildcards
			if len(npcs) == 1 {
				t.printNPCDetail(npcs[0])
			} else {
				t.printNPCList(npcs, fmt.Sprintf("'%s'", namePattern))
			}
			return
		}

		// For wildcard search without filters, we need all NPCs
		// This is expensive, so we should warn the user
		fmt.Println("Searching all NPCs (this may take a moment)...")
		allNPCs = t.getAllNPCs()
	}

	// Filter by name pattern
	var matchingNPCs []*ragnarokSDK.NPCInfo
	for _, npc := range allNPCs {
		if matchesPattern(npc.Name, namePattern) {
			// Apply additional filters if needed
			if categoryFilter != "" && npc.Category != categoryFilter {
				continue
			}
			if mapFilter != "" && npc.Map != mapFilter {
				continue
			}
			matchingNPCs = append(matchingNPCs, npc)
		}
	}

	if len(matchingNPCs) == 0 {
		filterDesc := ""
		if mapFilter != "" {
			filterDesc += fmt.Sprintf(" on map '%s'", mapFilter)
		}
		if categoryFilter != "" {
			filterDesc += fmt.Sprintf(" in category '%s'", categoryFilter)
		}
		fmt.Printf("No NPCs found matching '%s'%s\n", namePattern, filterDesc)
		return
	}

	// Show results
	if len(matchingNPCs) == 1 {
		t.printNPCDetail(matchingNPCs[0])
	} else {
		filterDesc := fmt.Sprintf("'%s'", namePattern)
		if mapFilter != "" {
			filterDesc += fmt.Sprintf(" on map '%s'", mapFilter)
		}
		if categoryFilter != "" {
			filterDesc += fmt.Sprintf(" in category '%s'", categoryFilter)
		}
		t.printNPCList(matchingNPCs, filterDesc)
	}
}

// getAllNPCs retrieves all NPCs from the SDK
func (t *SearchTool) getAllNPCs() []*ragnarokSDK.NPCInfo {
	return t.sdk.GetAllNPCs()
}

// printNPCList prints a list of NPCs
func (t *SearchTool) printNPCList(npcs []*ragnarokSDK.NPCInfo, description string) {
	fmt.Printf("Found %d NPC(s) matching %s:\n", len(npcs), description)
	fmt.Println(strings.Repeat("─", 80))

	limit := 20
	for i, npc := range npcs {
		if i >= limit {
			fmt.Printf("... and %d more (showing first %d)\n", len(npcs)-limit, limit)
			break
		}
		fmt.Printf("%2d. %-25s at %-15s (%3d,%-3d) | %s\n",
			i+1, npc.Name, npc.Map, npc.X, npc.Y, npc.Category)
	}
}

func (t *SearchTool) searchNPCByMap(mapName string) {
	npcs, err := t.sdk.GetNPCsByMap(mapName)
	if err != nil {
		fmt.Printf("No NPCs found on map: %s\n", mapName)
		return
	}

	fmt.Printf("Found %d NPC(s) on %s:\n", len(npcs), mapName)
	fmt.Println(strings.Repeat("─", 80))
	for i, npc := range npcs {
		if i >= 20 {
			fmt.Printf("... and %d more (showing first 20)\n", len(npcs)-20)
			break
		}
		fmt.Printf("%2d. %-30s at (%3d,%-3d) | %s\n",
			i+1, npc.Name, npc.X, npc.Y, npc.Type)
	}
}

func (t *SearchTool) searchNPCByCategory(category string) {
	npcs := t.sdk.GetNPCsByCategory(category)
	if len(npcs) == 0 {
		fmt.Printf("No NPCs found in category: %s\n", category)
		return
	}

	fmt.Printf("Found %d NPC(s) in category '%s':\n", len(npcs), category)
	fmt.Println(strings.Repeat("─", 80))
	for i, npc := range npcs {
		if i >= 20 {
			fmt.Printf("... and %d more (showing first 20)\n", len(npcs)-20)
			break
		}
		fmt.Printf("%2d. %-30s at %-15s (%3d,%-3d)\n",
			i+1, npc.Name, npc.Map, npc.X, npc.Y)
	}
}

func (t *SearchTool) printNPCDetail(npc *ragnarokSDK.NPCInfo) {
	fmt.Printf("\n┌─ NPC Details %s\n", strings.Repeat("─", 64))
	fmt.Printf("│ Name:        %s\n", npc.Name)
	fmt.Printf("│ Location:    %s (%d, %d)\n", npc.Map, npc.X, npc.Y)
	fmt.Printf("│ Direction:   %d\n", npc.Direction)
	fmt.Printf("│ Type:        %s\n", npc.Type)
	fmt.Printf("│ Category:    %s\n", npc.Category)
	fmt.Printf("│ Sprite ID:   %s\n", npc.SpriteID)
	fmt.Printf("│ Unique Name: %s\n", npc.UniqueName)
	fmt.Printf("│ Script File: %s\n", npc.ScriptFile)
	fmt.Printf("└%s\n", strings.Repeat("─", 77))
}

// searchSpawns looks up spawn locations for a monster
func (t *SearchTool) searchSpawns(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /spawns <monster-name> or /spawns id:<monster-id>")
		fmt.Println("Examples:")
		fmt.Println("  /spawns Poring")
		fmt.Println("  /spawns \"Thief Bug Female\"")
		fmt.Println("  /spawns id:1002")
		return
	}

	mode := ragnarokSDK.FormulaMode(t.mode)

	// Check if searching by ID
	if strings.HasPrefix(args[0], "id:") {
		idStr := strings.TrimPrefix(args[0], "id:")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			fmt.Printf("Invalid monster ID: %s\n", idStr)
			return
		}

		locations, err := t.sdk.GetMonsterSpawnLocations(id, mode)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		t.printSpawnLocations(locations)
		return
	}

	// Search by name
	name := strings.Join(args, " ")
	monster, err := t.sdk.GetMonsterByName(name, mode)
	if err != nil {
		fmt.Printf("Monster not found: %s\n", name)
		return
	}

	locations, err := t.sdk.GetMonsterSpawnLocations(monster.ID, mode)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	t.printSpawnLocations(locations)
}

// searchMap lists all monsters on a specific map
func (t *SearchTool) searchMap(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: /map <map-name>")
		fmt.Println("Examples:")
		fmt.Println("  /map prt_fild08")
		fmt.Println("  /map gef_dun00")
		return
	}

	mode := ragnarokSDK.FormulaMode(t.mode)
	mapName := args[0]

	mapSpawns, err := t.sdk.GetMapSpawns(mapName, mode)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if len(mapSpawns.Monsters) == 0 {
		fmt.Printf("No monsters found on map: %s\n", mapName)
		return
	}

	t.printMapSpawns(mapSpawns)
}

// printSpawnLocations displays spawn location information
func (t *SearchTool) printSpawnLocations(locations *ragnarokSDK.MonsterLocationInfo) {
	if len(locations.Spawns) == 0 {
		fmt.Printf("\n%s (ID: %d) has no known spawn locations.\n", locations.MonsterName, locations.MonsterID)
		return
	}

	fmt.Printf("\n┌─ Spawn Locations for %s (ID: %d) %s\n",
		locations.MonsterName, locations.MonsterID,
		strings.Repeat("─", max(0, 64-len(locations.MonsterName)-12)))

	fmt.Printf("│ Found on %d map(s): %s\n", len(locations.Maps), strings.Join(locations.Maps, ", "))
	fmt.Printf("│\n")

	// Group spawns by map
	spawnsByMap := make(map[string][]ragnarokSDK.SpawnInfo)
	for _, spawn := range locations.Spawns {
		spawnsByMap[spawn.Map] = append(spawnsByMap[spawn.Map], spawn)
	}

	// Print each map's spawns
	for _, mapName := range locations.Maps {
		spawns := spawnsByMap[mapName]
		totalCount := 0
		for _, spawn := range spawns {
			totalCount += spawn.Amount
		}

		fmt.Printf("│ Map: %s (Total: %d monsters)\n", mapName, totalCount)

		for _, spawn := range spawns {
			location := ""
			if spawn.X == 0 && spawn.Y == 0 {
				if spawn.Width > 0 || spawn.Height > 0 {
					location = fmt.Sprintf("Area: %dx%d", spawn.Width*2, spawn.Height*2)
				} else {
					location = "Anywhere on map"
				}
			} else {
				if spawn.Width > 0 || spawn.Height > 0 {
					location = fmt.Sprintf("(%d,%d) ±(%d,%d)", spawn.X, spawn.Y, spawn.Width, spawn.Height)
				} else {
					location = fmt.Sprintf("(%d,%d)", spawn.X, spawn.Y)
				}
			}

			respawn := ""
			if spawn.RespawnTime > 0 {
				respawnSec := spawn.RespawnTime / 1000
				if respawnSec >= 60 {
					respawn = fmt.Sprintf(" | Respawn: %dm%ds", respawnSec/60, respawnSec%60)
				} else {
					respawn = fmt.Sprintf(" | Respawn: %ds", respawnSec)
				}
			}

			fmt.Printf("│   - Amount: %d | Location: %s%s\n", spawn.Amount, location, respawn)
		}
		fmt.Printf("│\n")
	}

	fmt.Printf("└%s\n", strings.Repeat("─", 77))
}

// printMapSpawns displays all monsters on a map
func (t *SearchTool) printMapSpawns(mapSpawns *ragnarokSDK.MapSpawnSummary) {
	fmt.Printf("\n┌─ Monster Spawns on %s %s\n",
		mapSpawns.Map,
		strings.Repeat("─", max(0, 64-len(mapSpawns.Map)-12)))

	fmt.Printf("│ Found %d different monster type(s)\n", len(mapSpawns.Monsters))
	fmt.Printf("│\n")
	fmt.Printf("│ %-35s %8s %12s\n", "Monster", "Count", "Spawn Points")
	fmt.Printf("│ %s\n", strings.Repeat("─", 75))

	for _, monster := range mapSpawns.Monsters {
		fmt.Printf("│ %-35s %8d %12d\n",
			truncate(monster.MonsterName, 35),
			monster.TotalCount,
			monster.SpawnLocations)
	}

	fmt.Printf("└%s\n", strings.Repeat("─", 77))
}

// Helper functions
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
