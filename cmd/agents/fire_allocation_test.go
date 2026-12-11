package agents

import (
	"soldier/cmd/geometry"
	"testing"
)

// newTestArmy builds an S4 army out of shooters, every one of them seeing
// every enemy this turn, without any world (positions are set by hand).
func newTestArmy(shooters []*Unit, enemies []*Unit) *Army {
	a := NewArmy(shooters[0], 20)
	a.Strategy = S4FireAllocation
	for _, s := range shooters[1:] {
		a.Soldiers = append(a.Soldiers, s)
	}
	a.BeginTurn()
	for _, s := range shooters {
		s.Army = a
		a.Perceive(s, enemies)
	}
	return a
}

func unitAt(allegiance int, t UnitType, x, y int) *Unit {
	u := NewUnit(Coordinated, allegiance, t)
	u.Position = geometry.Pos{X: x, Y: y}
	return u
}

// The sniper (2 damage) is just enough to kill the 2 HP enemy; the two
// infantrymen go on the other one instead of wasting shots.
func TestPlanFireNoOverkill(t *testing.T) {
	sniper := unitAt(1, Sniper, 0, 0)
	inf1 := unitAt(1, Infantry, 1, 0)
	inf2 := unitAt(1, Infantry, 0, 1)
	weak := unitAt(2, Sniper, 2, 2) // 2 HP
	tank := unitAt(2, Tank, 2, 1)   // 6 HP
	a := newTestArmy([]*Unit{sniper, inf1, inf2}, []*Unit{weak, tank})
	a.planFire()

	if a.fireAt[sniper] != weak {
		t.Errorf("the sniper should kill the weak enemy, it shoots %v", a.fireAt[sniper])
	}
	for _, inf := range []*Unit{inf1, inf2} {
		if a.fireAt[inf] != tank {
			t.Errorf("infantry at %v should shoot the tank, it shoots %v", inf.Position, a.fireAt[inf])
		}
	}
}

// Against one enemy with 1 HP left, a single shot is enough: the other
// soldiers don't shoot (they'll move instead).
func TestPlanFireDoomedEnemyNotShotTwice(t *testing.T) {
	inf1 := unitAt(1, Infantry, 0, 0)
	inf2 := unitAt(1, Infantry, 1, 0)
	inf3 := unitAt(1, Infantry, 0, 1)
	enemy := unitAt(2, Infantry, 1, 1)
	a := newTestArmy([]*Unit{inf1, inf2, inf3}, []*Unit{enemy})
	a.Sightings[enemy] = Sighting{Position: enemy.Position, Turn: a.clock, LifePoints: 1, UnitType: Infantry}
	a.planFire()

	if len(a.fireAt) != 1 {
		t.Errorf("%d shots planned on a 1 HP enemy, want 1", len(a.fireAt))
	}
}

// An enemy out of range isn't planned.
func TestPlanFireRespectsRange(t *testing.T) {
	inf := unitAt(1, Infantry, 0, 0)
	far := unitAt(2, Infantry, 9, 9)
	a := newTestArmy([]*Unit{inf}, []*Unit{far})
	a.planFire()
	if len(a.fireAt) != 0 {
		t.Errorf("shot planned on an enemy out of range: %v", a.fireAt)
	}
}

// Without enough firepower to kill anyone, every shooter still shoots, on
// the weakest enemy it can hit.
func TestPlanFireWearsDownWeakest(t *testing.T) {
	inf := unitAt(1, Infantry, 0, 0)
	tank := unitAt(2, Tank, 1, 0)      // 6 HP
	other := unitAt(2, Infantry, 0, 1) // 3 HP
	a := newTestArmy([]*Unit{inf}, []*Unit{tank, other})
	a.planFire()
	if a.fireAt[inf] != other {
		t.Errorf("should wear down the 3 HP infantry, shoots %v", a.fireAt[inf])
	}
}
