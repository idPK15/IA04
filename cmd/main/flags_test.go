package main

import (
	"slices"
	"soldier/cmd/config"
	"strings"
	"testing"
)

// One composition per army, or one for all armies; any other count is
// refused.
func TestReadCompositions(t *testing.T) {
	tanks, snipers := config.Presets["tanks"], config.Presets["snipers"]
	accepted := []struct {
		text    string
		nArmies int
		want    []config.Composition
	}{
		{"balanced", 2, []config.Composition{config.Presets["balanced"], config.Presets["balanced"]}},
		{"tanks", 4, []config.Composition{tanks, tanks, tanks, tanks}},
		{"tanks,snipers", 2, []config.Composition{tanks, snipers}},
		{"IIIIIII, iiiiii", 2, []config.Composition{config.Presets["infantry"], config.Presets["infantry"][:6]}},
	}
	for _, c := range accepted {
		got, err := readCompositions(c.text, c.nArmies)
		if err != nil {
			t.Errorf("%q for %d armies: %v", c.text, c.nArmies, err)
			continue
		}
		if !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("%q for %d armies: %v, want %v", c.text, c.nArmies, got, c.want)
		}
	}

	refused := []struct {
		text    string
		nArmies int
		want    string
	}{
		{"tanks,snipers", 3, "give 1 composition per army (3 here) or 1 for all"},
		{"tanks,snipers,balanced", 2, "give 1 composition per army (2 here) or 1 for all"},
		{"TIXS", 2, "unknown composition"},
		{"tanks,", 2, "empty composition"},
	}
	for _, c := range refused {
		if _, err := readCompositions(c.text, c.nArmies); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q for %d armies: error %v, want one containing %q", c.text, c.nArmies, err, c.want)
		}
	}
}
