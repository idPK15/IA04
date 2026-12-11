package gui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
)

const (
	boardX    = 32
	boardY    = 146
	boardSize = 540
	sideX     = 600
	sideWidth = 424
)

var camps = [...]struct {
	name   string
	accent color.RGBA
}{
	{"Aurore", color.RGBA{255, 190, 104, 255}},
	{"Éclipse", color.RGBA{111, 201, 255, 255}},
}

var (
	pauseButton   = rect(620, 459, 174, 42)
	stepButton    = rect(806, 459, 198, 42)
	slowerButton  = rect(620, 516, 174, 42)
	fasterButton  = rect(806, 516, 198, 42)
	replayButton  = rect(620, 495, 384, 40)
	newSeedButton = rect(620, 545, 384, 40)
	editButton    = rect(620, 595, 384, 40)
)

func drawEmblem(dst *ebiten.Image, i, x, y, size int) {
	cx, cy, radius := float32(x)+float32(size)/2, float32(y)+float32(size)/2, float32(size)/2
	accent := camps[i].accent
	if i == 0 {
		vector.DrawFilledCircle(dst, cx, cy, radius*0.49, accent, true)
		vector.StrokeCircle(dst, cx, cy, radius*0.86, radius*0.15, accent, true)
		return
	}
	radius *= 0.8
	points := [][2]float32{{cx, cy - radius}, {cx + radius, cy}, {cx, cy + radius}, {cx - radius, cy}}
	for j, p := range points {
		next := points[(j+1)%len(points)]
		vector.StrokeLine(dst, p[0], p[1], next[0], next[1], radius*0.25, accent, true)
	}
}

func (g *Game) drawCounts(dst *ebiten.Image, x, y int, count [3]int, accent color.RGBA) {
	for i, name := range [...]string{"rover lourd", "robot de terrain", "sentinelle optique"} {
		columnX := x + i*128
		g.label(dst, fmt.Sprintf("%d", count[i]), columnX, y, 16, accent, true)
		g.label(dst, name, columnX+25, y+1, 13, muted, false)
	}
}

func (g *Game) drawBattle(dst *ebiten.Image) {
	fill(dst, rect(32, 29, 48, 4), primary)
	g.label(dst, scenarioTitle, 32, 43, 36, ink, true)
	state := "En cours"
	if g.result.Finished {
		state = "Partie terminée"
	} else if g.paused {
		state = "En pause"
	}
	g.label(dst, fmt.Sprintf("Tour %d / %d  ·  Graine %d  ·  %s",
		g.w.TurnCount, g.w.MaxTurns, g.active.Map.Seed, state), 34, 96, 19, muted, false)
	drawRelay(dst)

	size := len(g.w.Grid)
	tile := boardSize / size
	box(dst, rect(boardX-1, boardY-1, size*tile+2, size*tile+2), border, panel)
	for y := range size {
		for x := range size {
			g.drawTile(dst, geometry.Pos{X: x, Y: y}, tile)
		}
	}
	var totals [2]int
	var counts [2][3]int
	for _, unit := range g.w.Units {
		g.drawUnit(dst, unit, tile)
		i := unit.Allegiance - 1
		totals[i]++
		for j, kind := range unitTypes {
			if unit.UnitType == kind {
				counts[i][j]++
			}
		}
	}
	g.label(dst, "T Rover lourd   ·   I Robot de terrain   ·   S Sentinelle optique", 32, 702, 15, muted, false)
	for i, camp := range camps {
		y := boardY + i*125
		box(dst, rect(sideX, y, sideWidth, 112), border, panel)
		drawEmblem(dst, i, sideX+20, y+16, 23)
		g.label(dst, camp.name, sideX+55, y+12, 24, camp.accent, true)
		remaining := fmt.Sprintf("%d en jeu", totals[i])
		if g.result.Finished {
			remaining = fmt.Sprintf("%d survivants", totals[i])
			if totals[i] == 1 {
				remaining = "1 survivant"
			}
		}
		g.label(dst, remaining, sideX+288, y+16, 19, ink, true)
		strategy := g.active.Strategies[i]
		g.label(dst, fmt.Sprintf("S%d · %s", strategy, strategyLabels[strategy]), sideX+20, y+47, 16, ink, false)
		g.drawCounts(dst, sideX+20, y+77, counts[i], camp.accent)
	}
	if g.result.Finished {
		g.drawResult(dst)
	} else {
		g.drawControls(dst)
	}
}

func drawRelay(dst *ebiten.Image) {
	const x, y = 954, 76
	vector.StrokeCircle(dst, x, y, 44, 1, border, true)
	vector.StrokeCircle(dst, x, y, 34, 1, hoverFill, true)
	vector.StrokeLine(dst, x-10, y+28, x+10, y+28, 2, muted, true)
	vector.StrokeLine(dst, x, y+28, x, y+5, 2, muted, true)
	vector.StrokeLine(dst, x-20, y-2, x+11, y+15, 3, primary, true)
	vector.StrokeLine(dst, x-3, y+7, x+6, y-10, 2, primary, true)
	vector.DrawFilledCircle(dst, x+6, y-10, 3, primary, true)
}

func (g *Game) drawControls(dst *ebiten.Image) {
	box(dst, rect(sideX, 398, sideWidth, 288), border, panel)
	g.label(dst, fmt.Sprintf("Vitesse · %d / %d", g.speedIdx+1, len(ticksPerTurn)), sideX+20, 415, 22, ink, true)
	pauseLabel := "Pause · Espace"
	if g.paused {
		pauseLabel = "Reprendre · Espace"
	}
	g.button(dst, pauseButton, pauseLabel, primary, g.paused)
	g.button(dst, stepButton, "Un tour · N", primary, false)
	g.button(dst, slowerButton, "Ralentir · ↓", primary, false)
	g.button(dst, fasterButton, "Accélérer · ↑", primary, false)
	g.label(dst, "R  Rejouer à l’identique", sideX+20, 582, 15, muted, false)
	g.label(dst, "Les panneaux et antennes bloquent les cases.", sideX+20, 639, 15, muted, false)
}

func (g *Game) drawResult(dst *ebiten.Image) {
	box(dst, rect(sideX, 398, sideWidth, 288), border, panel)
	title, detail, accent := "Match nul", g.result.Description, ink
	if g.result.Winner != nil {
		camp := camps[g.result.Winner.Allegiance-1]
		title, detail, accent = camp.name+" gagne", "Victoire par élimination", camp.accent
	} else {
		switch g.result.Cause {
		case world.MutualElimination:
			detail = "Élimination simultanée de toutes les unités"
		case world.TurnLimit:
			detail = "Limite de tours atteinte"
		}
	}
	g.label(dst, title, sideX+20, 415, 25, accent, true)
	g.label(dst, detail, sideX+20, 454, 16, muted, false)
	g.button(dst, replayButton, "Rejouer à l’identique", primary, true)
	g.button(dst, newSeedButton, "Nouvelle graine", primary, false)
	g.button(dst, editButton, "Modifier les armées", primary, false)
	if g.message != "" {
		g.drawMessage(dst, g.message, sideX+20, 641, 51)
	}
}

func (g *Game) drawTile(dst *ebiten.Image, p geometry.Pos, tile int) {
	x, y := boardX+p.X*tile, boardY+p.Y*tile
	steel := color.RGBA{35, 51, 65, 255}
	if (p.X+p.Y)%2 == 0 {
		steel = color.RGBA{39, 57, 72, 255}
	}
	box(dst, rect(x, y, tile, tile), background, steel)
	bolt := color.RGBA{76, 96, 113, 255}
	fill(dst, rect(x+4, y+4, 2, 2), bolt)
	fill(dst, rect(x+tile-6, y+tile-6, 2, 2), bolt)
	if !g.w.IsObstacle(p) {
		return
	}

	damaged := color.RGBA{170, 123, 87, 255}
	box(dst, rect(x+5, y+5, tile-10, tile-10), bolt, inputFill)
	if (p.X*7+p.Y*3)%2 == 0 {
		for i := 10; i < tile-16; i += 8 {
			vector.StrokeLine(dst, float32(x+i), float32(y+tile-12),
				float32(x+i+7), float32(y+12), 2, damaged, true)
		}
	} else {
		cx, cy := float32(x+tile/2), float32(y+tile/2)
		vector.StrokeLine(dst, cx-8, cy+13, cx+8, cy+13, 2, bolt, true)
		vector.StrokeLine(dst, cx, cy+13, cx, cy-8, 2, bolt, true)
		vector.StrokeLine(dst, cx-12, cy-6, cx+8, cy+3, 3, damaged, true)
		vector.DrawFilledCircle(dst, cx-1, cy-9, 3, damaged, true)
	}
}

func (g *Game) drawUnit(dst *ebiten.Image, u *agents.Unit, tile int) {
	x, y := boardX+u.Position.X*tile, boardY+u.Position.Y*tile
	i := u.Allegiance - 1
	accent := camps[i].accent
	team := teamOf(u.Allegiance)
	fill(dst, rect(x+2, y+3, 2, tile-8), accent)
	drawEmblem(dst, i, x+tile-14, y+4, 9)

	scale := float64(tile-10) / srcTile
	drawSprite := func(id int) {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(x+5), float64(y+3))
		dst.DrawImage(g.sprites.tile(id), op)
	}
	marker := "I"
	switch u.UnitType {
	case agents.Tank:
		marker = "T"
		drawSprite(team.tank)
	case agents.Sniper:
		marker = "S"
		drawSprite(tileReticle)
		cx, cy := x+tile/2, y+tile/2
		fill(dst, rect(cx-11, cy+8, 22, 4), accent)
		fill(dst, rect(cx-2, cy, 4, 8), accent)
		box(dst, rect(cx-10, cy-10, 20, 11), accent, inputFill)
		fill(dst, rect(cx+3, cy-7, 4, 5), accent)
	default:
		drawSprite(team.soldier[(g.frame/30+u.Position.X+u.Position.Y)%2])
	}
	g.label(dst, marker, x+6, y+3, 13, ink, true)
	if u.Army != nil && u.Army.General == u {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x+tile-17), float64(y+14))
		dst.DrawImage(g.sprites.tile(team.flag), op)
	}
	ratio := float64(u.LifePoints) / float64(g.maxHP[u])
	fill(dst, rect(x+6, y+tile-8, tile-12, 4), inputFill)
	fill(dst, rect(x+6, y+tile-8, int(float64(tile-12)*ratio), 4), accent)
}
