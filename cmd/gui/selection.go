package gui

import (
	"fmt"
	"strconv"
	"strings"

	"soldier/cmd/agents"
	"soldier/cmd/config"
)

type armyChoice struct {
	preset     string
	custom     bool
	customText string
	strategy   agents.ArmyStrategy
}

func (a armyChoice) composition() (config.Composition, error) {
	if !a.custom {
		return config.ParseComposition(a.preset)
	}
	composition, err := config.ParseComposition(a.customText)
	if err != nil {
		if strings.TrimSpace(a.customText) == "" {
			return nil, fmt.Errorf("Saisissez une composition. Exemple : TTSS.")
		}
		return nil, fmt.Errorf("Composition invalide. Utilisez les lettres T, I et S.")
	}
	return composition, nil
}

type selection struct {
	base     config.Game
	armies   [2]armyChoice
	seedText string
}

func defaultSelection() selection {
	base := config.Default()
	s := selection{base: base}
	for i := range s.armies {
		s.armies[i] = armyChoice{preset: "balanced", strategy: base.Strategies[i]}
	}
	return s
}

func (s selection) gameConfig() (config.Game, error) {
	game := s.base
	game.Strategies = make([]agents.ArmyStrategy, len(s.armies))
	game.Compositions = make([]config.Composition, len(s.armies))
	for i, army := range s.armies {
		composition, err := army.composition()
		if err != nil {
			return config.Game{}, fmt.Errorf("%s · %w", camps[i].name, err)
		}
		game.Strategies[i] = army.strategy
		game.Compositions[i] = composition
	}
	seed := int64(0)
	if value := strings.TrimSpace(s.seedText); value != "" {
		var err error
		seed, err = strconv.ParseInt(value, 10, 64)
		if err != nil {
			return config.Game{}, fmt.Errorf("Graine invalide. Saisissez un entier ou laissez le champ vide.")
		}
	}
	if seed == 0 {
		seed = config.RandomSeed(0)
	}
	game.Map.Seed = seed
	return game, nil
}

var strategyLabels = [...]string{
	agents.S0Individual:     "Vision individuelle",
	agents.S1SharedIntel:    "Infos partagées",
	agents.S2FocusFire:      "Tir concentré",
	agents.S3Cohesion:       "Cohésion",
	agents.S4FireAllocation: "Tir réparti",
	agents.S5KeepRange:      "Garde la distance",
}

var unitTypes = [...]agents.UnitType{agents.Tank, agents.Infantry, agents.Sniper}

func compositionCounts(composition config.Composition) [3]int {
	var counts [3]int
	for _, unit := range composition {
		for i, kind := range unitTypes {
			if unit == kind {
				counts[i]++
				break
			}
		}
	}
	return counts
}
