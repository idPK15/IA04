package config

import (
	"soldier/cmd/agents"
	"testing"
)

func TestParseComposition(t *testing.T) {
	cases := map[string]string{
		"balanced": "TIIS",
		"Tanks":    "TTI",
		"tiis":     "TIIS",
		" S S I ":  "SSI",
	}
	for text, want := range cases {
		c, err := ParseComposition(text)
		if err != nil {
			t.Errorf("%q: unexpected error %v", text, err)
			continue
		}
		if c.String() != want {
			t.Errorf("%q: got %s, want %s", text, c, want)
		}
	}
	for _, bad := range []string{"", "TX", "sniperz"} {
		if _, err := ParseComposition(bad); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}

// Every preset costs the same, so that comparing two presets only compares
// how the points are spent.
func TestPresetsSameCost(t *testing.T) {
	want := Presets["balanced"].Cost()
	for _, name := range PresetNames {
		if c := Presets[name].Cost(); c != want {
			t.Errorf("preset %s costs %d, balanced costs %d", name, c, want)
		}
	}
	if len(PresetNames) != len(Presets) {
		t.Error("PresetNames and Presets don't list the same presets")
	}
}

// The default game keeps the composition used before compositions could be chosen.
func TestDefaultComposition(t *testing.T) {
	g := Default()
	if len(g.Compositions) != len(g.Strategies) {
		t.Fatalf("%d compositions for %d armies", len(g.Compositions), len(g.Strategies))
	}
	want := Composition{agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper}
	for _, c := range g.Compositions {
		if c.String() != want.String() {
			t.Errorf("default composition %s, want %s", c, want)
		}
	}
}
