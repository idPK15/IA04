package sim

import (
	"encoding/csv"
	"fmt"
	"os"
	"soldier/cmd/config"
	"strconv"
)

// WriteCSV writes one line per game to path, after a header line. With n
// armies (the number of strategies), the columns are: seed, size, obstacles
// (the percentage set with --obstacles), strategy1..n, winner (0 = draw),
// turns, survivors, reason, alive1..n, hp1..n. Column k is army k.
func WriteCSV(path string, game config.Game, summaries []GameSummary) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	n := len(game.Strategies)
	header := []string{"seed", "size", "obstacles"}
	for i := range n {
		header = append(header, fmt.Sprintf("strategy%d", i+1))
	}
	header = append(header, "winner", "turns", "survivors", "reason")
	for i := range n {
		header = append(header, fmt.Sprintf("alive%d", i+1))
	}
	for i := range n {
		header = append(header, fmt.Sprintf("hp%d", i+1))
	}

	writer := csv.NewWriter(file)
	writer.Write(header)
	for _, s := range summaries {
		line := []string{
			strconv.FormatInt(s.Seed, 10),
			strconv.Itoa(game.Map.Size),
			strconv.Itoa(game.Map.ObstacleFrequency),
		}
		for _, strategy := range game.Strategies {
			line = append(line, strategy.String())
		}
		line = append(line, strconv.Itoa(s.Winner), strconv.Itoa(s.Turns), strconv.Itoa(s.Survivors), s.Description)
		line = append(line, perArmy(s.Alive)...)
		line = append(line, perArmy(s.HP)...)
		writer.Write(line)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return file.Close()
}

// perArmy writes the values of one measure as text, army 1 first.
func perArmy(values []int) []string {
	columns := make([]string, len(values))
	for i, v := range values {
		columns[i] = strconv.Itoa(v)
	}
	return columns
}
