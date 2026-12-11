// Package gui renders the Atlas scenario over the same world as headless.
package gui

import (
	"errors"
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/sim"
	"soldier/cmd/world"
)

const (
	screenWidth  = 1056
	screenHeight = 752
)

var ticksPerTurn = [...]int{120, 60, 30, 15, 6, 2}

// Game implements ebiten.Game. The world is idle between calls to Turn,
// which lets Draw read it after Update has completed.
type Game struct {
	setup     selection
	active    config.Game
	w         *world.World
	result    world.Result
	stopped   bool
	paused    bool
	speedIdx  int
	ticks     int
	frame     int
	focus     int
	selectAll bool
	message   string
	fonts     fonts
	sprites   *sprites
	maxHP     map[*agents.Unit]int
}

func Run() error {
	s, err := loadSprites()
	if err != nil {
		return err
	}
	f, err := loadFonts()
	if err != nil {
		return err
	}
	g := &Game{setup: defaultSelection(), speedIdx: 2, focus: noField, fonts: f, sprites: s}
	defer g.stopWorld()

	width, height := ebiten.Monitor().Size()
	scale := min(1.0, float64(width-48)/screenWidth, float64(height-108)/screenHeight)
	ebiten.SetWindowSize(int(screenWidth*scale), int(screenHeight*scale))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(scenarioTitle)
	return ebiten.RunGame(g)
}

func (g *Game) start(game config.Game) error {
	w, err := sim.NewGameChecked(game)
	if err != nil {
		return err
	}
	g.stopWorld()
	g.active = game
	g.w = w
	g.result = w.CheckResult()
	g.stopped = false
	g.paused = false
	g.ticks = 0
	g.maxHP = make(map[*agents.Unit]int, len(w.Units))
	for _, unit := range w.Units {
		g.maxHP[unit] = unit.LifePoints
	}
	g.setup.seedText = strconv.FormatInt(game.Map.Seed, 10)
	g.message = ""
	if g.result.Finished {
		g.stopWorld()
	}
	return nil
}

func (g *Game) launch() {
	game, err := g.setup.gameConfig()
	if err == nil {
		err = g.start(game)
	}
	g.showError(err)
}

func (g *Game) replay(newSeed bool) {
	game := g.active
	if newSeed {
		game.Map.Seed = config.RandomSeed(game.Map.Seed)
	}
	g.showError(g.start(game))
}

func (g *Game) editArmies() {
	g.stopWorld()
	g.w = nil
	g.focus = noField
	g.selectAll = false
	g.message = ""
}

func (g *Game) showError(err error) {
	if err == nil {
		return
	}
	var capacity world.SpawnCapacityError
	if errors.As(err, &capacity) {
		g.message = fmt.Sprintf("Déploiement impossible : %d unités demandées, %d places accessibles par armée.",
			capacity.Requested, capacity.Available)
		return
	}
	g.message = err.Error()
}

func (g *Game) stopWorld() {
	if g.w != nil && !g.stopped {
		g.w.Stop()
		g.stopped = true
	}
}

func (g *Game) advance() {
	g.w.Turn()
	g.result = g.w.CheckResult()
	if g.result.Finished {
		g.stopWorld()
	}
}

func (g *Game) finishAt(point image.Point) {
	switch {
	case point.In(replayButton):
		g.replay(false)
	case point.In(newSeedButton):
		g.replay(true)
	case point.In(editButton):
		g.editArmies()
	}
}

func (g *Game) Update() error {
	g.frame++
	if g.w == nil {
		g.updateSelection()
		return nil
	}

	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.replay(false)
		return nil
	}
	if g.result.Finished {
		if click {
			x, y := ebiten.CursorPosition()
			g.finishAt(image.Pt(x, y))
		}
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || (click && hovered(pauseButton)) {
		g.paused = !g.paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || (click && hovered(fasterButton)) {
		g.speedIdx = min(g.speedIdx+1, len(ticksPerTurn)-1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || (click && hovered(slowerButton)) {
		g.speedIdx = max(g.speedIdx-1, 0)
	}
	playTurn := inpututil.IsKeyJustPressed(ebiten.KeyN) || (click && hovered(stepButton))
	if !g.paused {
		g.ticks++
		playTurn = playTurn || g.ticks >= ticksPerTurn[g.speedIdx]
	}
	if playTurn {
		g.ticks = 0
		g.advance()
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	if g.w == nil {
		g.drawSelection(screen)
		return
	}
	g.drawBattle(screen)
}

func (g *Game) Layout(_, _ int) (int, int) {
	return screenWidth, screenHeight
}
