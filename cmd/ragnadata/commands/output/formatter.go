package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
)

type Formatter interface {
	FormatMonster(monster *ragnarokSDK.MonsterInfo, w io.Writer) error
	FormatMonsterList(monsters []*ragnarokSDK.MonsterInfo, w io.Writer) error
	FormatMatchup(result *ragnarokSDK.MatchupResult, w io.Writer) error
	FormatSuitableMonsters(results []ragnarokSDK.SuitableMonster, w io.Writer) error
	FormatSpawnLocations(locations *ragnarokSDK.MonsterLocationInfo, w io.Writer) error
	FormatMapSpawns(mapSpawns *ragnarokSDK.MapSpawnSummary, w io.Writer) error
}

func NewFormatter(format string, noColor bool) Formatter {
	if format == "json" {
		return &JSONFormatter{}
	}
	return &TableFormatter{NoColor: noColor}
}

type JSONFormatter struct{}

func (f *JSONFormatter) FormatMonster(monster *ragnarokSDK.MonsterInfo, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(monster)
}

func (f *JSONFormatter) FormatMonsterList(monsters []*ragnarokSDK.MonsterInfo, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(monsters)
}

func (f *JSONFormatter) FormatMatchup(result *ragnarokSDK.MatchupResult, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

func (f *JSONFormatter) FormatSuitableMonsters(results []ragnarokSDK.SuitableMonster, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}

func (f *JSONFormatter) FormatSpawnLocations(locations *ragnarokSDK.MonsterLocationInfo, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(locations)
}

func (f *JSONFormatter) FormatMapSpawns(mapSpawns *ragnarokSDK.MapSpawnSummary, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(mapSpawns)
}

func FormatPercentage(value float64) string {
	return fmt.Sprintf("%.1f%%", value*100)
}

func FormatDuration(seconds float64) string {
	if seconds < 1 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	if seconds < 60 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	minutes := int(seconds / 60)
	secs := int(seconds) % 60
	return fmt.Sprintf("%dm%ds", minutes, secs)
}
