package agents

import "soldier/cmd/geometry"

// S5 - keep range ("garder la distance").
//
// A sniper shoots at 7 tiles, an infantryman at 3: as long as the sniper stays
// more than 3 tiles away, the infantryman can't hurt it. With S2, a unit that
// can't shoot walks straight toward the goal, so a sniper often ends up next
// to the enemy, at a range where both can shoot. With S5, when a unit can't
// shoot, it avoids stepping onto a tile that an enemy it outranges could
// shoot next turn (the enemy's range plus one step of its own), and prefers
// the tiles from which it can shoot something. It lets that enemy come into
// its own range first, which buys it free shots.
//
// Only enemies the unit outranges count: against an enemy with the same or a
// longer range, holding back gives nothing (it would shoot first anyway),
// and if both sides held back nobody would ever fight. Then S5 is just S2.

// s5StrategyPlan is S2's plan: keep hunting the target while it's
// remembered, otherwise pick the one closest to the general.
func (a *Army) s5StrategyPlan() {
	a.s2StrategyPlan()
}

// s5Strategy shoots like S2 when it can. Otherwise it picks, among its
// reachable tiles (and its own), by order of preference:
//  0. a tile out of reach of every enemy it outranges, from which it can shoot an enemy;
//  1. a tile out of reach of every enemy it outranges;
//  2. any tile, closest to the goal (like S2).
//
// Within the same class, the tile with the shortest walk to the goal wins.
func (a *Army) s5Strategy(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	if shot, ok := a.shootAction(u, targets); ok {
		return shot
	}
	if !a.hasGoal {
		return Action{Kind: Stay}
	}

	var seen []Sighting    // enemies seen this turn
	var threats []Sighting // those of them u outranges
	for _, s := range a.Sightings {
		if s.Turn != a.clock {
			continue
		}
		seen = append(seen, s)
		if StatsOf(s.UnitType).ShootingRange < u.ShootingRange {
			threats = append(threats, s)
		}
	}
	if len(threats) == 0 {
		return moveToward(u, reachable, a.goal, distance)
	}

	safe := func(p geometry.Pos) bool {
		for _, t := range threats {
			stats := StatsOf(t.UnitType)
			if geometry.EuclidianDistance(p, t.Position) <= stats.ShootingRange+stats.Speed {
				return false
			}
		}
		return true
	}
	canShootFrom := func(p geometry.Pos) bool {
		for _, e := range seen {
			if geometry.EuclidianDistance(p, e.Position) <= u.ShootingRange {
				return true
			}
		}
		return false
	}
	class := func(p geometry.Pos) int {
		switch {
		case safe(p) && canShootFrom(p):
			return 0
		case safe(p):
			return 1
		default:
			return 2
		}
	}
	walk := func(p geometry.Pos) int {
		if d := distance(p, a.goal); d >= 0 {
			return d
		}
		return 1 << 30 // no known way: last resort
	}

	if class(u.Position) == 2 && func() bool {
		for _, p := range reachable {
			if class(p) < 2 {
				return false
			}
		}
		return true
	}() {
		return moveToward(u, reachable, a.goal, distance) // no safe tile around: fight like S2
	}

	best, bestClass, bestWalk := u.Position, class(u.Position), walk(u.Position)
	for _, p := range reachable {
		c, w := class(p), walk(p)
		if c < bestClass || (c == bestClass && w < bestWalk) {
			best, bestClass, bestWalk = p, c, w
		}
	}
	if best == u.Position {
		return Action{Kind: Stay}
	}
	return Action{Kind: Move, Target: best}
}
