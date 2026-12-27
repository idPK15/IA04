package sim

import (
	"encoding/csv"
	"fmt"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"strings"
)

// AllStrategies lists every army strategy, in the order of the matrix.
var AllStrategies = []agents.ArmyStrategy{
	agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire,
	agents.S3Cohesion, agents.S4FireAllocation, agents.S5KeepRange,
}

// MatrixCell holds the games of one pair of strategies: army 1 plays
// Game.Strategies[0], army 2 Game.Strategies[1].
type MatrixCell struct {
	Game      config.Game
	Summaries []GameSummary
}

// Wins counts the wins of army 1, of army 2 and the draws.
func (c MatrixCell) Wins() (army1, army2, draws int) {
	for _, s := range c.Summaries {
		switch s.Winner {
		case 1:
			army1++
		case 2:
			army2++
		default:
			draws++
		}
	}
	return army1, army2, draws
}

// PlayMatrix plays games games for every ordered pair of strategies (a
// strategy against itself included): cell i*len(strategies)+j has army 1 in
// strategies[i] and army 2 in strategies[j]. Every cell uses the same seeds
// (game.Map.Seed, +1...) and both armies get game.Compositions[0].
func PlayMatrix(game config.Game, games int, strategies []agents.ArmyStrategy) []MatrixCell {
	composition := game.Compositions[0]
	cells := make([]MatrixCell, 0, len(strategies)*len(strategies))
	for _, s1 := range strategies {
		for _, s2 := range strategies {
			g := game
			g.Strategies = []agents.ArmyStrategy{s1, s2}
			g.Compositions = []config.Composition{composition, composition}
			cells = append(cells, MatrixCell{Game: g, Summaries: PlayGames(g, games)})
		}
	}
	return cells
}

// WriteMatrixCSV writes the games of every cell to one file, with the same
// columns as WriteCSV for 2 armies.
func WriteMatrixCSV(path string, cells []MatrixCell) error {
	return writeCSVFile(path, 2, func(writer *csv.Writer) {
		for _, c := range cells {
			writeLines(writer, c.Game, c.Summaries)
		}
	})
}

// shortName is S0..S5, for the columns of the matrix.
func shortName(s agents.ArmyStrategy) string {
	return fmt.Sprintf("S%d", int(s))
}

// FormatMatrix writes the two tables of the matrix: the percentage of wins
// of army 1 (row) among the games with a winner, then the draws. A cell with
// no winner at all shows "-".
func FormatMatrix(cells []MatrixCell, strategies []agents.ArmyStrategy) string {
	var b strings.Builder
	table := func(title string, value func(c MatrixCell) string) {
		b.WriteString(title + "\n")
		b.WriteString("A1 \\ A2")
		for _, s := range strategies {
			fmt.Fprintf(&b, "%8s", shortName(s))
		}
		b.WriteString("\n")
		for i, s1 := range strategies {
			fmt.Fprintf(&b, "%-7s", shortName(s1))
			for j := range strategies {
				fmt.Fprintf(&b, "%8s", value(cells[i*len(strategies)+j]))
			}
			b.WriteString("\n")
		}
	}
	games := 0
	if len(cells) > 0 {
		games = len(cells[0].Summaries)
	}
	table("% de victoires de l'armée 1 (ligne) parmi les parties décisives", func(c MatrixCell) string {
		w1, w2, _ := c.Wins()
		if w1+w2 == 0 {
			return "-"
		}
		return fmt.Sprintf("%.1f", 100*float64(w1)/float64(w1+w2))
	})
	b.WriteString("\n")
	table(fmt.Sprintf("Matchs nuls (sur %d parties)", games), func(c MatrixCell) string {
		_, _, d := c.Wins()
		return fmt.Sprint(d)
	})
	return b.String()
}

// SimulateMatrix plays the matrix of every strategy (see PlayMatrix), prints
// it and, if csvPath is not empty, writes all its games to that file.
func SimulateMatrix(game config.Game, games int, csvPath string) error {
	cells := PlayMatrix(game, games, AllStrategies)
	if csvPath != "" {
		if err := WriteMatrixCSV(csvPath, cells); err != nil {
			return fmt.Errorf("export CSV : %w", err)
		}
	}
	fmt.Printf("Matrice : %d parties par paire (graines %d à %d), composition %s pour les deux armées\n\n",
		games, game.Map.Seed, game.Map.Seed+int64(games)-1, game.Compositions[0])
	fmt.Print(FormatMatrix(cells, AllStrategies))
	return nil
}
