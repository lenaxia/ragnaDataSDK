package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/fatih/color"
	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
)

type TableFormatter struct {
	NoColor bool
}

func (f *TableFormatter) FormatMonster(monster *ragnarokSDK.MonsterInfo, w io.Writer) error {
	if monster == nil {
		return fmt.Errorf("monster is nil")
	}

	color.NoColor = f.NoColor

	titleColor := color.New(color.FgCyan, color.Bold)
	headerColor := color.New(color.FgYellow)

	titleColor.Fprintf(w, "%s (ID: %d)\n", monster.Name, monster.ID)
	fmt.Fprintf(w, "%s\n\n", strings.Repeat("─", 60))

	headerColor.Fprintln(w, "Basic Info:")
	fmt.Fprintf(w, "  Level: %d | HP: %d | SP: %d\n", monster.Level, monster.HP, monster.SP)
	fmt.Fprintf(w, "  Element: %s | Race: %s | Size: %s\n", monster.Element, monster.Race, monster.Size)
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Combat Stats:")
	fmt.Fprintf(w, "  ATK: %d-%d\n", monster.ATK, monster.ATK2)
	fmt.Fprintf(w, "  DEF: %d | MDEF: %d\n", monster.DEF, monster.MDEF)
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Primary Stats:")
	fmt.Fprintf(w, "  STR: %d | AGI: %d | VIT: %d\n", monster.STR, monster.AGI, monster.VIT)
	fmt.Fprintf(w, "  INT: %d | DEX: %d | LUK: %d\n", monster.INT, monster.DEX, monster.LUK)
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Experience:")
	fmt.Fprintf(w, "  Base Exp: %d | Job Exp: %d\n", monster.BaseExp, monster.JobExp)
	if monster.MvpExp > 0 {
		fmt.Fprintf(w, "  MVP Exp: %d\n", monster.MvpExp)
	}
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Behavior:")
	fmt.Fprintf(w, "  Aggressive: %v | Can Assist: %v | Boss: %v | Plant: %v\n",
		monster.IsAggressive, monster.CanAssist, monster.IsBoss, monster.IsPlant)
	fmt.Fprintln(w)

	if len(monster.Drops) > 0 {
		headerColor.Fprintln(w, "Drops:")
		for i, drop := range monster.Drops {
			if i >= 10 {
				fmt.Fprintf(w, "  ... and %d more\n", len(monster.Drops)-10)
				break
			}
			fmt.Fprintf(w, "  - %s (%s)\n", drop.ItemName, FormatPercentage(drop.Rate))
		}
	}

	return nil
}

func (f *TableFormatter) FormatMonsterList(monsters []*ragnarokSDK.MonsterInfo, w io.Writer) error {
	if len(monsters) == 0 {
		fmt.Fprintln(w, "No monsters found.")
		return nil
	}

	color.NoColor = f.NoColor

	for i, monster := range monsters {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%d. %s (ID: %d, Level: %d)\n", i+1, monster.Name, monster.ID, monster.Level)
		fmt.Fprintf(w, "   HP: %d | Element: %s | Race: %s | Exp: %d\n",
			monster.HP, monster.Element, monster.Race, monster.BaseExp)
	}

	fmt.Fprintf(w, "\nTotal: %d monsters\n", len(monsters))

	return nil
}

func (f *TableFormatter) FormatMatchup(result *ragnarokSDK.MatchupResult, w io.Writer) error {
	if result == nil {
		return fmt.Errorf("matchup result is nil")
	}

	color.NoColor = f.NoColor

	titleColor := color.New(color.FgCyan, color.Bold)
	headerColor := color.New(color.FgYellow)
	successColor := color.New(color.FgGreen)
	warningColor := color.New(color.FgRed)

	titleColor.Fprintf(w, "Matchup Analysis: %s (ID: %d)\n", result.MonsterName, result.MonsterID)
	fmt.Fprintf(w, "%s\n\n", strings.Repeat("━", 60))

	headerColor.Fprintln(w, "Combat Results:")
	fmt.Fprintf(w, "  Success Rate: ")
	if result.SuccessRate >= 0.8 {
		successColor.Fprintf(w, "%s", FormatPercentage(result.SuccessRate))
	} else if result.SuccessRate >= 0.6 {
		warningColor.Fprintf(w, "%s", FormatPercentage(result.SuccessRate))
	} else {
		warningColor.Fprintf(w, "%s", FormatPercentage(result.SuccessRate))
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "  Time to Kill: %s\n", FormatDuration(result.TimeToKill))
	fmt.Fprintf(w, "  Survival Rate: %s\n", FormatPercentage(result.SurvivalRate))
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Player Damage:")
	fmt.Fprintf(w, "  Damage Range: %d-%d (avg: %.0f)\n",
		result.PlayerDamage.Min, result.PlayerDamage.Max, result.PlayerDamage.Average)
	fmt.Fprintf(w, "  Hits to Kill: %d (expected: %.1f)\n", result.HitsToKill, result.ActualHits)
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Monster Damage:")
	fmt.Fprintf(w, "  Damage Range: %d-%d (avg: %.0f)\n",
		result.MonsterDamage.Min, result.MonsterDamage.Max, result.MonsterDamage.Average)
	fmt.Fprintln(w)

	headerColor.Fprintln(w, "Combat Details:")
	fmt.Fprintf(w, "  Player Hit Rate: %s\n", FormatPercentage(result.PlayerHitRate))
	fmt.Fprintf(w, "  Monster Hit Rate: %s\n", FormatPercentage(result.MonsterHitRate))
	fmt.Fprintf(w, "  Critical Rate: %s\n", FormatPercentage(result.PlayerCritRate))
	fmt.Fprintln(w)

	return nil
}

func (f *TableFormatter) FormatSuitableMonsters(results []ragnarokSDK.SuitableMonster, w io.Writer) error {
	if len(results) == 0 {
		fmt.Fprintln(w, "No suitable monsters found.")
		return nil
	}

	color.NoColor = f.NoColor

	titleColor := color.New(color.FgCyan, color.Bold)

	titleColor.Fprintf(w, "Suitable Monsters (Found %d)\n", len(results))
	fmt.Fprintf(w, "%s\n\n", strings.Repeat("━", 80))

	for i, result := range results {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%d. %s (Level %d)\n", i+1, result.Monster.Name, result.Monster.Level)
		fmt.Fprintf(w, "   Success: %s | TTK: %s | Exp/Kill: %d | Efficiency: %.1f\n",
			FormatPercentage(result.Matchup.SuccessRate),
			FormatDuration(result.Matchup.TimeToKill),
			result.Monster.BaseExp,
			result.Efficiency)
	}

	return nil
}

func (t *TableFormatter) FormatSpawnLocations(locations *ragnarokSDK.MonsterLocationInfo, w io.Writer) error {
	color.NoColor = t.NoColor

	titleColor := color.New(color.FgCyan, color.Bold)
	labelColor := color.New(color.FgYellow)

	titleColor.Fprintf(w, "\n%s (ID: %d) - Spawn Locations\n", locations.MonsterName, locations.MonsterID)
	fmt.Fprintf(w, "%s\n", strings.Repeat("━", 80))

	if len(locations.Spawns) == 0 {
		fmt.Fprintf(w, "No known spawn locations.\n")
		return nil
	}

	labelColor.Fprintf(w, "\nFound on %d map(s):\n", len(locations.Maps))
	fmt.Fprintf(w, "%s\n\n", strings.Join(locations.Maps, ", "))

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

		labelColor.Fprintf(w, "Map: %s", mapName)
		fmt.Fprintf(w, " (Total: %d monsters)\n", totalCount)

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

			fmt.Fprintf(w, "  - Amount: %d | Location: %s%s\n", spawn.Amount, location, respawn)
		}
		fmt.Fprintln(w)
	}

	return nil
}

func (t *TableFormatter) FormatMapSpawns(mapSpawns *ragnarokSDK.MapSpawnSummary, w io.Writer) error {
	color.NoColor = t.NoColor

	titleColor := color.New(color.FgCyan, color.Bold)
	labelColor := color.New(color.FgYellow)

	titleColor.Fprintf(w, "\nMonster Spawns on %s\n", mapSpawns.Map)
	fmt.Fprintf(w, "%s\n", strings.Repeat("━", 80))

	if len(mapSpawns.Monsters) == 0 {
		fmt.Fprintf(w, "No monsters found on this map.\n")
		return nil
	}

	labelColor.Fprintf(w, "\nFound %d different monster type(s):\n\n", len(mapSpawns.Monsters))

	// Print table header
	fmt.Fprintf(w, "%-40s %10s %12s\n", "Monster", "Count", "Spawn Points")
	fmt.Fprintf(w, "%s\n", strings.Repeat("─", 80))

	// Print monsters
	for _, monster := range mapSpawns.Monsters {
		monsterName := monster.MonsterName
		if len(monsterName) > 40 {
			monsterName = monsterName[:37] + "..."
		}
		fmt.Fprintf(w, "%-40s %10d %12d\n",
			monsterName,
			monster.TotalCount,
			monster.SpawnLocations)
	}

	return nil
}
