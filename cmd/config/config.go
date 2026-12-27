package config

import (
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
)

// Game holds every setting of one game
type Game struct {
	Map          world.MapConfig
	Strategies   []agents.ArmyStrategy // 1 per army
	Compositions []Composition         // 1 per army, in the same order as Strategies
	MaxTurns     int
}

func Default() Game {
	return Game{
		Map: world.MapConfig{
			Size:              10,
			ObstacleFrequency: 30,
			Symmetry:          geometry.VerticalSymmetry,
		},
		Strategies:   []agents.ArmyStrategy{agents.S2FocusFire, agents.S2FocusFire},
		Compositions: []Composition{Presets["balanced"], Presets["balanced"]},
		MaxTurns:     200,
	}
}

// Armies returns each army's composition as unit types, ready for
// World.SpawnArmies.
func (g Game) Armies() [][]agents.UnitType {
	armies := make([][]agents.UnitType, len(g.Compositions))
	for i, c := range g.Compositions {
		armies[i] = c
	}
	return armies
}
