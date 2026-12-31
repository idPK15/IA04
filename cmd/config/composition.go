package config

import (
	"fmt"
	"soldier/cmd/agents"
	"strings"
)

// Composition lists the units of one army, in spawn order. Its first unit
// is the army's general.
type Composition []agents.UnitType

// unitLetters is how each unit type is written in a custom composition
// (see ParseComposition) and in String.
var unitLetters = map[rune]agents.UnitType{
	'T': agents.Tank,
	'I': agents.Infantry,
	'S': agents.Sniper,
}

// unitCost is an indicative price for each unit type, so that compositions
// can be compared "at equal cost": a tank is worth 3 infantrymen, a sniper 2.
// It doesn't change the game, it's only printed next to each composition.
var unitCost = map[agents.UnitType]int{
	agents.Tank:     3,
	agents.Infantry: 1,
	agents.Sniper:   2,
}

// Presets are the ready-made compositions, all worth 7 points (see Cost), so
// that comparing two of them only compares how the points are spent.
var Presets = map[string]Composition{
	// 1 unit of each kind plus 1 infantryman: the default army
	"balanced": {agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper},
	// few units, but hard to kill
	"tanks": {agents.Tank, agents.Tank, agents.Infantry},
	// long range, fragile
	"snipers": {agents.Infantry, agents.Sniper, agents.Sniper, agents.Sniper},
	// many weak units (Lanchester: numbers matter more when fire is focused)
	"infantry": {agents.Infantry, agents.Infantry, agents.Infantry, agents.Infantry,
		agents.Infantry, agents.Infantry, agents.Infantry},
}

// PresetNames lists the presets in a fixed order, for help and error messages.
var PresetNames = []string{"balanced", "tanks", "snipers", "infantry"}

// ParseComposition reads one army's composition: either the name of a
// preset (see Presets) or one letter per unit, T (tank), I (infantry) or
// S (sniper), e.g. "TIIS". Case and spaces don't matter.
func ParseComposition(s string) (Composition, error) {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if preset, ok := Presets[strings.ToLower(s)]; ok {
		return preset, nil
	}
	if s == "" {
		return nil, fmt.Errorf("empty composition")
	}
	c := make(Composition, 0, len(s))
	for _, letter := range s {
		unitType, ok := unitLetters[letter]
		if !ok {
			return nil, fmt.Errorf("unknown composition %q: use a preset (%s) or letters T, I, S like TIIS",
				s, strings.Join(PresetNames, ", "))
		}
		c = append(c, unitType)
	}
	return c, nil
}

// String writes the composition with one letter per unit, e.g. "TIIS".
func (c Composition) String() string {
	var b strings.Builder
	for _, unitType := range c {
		for letter, t := range unitLetters {
			if t == unitType {
				b.WriteRune(letter)
			}
		}
	}
	return b.String()
}

// Cost is the composition's price in points (see unitCost).
func (c Composition) Cost() int {
	cost := 0
	for _, unitType := range c {
		cost += unitCost[unitType]
	}
	return cost
}
