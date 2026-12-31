package sim

import (
	"fmt"
	"reflect"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"strings"
	"testing"
)

// Each army is spawned with its own composition, its general first.
func TestArmiesHaveTheirOwnComposition(t *testing.T) {
	for _, sym := range []geometry.Symmetry{geometry.VerticalSymmetry, geometry.HorizontalSymmetry, geometry.DoubleSymmetry} {
		game := config.Default()
		game.Map.Seed = 7
		game.Map.Symmetry = sym
		game.Compositions = []config.Composition{config.Presets["tanks"], config.Presets["infantry"]}
		w := NewGame(game)
		if len(w.Armies) != 2 {
			t.Fatalf("%v: %d armies, want 2", sym, len(w.Armies))
		}
		for i, army := range w.Armies {
			want := game.Compositions[i]
			got := make(config.Composition, len(army.Soldiers))
			for k, s := range army.Soldiers {
				got[k] = s.UnitType
			}
			if got.String() != want.String() {
				t.Errorf("%v, army %d: %s, want %s", sym, i+1, got, want)
			}
			if army.General != army.Soldiers[0] {
				t.Errorf("%v, army %d: the general isn't the first unit", sym, i+1)
			}
		}
		w.Stop()
	}
}

// Units of the same rank in two armies start on mirrored tiles, even when
// the armies don't have the same size.
func TestDifferentSizesStillMirrored(t *testing.T) {
	game := config.Default()
	game.Map.Seed = 3
	game.Compositions = []config.Composition{config.Presets["tanks"], config.Presets["infantry"]}
	w := NewGame(game)
	defer w.Stop()
	a, b := w.Armies[0].Soldiers, w.Armies[1].Soldiers
	for k := range a {
		mirror := w.MapCfg.Symmetry.Transform(a[k].Position, w.MapCfg.Size)[1]
		if b[k].Position != mirror {
			t.Errorf("unit %d: %v and %v aren't mirrored (expected %v)", k, a[k].Position, b[k].Position, mirror)
		}
	}
}

// Games with chosen compositions can be replayed too.
func TestCompositionsReplayable(t *testing.T) {
	game := config.Default()
	game.Map.Seed = 11
	game.Strategies = []agents.ArmyStrategy{agents.S2FocusFire, agents.S3Cohesion}
	game.Compositions = []config.Composition{config.Presets["snipers"], config.Presets["tanks"]}
	a, b := PlayGames(game, 5), PlayGames(game, 5)
	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) {
			t.Errorf("seed %d: %+v then %+v", a[i].Seed, a[i], b[i])
		}
	}
}

// More strategies than compositions (or fewer) is refused with a clear
// message, instead of quietly spawning fewer armies.
func TestCompositionsMatchStrategies(t *testing.T) {
	game := config.Default() // 2 compositions
	game.Map.Symmetry = geometry.DoubleSymmetry
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire, agents.S3Cohesion}
	defer func() {
		got := fmt.Sprint(recover())
		if want := "2 compositions for 4 strategies"; !strings.Contains(got, want) {
			t.Errorf("the error is %q, want it to contain %q", got, want)
		}
	}()
	w := NewGame(game)
	t.Errorf("%d armies were spawned, want an error", len(w.Armies))
	w.Stop()
}
