package sim

import (
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"testing"
)

// The measures of real games are consistent, army by army.
func TestArmyStats(t *testing.T) {
	game := config.Default()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	game.Compositions = []config.Composition{config.Presets["balanced"], config.Presets["snipers"]}
	game.Map.Seed = 1
	eliminated, eliminatedShooting := 0, 0
	for _, s := range PlayGames(game, 40) {
		if len(s.Armies) != 2 {
			t.Fatalf("seed %d: %d army stats, want 2", s.Seed, len(s.Armies))
		}
		for i, a := range s.Armies {
			startHP := 0
			for _, u := range game.Compositions[i] {
				startHP += agents.NewUnit(agents.Coordinated, i+1, u).LifePoints
			}
			if a.Wasted < 0 || a.Wasted > a.Shots {
				t.Errorf("seed %d, army %d: %d wasted for %d shots", s.Seed, i+1, a.Wasted, a.Shots)
			}
			if a.Alive < 0 || a.Alive > len(game.Compositions[i]) || a.HP < 0 || a.HP > startHP {
				t.Errorf("seed %d, army %d: %d alive with %d HP (%d at start)", s.Seed, i+1, a.Alive, a.HP, startHP)
			}
			if (a.Alive == 0) != (a.HP == 0) {
				t.Errorf("seed %d, army %d: %d alive but %d HP", s.Seed, i+1, a.Alive, a.HP)
			}
			lost := s.Winner != 0 && s.Winner != i+1 ||
				s.Winner == 0 && s.Description == "match nul : toutes les armées sont éliminées"
			if lost {
				eliminated++
				if a.Alive != 0 || a.HP != 0 {
					t.Errorf("seed %d, eliminated army %d: alive %d, hp %d, want 0", s.Seed, i+1, a.Alive, a.HP)
				}
				if a.Shots > 0 {
					eliminatedShooting++
				}
			}
		}
		if s.Winner != 0 && s.Armies[s.Winner-1].Alive != s.Survivors {
			t.Errorf("seed %d: winner has %d alive, %d survivors", s.Seed, s.Armies[s.Winner-1].Alive, s.Survivors)
		}
	}
	if eliminated == 0 || eliminatedShooting == 0 {
		t.Errorf("%d eliminated armies, %d of them with shots: the games don't test it", eliminated, eliminatedShooting)
	}
}

// Army 1's shots go to Armies[0] and army 2's to Armies[1]: the same game,
// played turn by turn here and counted by allegiance, gives the same numbers.
// Some seeds give the two armies different numbers, so a swap would show.
func TestShotsGoToTheirArmy(t *testing.T) {
	game := config.Default()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	game.Compositions = []config.Composition{config.Presets["balanced"], config.Presets["snipers"]}
	differ := 0
	for seed := int64(1); seed <= 10; seed++ {
		game.Map.Seed = seed
		w := NewGame(game)
		shots := map[int]int{}  // by allegiance
		wasted := map[int]int{} // by allegiance
		alive := map[int]int{}
		for !w.CheckResult().Finished {
			w.Turn()
			for _, shot := range w.LastShots {
				shots[shot.Allegiance]++
				if !shot.Hit {
					wasted[shot.Allegiance]++
				}
			}
		}
		for _, u := range w.Units {
			alive[u.Allegiance]++
		}
		w.Stop()

		_, stats := RunGameStats(NewGame(game), 2)
		for i, a := range stats {
			if a.Shots != shots[i+1] || a.Wasted != wasted[i+1] || a.Alive != alive[i+1] {
				t.Errorf("seed %d, column %d: shots %d, wasted %d, alive %d; army %d: %d, %d, %d",
					seed, i+1, a.Shots, a.Wasted, a.Alive, i+1, shots[i+1], wasted[i+1], alive[i+1])
			}
		}
		if shots[1] != shots[2] {
			differ++
		}
	}
	if differ == 0 {
		t.Errorf("both armies always shot as often: the test can't see a swap")
	}
}

// Measuring a game doesn't change it: same seed, same game as RunGame.
func TestStatsDontChangeTheGame(t *testing.T) {
	strategies := []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	for seed := int64(1); seed <= 5; seed++ {
		game := config.Default()
		game.Map.Seed = seed
		game.Strategies = strategies
		w1, w2 := NewGame(game), NewGame(game)
		r1 := RunGame(w1)
		r2, _ := RunGameStats(w2, 2)
		if w1.TurnCount != w2.TurnCount || r1.Description != r2.Description || (r1.Winner == nil) != (r2.Winner == nil) {
			t.Errorf("seed %d: %d turns (%s) without stats, %d turns (%s) with", seed, w1.TurnCount, r1.Description, w2.TurnCount, r2.Description)
		}
	}
}
