package agents

import (
	"soldier/cmd/geometry"
	"testing"
)

// A sniper that can't shoot yet doesn't step into the reach of an
// infantryman (range 3 + 1 step), even if that tile is closer to the goal.
func TestKeepRangeAvoidsOutrangedEnemy(t *testing.T) {
	sniper := unitAt(1, Sniper, 0, 0)
	sniper.ShootingRange = 3 // can't shoot the enemy at distance 5 this turn...
	enemy := unitAt(2, Infantry, 5, 0)
	a := NewArmy(sniper, 20)
	a.Strategy = S5KeepRange
	a.BeginTurn()
	a.Perceive(sniper, []*Unit{enemy})
	a.s5StrategyPlan()

	// ...but against an infantryman it still outranges nothing: same range, S2 behaviour
	reachable := []geometry.Pos{{X: 1, Y: 0}, {X: 0, Y: 1}}
	walk := func(p, q geometry.Pos) int { return geometry.ManhattanDistance(p, q) }
	if got := a.s5Strategy(sniper, reachable, nil, walk); got.Target != (geometry.Pos{X: 1, Y: 0}) {
		t.Errorf("same range: should advance like S2, got %+v", got)
	}

	sniper.ShootingRange = 4 // now it outranges the infantryman (3)
	enemy.Position = geometry.Pos{X: 6, Y: 0}
	a.BeginTurn()
	a.Perceive(sniper, []*Unit{enemy})
	a.s5StrategyPlan()
	// (1,0) is 5 from the enemy: within 3+1? no -> safe, and 5 > 4 so it can't shoot from there.
	// (0,1) is 6 away: safe too, but farther from the goal. Both safe: closest to the goal wins.
	if got := a.s5Strategy(sniper, reachable, nil, walk); got.Target != (geometry.Pos{X: 1, Y: 0}) {
		t.Errorf("safe tile closer to the goal expected, got %+v", got)
	}

	enemy.Position = geometry.Pos{X: 5, Y: 0}
	a.BeginTurn()
	a.Perceive(sniper, []*Unit{enemy})
	a.s5StrategyPlan()
	// now (1,0) is 4 from the enemy: it could step in and shoot -> unsafe; stay at 5
	if got := a.s5Strategy(sniper, reachable, nil, walk); got.Kind != Stay {
		t.Errorf("should hold out of the infantryman's reach, got %+v", got)
	}
}
