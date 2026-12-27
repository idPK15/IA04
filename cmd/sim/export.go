package sim

import (
	"encoding/csv"
	"fmt"
	"os"
	"soldier/cmd/config"
	"strconv"
)

// WriteCSV writes one line per game to path, after a header line. With n
// armies (the number of strategies), column k of each per-army group is army
// k: seed, size, obstacles (the percentage set with --obstacles),
// strategy1..n, compo1..n (like TIIS), winner (0 = draw), turns, survivors,
// reason, alive1..n, hp1..n, shots1..n, wasted1..n.
func WriteCSV(path string, game config.Game, summaries []GameSummary) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	n := len(game.Strategies)
	// perArmy gives the n columns of one measure, army 1 first.
	perArmy := func(value func(army int) string) []string {
		columns := make([]string, n)
		for i := range n {
			columns[i] = value(i)
		}
		return columns
	}
	names := func(name string) []string {
		return perArmy(func(i int) string { return fmt.Sprintf("%s%d", name, i+1) })
	}

	header := []string{"seed", "size", "obstacles"}
	header = append(header, names("strategy")...)
	header = append(header, names("compo")...)
	header = append(header, "winner", "turns", "survivors", "reason")
	for _, name := range []string{"alive", "hp", "shots", "wasted"} {
		header = append(header, names(name)...)
	}

	setup := []string{strconv.Itoa(game.Map.Size), strconv.Itoa(game.Map.ObstacleFrequency)}
	setup = append(setup, perArmy(func(i int) string { return game.Strategies[i].String() })...)
	setup = append(setup, perArmy(func(i int) string { return game.Compositions[i].String() })...)

	writer := csv.NewWriter(file)
	writer.Write(header)
	for _, s := range summaries {
		// stat reads one measure of army i, 0 when it wasn't measured.
		stat := func(measure func(ArmyStats) int) []string {
			return perArmy(func(i int) string {
				if i >= len(s.Armies) {
					return "0"
				}
				return strconv.Itoa(measure(s.Armies[i]))
			})
		}
		line := []string{strconv.FormatInt(s.Seed, 10)}
		line = append(line, setup...)
		line = append(line, strconv.Itoa(s.Winner), strconv.Itoa(s.Turns), strconv.Itoa(s.Survivors), s.Description)
		line = append(line, stat(func(a ArmyStats) int { return a.Alive })...)
		line = append(line, stat(func(a ArmyStats) int { return a.HP })...)
		line = append(line, stat(func(a ArmyStats) int { return a.Shots })...)
		line = append(line, stat(func(a ArmyStats) int { return a.Wasted })...)
		writer.Write(line)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return file.Close()
}
