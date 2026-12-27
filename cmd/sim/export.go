package sim

import (
	"encoding/csv"
	"os"
	"soldier/cmd/config"
	"strconv"
	"strings"
)

// WriteCSV writes one line per game to path, after a header line:
// seed, strategies, winner (0 = draw), turns, survivors, reason.
func WriteCSV(path string, game config.Game, summaries []GameSummary) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	names := make([]string, len(game.Strategies))
	for i, strategy := range game.Strategies {
		names[i] = strategy.String()
	}
	strategies := strings.Join(names, ",")

	writer := csv.NewWriter(file)
	writer.Write([]string{"seed", "strategies", "winner", "turns", "survivors", "reason"})
	for _, s := range summaries {
		writer.Write([]string{
			strconv.FormatInt(s.Seed, 10),
			strategies,
			strconv.Itoa(s.Winner),
			strconv.Itoa(s.Turns),
			strconv.Itoa(s.Survivors),
			s.Description,
		})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return file.Close()
}
