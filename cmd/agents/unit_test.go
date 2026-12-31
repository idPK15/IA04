package agents

import "testing"

// Every unit type starts with full health: MaxLifePoints (which the health
// bars rely on) equals LifePoints, and is above 0.
func TestNewUnitStartsWithFullHealth(t *testing.T) {
	for _, unitType := range []UnitType{Infantry, Tank, Sniper} {
		u := NewUnit(Coordinated, 1, unitType)
		if u.LifePoints <= 0 || u.MaxLifePoints != u.LifePoints {
			t.Errorf("unit type %v: %d life points, max %d", unitType, u.LifePoints, u.MaxLifePoints)
		}
	}
}
