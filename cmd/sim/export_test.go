package sim

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"testing"
)

func TestWriteCSV(t *testing.T) {
	game := config.Default()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	game.Compositions = []config.Composition{config.Presets["balanced"], config.Presets["snipers"]}
	summaries := []GameSummary{
		{Seed: 1, Winner: 2, Turns: 40, Survivors: 5, Description: "victoire par élimination"},
		{Seed: 2, Winner: 0, Turns: 300, Survivors: 0, Description: "match nul : limite de tours atteinte"},
	}
	path := filepath.Join(t.TempDir(), "out.csv")

	if err := WriteCSV(path, game, summaries); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"seed", "strategies", "compositions", "winner", "turns", "survivors", "reason"},
		{"1", "S0Individual,S2FocusFire", "TIIS-ISSS", "2", "40", "5", "victoire par élimination"},
		{"2", "S0Individual,S2FocusFire", "TIIS-ISSS", "0", "300", "0", "match nul : limite de tours atteinte"},
	}
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("got %v, want %v", lines, want)
	}
}
