package sim

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"testing"
)

// readCSV writes summaries with WriteCSV and reads the file back.
func readCSV(t *testing.T, game config.Game, summaries []GameSummary) [][]string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out.csv")
	if err := WriteCSV(path, game, summaries); err != nil {
		t.Fatal(err)
	}
	return readFile(t, path)
}

// readFile reads a CSV file back.
func readFile(t *testing.T, path string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestWriteCSV(t *testing.T) {
	game := config.Default()
	game.Map.Size = 12
	game.Map.ObstacleFrequency = 25
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	game.Compositions = []config.Composition{config.Presets["balanced"], config.Presets["snipers"]}
	// Different numbers for each army, so a swap of armies 1 and 2 shows.
	summaries := []GameSummary{
		{Seed: 1, Winner: 2, Turns: 40, Survivors: 3, Description: "victoire par élimination",
			Armies: []ArmyStats{{Alive: 0, HP: 0, Shots: 9, Wasted: 1}, {Alive: 3, HP: 17, Shots: 14, Wasted: 2}}},
		{Seed: 2, Winner: 0, Turns: 300, Survivors: 0, Description: "match nul : limite de tours atteinte",
			Armies: []ArmyStats{{Alive: 4, HP: 30, Shots: 0, Wasted: 0}, {Alive: 1, HP: 5, Shots: 6, Wasted: 0}}},
	}
	want := [][]string{
		{"seed", "size", "obstacles", "strategy1", "strategy2", "compo1", "compo2",
			"winner", "turns", "survivors", "reason",
			"alive1", "alive2", "hp1", "hp2", "shots1", "shots2", "wasted1", "wasted2"},
		{"1", "12", "25", "S0Individual", "S2FocusFire", "TIIS", "ISSS",
			"2", "40", "3", "victoire par élimination",
			"0", "3", "0", "17", "9", "14", "1", "2"},
		{"2", "12", "25", "S0Individual", "S2FocusFire", "TIIS", "ISSS",
			"0", "300", "0", "match nul : limite de tours atteinte",
			"4", "1", "30", "5", "0", "6", "0", "0"},
	}
	if lines := readCSV(t, game, summaries); !reflect.DeepEqual(lines, want) {
		t.Errorf("got\n%v\nwant\n%v", lines, want)
	}
}

// With 3 armies, every per-army measure gets a third column.
func TestWriteCSVThreeArmies(t *testing.T) {
	game := config.Default()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire}
	game.Compositions = []config.Composition{config.Presets["balanced"], config.Presets["tanks"], config.Presets["snipers"]}
	summaries := []GameSummary{{Seed: 1, Armies: []ArmyStats{{}, {}, {Alive: 2, HP: 8, Shots: 5, Wasted: 1}}}}
	lines := readCSV(t, game, summaries)
	header, line := lines[0], lines[1]
	if len(header) != 3+2*3+4+4*3 || len(line) != len(header) {
		t.Fatalf("%d columns in the header, %d in the line", len(header), len(line))
	}
	want := map[string]string{"strategy3": "S2FocusFire", "compo3": "ISSS", "alive3": "2", "hp3": "8", "shots3": "5", "wasted3": "1"}
	for name, value := range want {
		i := slices.Index(header, name)
		if i < 0 {
			t.Errorf("no %s column in %v", name, header)
		} else if line[i] != value {
			t.Errorf("%s = %s, want %s", name, line[i], value)
		}
	}
}
