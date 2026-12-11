package world

import (
	"fmt"
	"math/rand"
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/utils"
)

// SpawnUnit creates a solo unit with the given strategy, places it on a
// random free tile, registers it with the world and starts its goroutine.
func (w *World) SpawnUnitRandom(strategy agents.Strategy) *agents.Unit {
	return w.spawn(agents.NewUnitDefault(strategy), w.GetRandomFreePos())
}

// SpawnUnitAt is like SpawnUnit but places the unit at a specific tile,
// panicking if that tile isn't free.
func (w *World) SpawnUnitAt(strategy agents.Strategy, p geometry.Pos) *agents.Unit {
	if !w.IsFree(p) {
		panic(fmt.Sprintf("cannot spawn unit at position (%d, %d): tile is not free", p.X, p.Y))
	}
	return w.spawn(agents.NewUnitDefault(strategy), p)
}

// SpawnAllied creates a unit with the given strategy and allegiance, places
// it on a random free tile, and enlists it into the Army for that
// allegiance (forming one if this is the first unit to carry it).
func (w *World) SpawnAlliedRandom(strategy agents.Strategy, allegiance int, unitType agents.UnitType) *agents.Unit {
	return w.spawn(agents.NewUnit(strategy, allegiance, unitType), w.GetRandomFreePos())
}

// SpawnAlliedAt is like SpawnAllied but places the unit at a specific tile,
// panicking if that tile isn't free.
func (w *World) SpawnAlliedAt(strategy agents.Strategy, allegiance int, p geometry.Pos, unitType agents.UnitType) *agents.Unit {
	if !w.IsFree(p) {
		panic(fmt.Sprintf("cannot spawn unit at position (%d, %d): tile is not free", p.X, p.Y))
	}
	return w.spawn(agents.NewUnit(strategy, allegiance, unitType), p)
}

func (w *World) spawn(u *agents.Unit, p geometry.Pos) *agents.Unit {
	// Seed taken from the world's generator: units are always spawned in the same order, so each one always gets the same generator
	u.Rng = rand.New(rand.NewSource(w.rng.Int63()))
	u.Position = p
	w.SetTile(p, occupied)
	w.Units = append(w.Units, u)
	w.enlist(u)
	u.Simulate()
	return u
}

// anchor return the starting position of the general of army 1,
// that will be replicated by symmetry for all other armies
func (w *World) anchor() (geometry.Pos, bool) {
	targetPos := anchorTarget(w.MapCfg.Size, w.MapCfg.Symmetry)
	var selectedPos geometry.Pos = geometry.Pos{X: -1, Y: -1}
	var currentPos geometry.Pos
	found := false
	if w.IsFree(targetPos) && w.MapCfg.Symmetry.InDomain(targetPos, w.MapCfg.Size) {
		return targetPos, true
	}
	for y, row := range w.Grid {
		for x := range row {
			currentPos = geometry.Pos{X: x, Y: y}
			if !w.MapCfg.Symmetry.InDomain(currentPos, w.MapCfg.Size) || !w.IsFree(currentPos) {
				continue
			}
			found = true
			if (selectedPos == geometry.Pos{X: -1, Y: -1}) {
				selectedPos = currentPos
			}

			if geometry.ManhattanDistance(currentPos, targetPos) < geometry.ManhattanDistance(selectedPos, targetPos) {
				selectedPos = currentPos
			}
		}
	}
	return selectedPos, found
}

// used by anchor to know where the army should start ideally, based on the
// symmetry chosen
func anchorTarget(worldSize int, sym geometry.Symmetry) geometry.Pos {
	switch sym {
	case geometry.VerticalSymmetry:
		return geometry.Pos{X: 0, Y: worldSize / 2}
	case geometry.HorizontalSymmetry:
		return geometry.Pos{X: worldSize / 2, Y: 0}
	case geometry.DoubleSymmetry:
		return geometry.Pos{X: 0, Y: 0}
	case geometry.NoSymmetry: //NoSymmetry
		return geometry.Pos{X: 0, Y: 0}
	default:
		panic("Symmetry type not recognized")
	}
}

// This function will give free tiles around the given general
// to spawning its army
func (w *World) Cluster(general geometry.Pos, count int) []geometry.Pos {
	results := w.cluster(general, count)
	if len(results) < count {
		panic(SpawnCapacityError{Requested: count, Available: len(results)})
	}
	return results
}

func (w *World) cluster(general geometry.Pos, count int) []geometry.Pos {
	if count <= 0 {
		return []geometry.Pos{}
	}
	results := make([]geometry.Pos, 0)
	results = append(results, general)
	if count == 1 {
		return results
	}
	//passable only if it's free and in domain/ or no symmetry constraints
	passable := func(p geometry.Pos) bool {
		return w.IsFree(p) && (w.MapCfg.Symmetry.InDomain(p, w.MapCfg.Size) || w.MapCfg.Symmetry == geometry.NoSymmetry)
	}
	visit := func(p geometry.Pos, _ geometry.Pos) bool {
		results = append(results, p)
		return len(results) < count
	}
	geometry.BFS(w.MapCfg.Size, []geometry.Pos{general}, passable, visit)
	return results
}

// SpawnCapacityError indicates how many units fit in the starting cluster.
type SpawnCapacityError struct {
	Requested int
	Available int
}

func (e SpawnCapacityError) Error() string {
	return fmt.Sprintf("cannot deploy %d units: %d reachable starting tiles", e.Requested, e.Available)
}

// SpawnArmies spawns one army per composition, each grouped around its
// general (the first unit of its composition) and following the matching
// strategy. On a symmetric map, the armies start on mirrored tiles: army i's
// k-th unit stands on the mirror of army 1's k-th tile. Armies may have
// different compositions (and sizes): every army takes the first tiles of
// the same cluster, so the k-th units of two armies still start on mirrored
// tiles.
func (w *World) SpawnArmies(compositions [][]agents.UnitType, aStrategies []agents.ArmyStrategy) {
	if err := w.TrySpawnArmies(compositions, aStrategies); err != nil {
		panic(err)
	}
}

// TrySpawnArmies is SpawnArmies with an error for configurations that do
// not fit the world. The caller must stop the world if it discards it.
func (w *World) TrySpawnArmies(compositions [][]agents.UnitType, aStrategies []agents.ArmyStrategy) error {
	nArmies := len(compositions)
	if nArmies < 2 {
		return fmt.Errorf("not enough armies")
	}
	if nArmies > len(aStrategies) {
		return fmt.Errorf("not enough army strategies specified")
	}
	largest := 0
	for _, composition := range compositions {
		if len(composition) == 0 {
			return fmt.Errorf("an army has no unit")
		}
		largest = max(largest, len(composition))
	}
	spawnArmy := func(allegiance int, composition []agents.UnitType, tile func(i int) geometry.Pos) {
		for i, unitType := range composition {
			u := w.SpawnAlliedAt(agents.Coordinated, allegiance, tile(i), unitType)
			u.Army.Strategy = aStrategies[allegiance-1]
		}
	}

	var armiesIdx []int
	switch w.MapCfg.Symmetry {
	case geometry.NoSymmetry:
		if len(w.FreeTiles) < nArmies {
			return SpawnCapacityError{Requested: nArmies, Available: len(w.FreeTiles)}
		}
		generalsPos := make([]geometry.Pos, 0)
		for i := 0; i < nArmies; i++ {
			generalPos := w.GetRandomFreePos()
			for utils.Contains(generalsPos, generalPos) {
				generalPos = w.GetRandomFreePos()
			}
			generalsPos = append(generalsPos, generalPos)
		}
		for i, general := range generalsPos {
			armyPos := w.cluster(general, len(compositions[i]))
			if len(armyPos) < len(compositions[i]) {
				return SpawnCapacityError{Requested: len(compositions[i]), Available: len(armyPos)}
			}
			spawnArmy(i+1, compositions[i], func(k int) geometry.Pos { return armyPos[k] })
		}
		return nil
	case geometry.VerticalSymmetry:
		armiesIdx = []int{0, 1} //cap to 2
	case geometry.HorizontalSymmetry:
		armiesIdx = []int{0, 1} //cap to 2
	case geometry.DoubleSymmetry:
		switch nArmies {
		case 4:
			armiesIdx = []int{0, 1, 2, 3}
		case 3:
			armiesIdx = []int{0, 1, 2}
		case 2:
			armiesIdx = []int{0, 3}
		default: //5 or higher, we cap it to 4
			armiesIdx = []int{0, 1, 2, 3}
		}
	}
	generalPos, found := w.anchor()
	if !found {
		return SpawnCapacityError{Requested: largest}
	}
	armyPos := w.cluster(generalPos, largest)
	if len(armyPos) < largest {
		return SpawnCapacityError{Requested: largest, Available: len(armyPos)}
	}
	for i, a := range armiesIdx {
		spawnArmy(i+1, compositions[i], func(k int) geometry.Pos {
			return w.MapCfg.Symmetry.Transform(armyPos[k], w.MapCfg.Size)[a]
		})
	}
	return nil
}
