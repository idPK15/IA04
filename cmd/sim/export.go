package sim

import (
	"encoding/csv"
	"fmt"
	"os"
	"soldier/cmd/config"
	"strconv"
)

// WriteCSV writes one line per game to path, after a header line. With n
// armies (the number of strategies), the columns are: seed, strategy1..n,
// compo1..n (one letter per unit, e.g. TIIS), winner (0 = draw), turns,
// reason, alive1..n, hp1..n, size, obstacles (the percentage set with
// --obstacles). Column k is army k. There is no survivors column: alive of
// the winner gives the same number.
func WriteCSV(path string, game config.Game, summaries []GameSummary) error {
	return writeCSVFile(path, len(game.Strategies), func(writer *csv.Writer) {
		writeLines(writer, game, summaries)
	})
}

// writeCSVFile creates path, writes the header for n armies, lets lines write
// the games, and reports any error.
func writeCSVFile(path string, n int, lines func(*csv.Writer)) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Write(csvHeader(n))
	lines(writer)
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return file.Close()
}

// csvHeader names the columns for n armies (see WriteCSV).
func csvHeader(n int) []string {
	header := []string{"seed"}
	for i := range n {
		header = append(header, fmt.Sprintf("strategy%d", i+1))
	}
	for i := range n {
		header = append(header, fmt.Sprintf("compo%d", i+1))
	}
	header = append(header, "winner", "turns", "reason")
	for i := range n {
		header = append(header, fmt.Sprintf("alive%d", i+1))
	}
	for i := range n {
		header = append(header, fmt.Sprintf("hp%d", i+1))
	}
	return append(header, "size", "obstacles")
}

// writeLines writes one line per game of summaries, all played with game.
func writeLines(writer *csv.Writer, game config.Game, summaries []GameSummary) {
	for _, s := range summaries {
		line := []string{strconv.FormatInt(s.Seed, 10)}
		for _, strategy := range game.Strategies {
			line = append(line, strategy.String())
		}
		for _, composition := range game.Compositions {
			line = append(line, composition.String())
		}
		line = append(line, strconv.Itoa(s.Winner), strconv.Itoa(s.Turns), s.Description)
		line = append(line, perArmy(s.Alive)...)
		line = append(line, perArmy(s.HP)...)
		line = append(line, strconv.Itoa(game.Map.Size), strconv.Itoa(game.Map.ObstacleFrequency))
		writer.Write(line)
	}
}

// perArmy writes the values of one measure as text, army 1 first.
func perArmy(values []int) []string {
	columns := make([]string, len(values))
	for i, v := range values {
		columns[i] = strconv.Itoa(v)
	}
	return columns
}
