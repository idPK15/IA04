package sim

import (
	"reflect"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"strings"
	"testing"
)

var matrixStrategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire, agents.S4FireAllocation}

func matrixGame() config.Game {
	game := config.Default()
	game.Map.Seed = 5
	game.Compositions = []config.Composition{config.Presets["snipers"]}
	return game
}

// Every ordered pair is played, a strategy against itself too, with the
// same seeds and the same composition for both armies.
func TestPlayMatrix(t *testing.T) {
	cells := PlayMatrix(matrixGame(), 3, matrixStrategies)
	if len(cells) != 9 {
		t.Fatalf("%d cells, want 9", len(cells))
	}
	for i, s1 := range matrixStrategies {
		for j, s2 := range matrixStrategies {
			c := cells[i*3+j]
			if !reflect.DeepEqual(c.Game.Strategies, []agents.ArmyStrategy{s1, s2}) {
				t.Errorf("cell %d,%d: strategies %v", i, j, c.Game.Strategies)
			}
			if len(c.Game.Compositions) != 2 || c.Game.Compositions[0].String() != "ISSS" || c.Game.Compositions[1].String() != "ISSS" {
				t.Errorf("cell %d,%d: compositions %v", i, j, c.Game.Compositions)
			}
			if len(c.Summaries) != 3 {
				t.Fatalf("cell %d,%d: %d games", i, j, len(c.Summaries))
			}
			for k, s := range c.Summaries {
				if s.Seed != 5+int64(k) {
					t.Errorf("cell %d,%d, game %d: seed %d", i, j, k, s.Seed)
				}
			}
			w1, w2, d := c.Wins()
			if w1+w2+d != 3 {
				t.Errorf("cell %d,%d: %d+%d+%d games", i, j, w1, w2, d)
			}
		}
	}
}

// A cell is the same games as PlayGames with that pair of strategies.
func TestMatrixCellSameAsPlayGames(t *testing.T) {
	game := matrixGame()
	cells := PlayMatrix(game, 4, matrixStrategies)
	game.Strategies = []agents.ArmyStrategy{agents.S2FocusFire, agents.S4FireAllocation} // row 1, column 2
	game.Compositions = []config.Composition{config.Presets["snipers"], config.Presets["snipers"]}
	if want := PlayGames(game, 4); !reflect.DeepEqual(cells[1*3+2].Summaries, want) {
		t.Errorf("cell S2,S4 differs from PlayGames:\n%+v\n%+v", cells[5].Summaries, want)
	}
}

// One CSV for the whole matrix: one header, then every game of every cell,
// with the strategies of its cell.
func TestWriteMatrixCSV(t *testing.T) {
	cells := PlayMatrix(matrixGame(), 2, matrixStrategies)
	path := t.TempDir() + "/matrix.csv"
	if err := WriteMatrixCSV(path, cells); err != nil {
		t.Fatal(err)
	}
	lines := readFile(t, path)
	if len(lines) != 1+9*2 {
		t.Fatalf("%d lines, want %d", len(lines), 1+9*2)
	}
	if !reflect.DeepEqual(lines[0], csvHeader(2)) {
		t.Errorf("header %v", lines[0])
	}
	// Lines 3 and 4 are the second cell: S0 against S2.
	for _, line := range lines[3:5] {
		if line[3] != "S0Individual" || line[4] != "S2FocusFire" || line[5] != "ISSS" || line[6] != "ISSS" {
			t.Errorf("line of the S0,S2 cell: %v", line)
		}
	}
}

// The table shows the percentage of wins among decisive games, "-" when no
// game was decisive, and the draws.
func TestFormatMatrix(t *testing.T) {
	game := matrixGame()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	summaries := func(winners ...int) []GameSummary {
		s := make([]GameSummary, len(winners))
		for i, w := range winners {
			s[i].Winner = w
		}
		return s
	}
	cells := []MatrixCell{
		{game, summaries(0, 0, 0, 0)}, // S0-S0: no winner
		{game, summaries(1, 2, 2, 2)}, // S0-S2: army 1 wins 1 of 4
		{game, summaries(1, 1, 0, 2)}, // S2-S0: 2 of 3
		{game, summaries(0, 0, 0, 1)}, // S2-S2: 1 of 1
	}
	got := FormatMatrix(cells, []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire})
	for _, want := range []string{
		"S0            -    25.0",
		"S2         66.7   100.0",
		"Matchs nuls (sur 4 parties)",
		"S0            4       0",
		"S2            1       3",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}
