package gui

import (
	"reflect"
	"strings"
	"testing"

	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"soldier/cmd/sim"
	"soldier/cmd/world"
)

func TestArmySelection(t *testing.T) {
	tests := []struct {
		preset string
		custom string
		counts [3]int
	}{
		{preset: "balanced", counts: [3]int{1, 2, 1}},
		{preset: "tanks", counts: [3]int{2, 1, 0}},
		{preset: "snipers", counts: [3]int{0, 1, 3}},
		{preset: "infantry", counts: [3]int{0, 7, 0}},
		{custom: "tt ss", counts: [3]int{2, 0, 2}},
	}
	g := &Game{setup: defaultSelection()}
	defer g.stopWorld()
	g.setup.seedText = "11"
	for i, tt := range tests {
		if tt.custom == "" {
			g.selectAt(presetButton(0, i).Min)
		} else {
			g.selectAt(customBox(0).Min)
			g.setup.armies[0].customText = tt.custom
		}
		g.selectAt(launchButton.Min)
		if g.message != "" || g.w == nil {
			t.Fatalf("launch %q %q: %s", tt.preset, tt.custom, g.message)
		}
		var actual config.Composition
		for _, unit := range g.w.Armies[0].Soldiers {
			actual = append(actual, unit.UnitType)
		}
		if got := compositionCounts(actual); got != tt.counts {
			t.Errorf("%q %q deployed %v, want %v", tt.preset, tt.custom, got, tt.counts)
		}
		g.editArmies()
	}
	g.setup.armies[0].customText = "TX"
	g.launch()
	if g.w != nil || !strings.Contains(g.message, "Composition invalide") {
		t.Fatalf("invalid composition: world=%v, message=%q", g.w, g.message)
	}
	g.setup.armies[0].customText = strings.Repeat("T", 60)
	g.launch()
	if g.w != nil || !strings.Contains(g.message, "Déploiement impossible") {
		t.Fatalf("oversized composition: world=%v, message=%q", g.w, g.message)
	}
	g.setup.armies[0].customText = "TTSS"
	g.setup.seedText = "abc"
	g.launch()
	if g.w != nil || !strings.Contains(g.message, "Graine invalide") {
		t.Fatalf("invalid seed: world=%v, message=%q", g.w, g.message)
	}
	g.setup.seedText = ""
	g.selectAt(launchButton.Min)
	if g.w == nil || g.active.Map.Seed == 0 || g.setup.seedText == "" {
		t.Fatal("launch without a seed did not expose the effective seed")
	}
}

func TestGraphicAndHeadlessReplay(t *testing.T) {
	g := &Game{setup: defaultSelection()}
	defer g.stopWorld()
	g.setup.armies = [2]armyChoice{
		{custom: true, customText: "TTSS", strategy: agents.S4FireAllocation},
		{preset: "snipers", strategy: agents.S5KeepRange},
	}
	g.setup.seedText = "11"
	g.setup.base.Map.Symmetry = geometry.HorizontalSymmetry
	g.setup.base.MaxTurns = 160
	g.launch()
	if g.w == nil {
		t.Fatal(g.message)
	}
	active := g.active
	initial := snapshot(g.w)
	headless := sim.NewGame(active)
	if !reflect.DeepEqual(g.w.Grid, headless.Grid) || !reflect.DeepEqual(initial, snapshot(headless)) {
		t.Error("initial grid or units differ")
	}
	for i, army := range g.w.Armies {
		if army.Strategy != active.Strategies[i] || army.Strategy != headless.Armies[i].Strategy {
			t.Error("the selected strategy was not applied in both modes")
		}
	}
	wantResult := sim.RunGame(headless)
	for !g.result.Finished {
		g.advance()
	}
	if g.w.TurnCount != headless.TurnCount || g.result.Cause != wantResult.Cause ||
		winner(g.result) != winner(wantResult) || !reflect.DeepEqual(snapshot(g.w), snapshot(headless)) {
		t.Fatal("terminal states of the graphical and headless paths differ")
	}

	g.finishAt(replayButton.Min)
	if !reflect.DeepEqual(g.active, active) || !reflect.DeepEqual(snapshot(g.w), initial) {
		t.Fatal("identical replay changed settings or initial units")
	}
	for !g.result.Finished {
		g.advance()
	}
	if g.w.TurnCount != headless.TurnCount || g.result.Cause != wantResult.Cause ||
		winner(g.result) != winner(wantResult) || !reflect.DeepEqual(snapshot(g.w), snapshot(headless)) {
		t.Fatal("identical replay changed the terminal state")
	}
	g.finishAt(newSeedButton.Min)
	next := g.active
	if next.Map.Seed == 0 || next.Map.Seed == active.Map.Seed {
		t.Fatal("a new game needs a different, nonzero seed")
	}
	next.Map.Seed = active.Map.Seed
	if !reflect.DeepEqual(next, active) {
		t.Fatal("new seed changed other settings")
	}
	for !g.result.Finished {
		g.advance()
	}
	choices := g.setup.armies
	g.finishAt(editButton.Min)
	g.launch()
	if g.setup.armies != choices || g.active.Map.Seed == active.Map.Seed ||
		!reflect.DeepEqual(g.active.Strategies, active.Strategies) {
		t.Fatal("returning to selection lost previous choices")
	}
}

type unitState struct {
	camp, hp int
	kind     agents.UnitType
	tile     geometry.Pos
}

func snapshot(w *world.World) []unitState {
	units := make([]unitState, 0, len(w.Units))
	for _, u := range w.Units {
		units = append(units, unitState{u.Allegiance, u.LifePoints, u.UnitType, u.Position})
	}
	return units
}

func winner(r world.Result) int {
	if r.Winner != nil {
		return r.Winner.Allegiance
	}
	return 0
}
