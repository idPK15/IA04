package agents

import (
	"slices"
	"soldier/cmd/geometry"
)

// S4 - fire allocation ("tir réparti").
//
// With S2, every soldier shoots the army's target if it can: when the target
// has 2 life points left and 3 soldiers shoot it, 1 or 2 shots are wasted on
// a unit that's already dead. S4 plans every shot of the turn at army level
// (in s4StrategyPlan, before anyone decides), so that:
//  1. the weakest enemies are killed first (fewer enemies = fewer shots
//     taken next turn, Lanchester's square law);
//  2. an enemy gets just enough shots to die, not more;
//  3. a soldier whose every reachable enemy is already doomed doesn't waste
//     its turn shooting: it moves toward the goal instead.
//
// Shots are resolved before moves and damage is fixed, so a doomed enemy is
// sure to die this turn: the plan never misses.

// s4StrategyPlan forgets vanished enemies, picks as the army's target the
// weakest enemy it remembers (re-picked every turn), works out where the army
// heads, then plans this turn's shots (see planFire).
func (a *Army) s4StrategyPlan() {
	a.forgetVanished()
	a.Target = a.choseTarget(LowestHP)
	a.resolveGoal(a.mapSize)
	a.planFire()
}

// s4Strategy shoots the enemy planned for u, otherwise advances on the goal
// with the rest of the army, like S2.
func (a *Army) s4Strategy(u *Unit, reachable []geometry.Pos, _ []*Unit, distance DistanceFunc) Action {
	if enemy, ok := a.fireAt[u]; ok {
		return Action{Kind: Shoot, Target: enemy.Position}
	}
	if !a.hasGoal {
		return Action{Kind: Stay}
	}
	return moveToward(u, reachable, a.goal, distance)
}

// planFire fills a.fireAt with this turn's shots, from what each soldier
// sees this turn (a.seenBy) and its shooting range:
//   - first pass, weakest enemy first: if the soldiers who can hit it (and
//     have no shot yet) can kill it, just enough of them shoot it - those who
//     can hit the fewest other enemies first, so that the others stay free;
//   - second pass: every soldier still free shoots, among the enemies it can
//     hit that aren't doomed yet, the one with the fewest life points left,
//     even if it won't die this turn. If they're all doomed, it doesn't shoot.
//
// Everything is walked in a fixed order (soldiers, then what each one sees),
// so the plan is the same every time a game is replayed.
func (a *Army) planFire() {
	clear(a.fireAt)

	canHit := make(map[*Unit][]*Unit)
	var shooters []*Unit
	var enemies []*Unit
	for _, s := range a.Soldiers {
		if s.ShootingRange <= 0 || s.ShootingDamage <= 0 {
			continue
		}
		for _, e := range a.seenBy[s] {
			if !e.Alive || geometry.EuclidianDistance(s.Position, e.Position) > s.ShootingRange {
				continue
			}
			canHit[s] = append(canHit[s], e)
			if !slices.Contains(enemies, e) {
				enemies = append(enemies, e)
			}
		}
		if len(canHit[s]) > 0 {
			shooters = append(shooters, s)
		}
	}
	if len(enemies) == 0 {
		return
	}

	hp := make(map[*Unit]int, len(enemies)) // life points each enemy has left once the planned shots hit
	for _, e := range enemies {
		hp[e] = a.Sightings[e].LifePoints // seen this turn, so it's up to date
	}
	slices.SortStableFunc(enemies, func(x, y *Unit) int { return hp[x] - hp[y] })

	// first pass: kill what can be killed, weakest first
	for _, e := range enemies {
		var candidates []*Unit
		total := 0
		for _, s := range shooters {
			if _, busy := a.fireAt[s]; !busy && slices.Contains(canHit[s], e) {
				candidates = append(candidates, s)
				total += s.ShootingDamage
			}
		}
		if total < hp[e] {
			continue // can't be killed this turn: see second pass
		}
		slices.SortStableFunc(candidates, func(x, y *Unit) int { return len(canHit[x]) - len(canHit[y]) })
		for hp[e] > 0 {
			// the smallest shot that finishes it, otherwise the biggest one
			pick := -1
			for i, s := range candidates {
				d := s.ShootingDamage
				if pick == -1 {
					pick = i
					continue
				}
				best := candidates[pick].ShootingDamage
				finishes, bestFinishes := d >= hp[e], best >= hp[e]
				if (finishes && (!bestFinishes || d < best)) || (!finishes && !bestFinishes && d > best) {
					pick = i
				}
			}
			s := candidates[pick]
			candidates = slices.Delete(candidates, pick, pick+1)
			a.fireAt[s] = e
			hp[e] -= s.ShootingDamage
		}
	}

	// second pass: free soldiers wear down the weakest enemy still standing
	for _, s := range shooters {
		if _, busy := a.fireAt[s]; busy {
			continue
		}
		var best *Unit
		for _, e := range canHit[s] {
			if hp[e] > 0 && (best == nil || hp[e] < hp[best]) {
				best = e
			}
		}
		if best != nil {
			a.fireAt[s] = best
			hp[best] -= s.ShootingDamage
		}
	}
}
