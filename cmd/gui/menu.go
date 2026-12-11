package gui

import (
	"fmt"
	"image"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"soldier/cmd/agents"
	"soldier/cmd/config"
)

const (
	scenarioTitle = "Le Relais d’Atlas — 2186"
	scenarioIntro = "Sur une station isolée, les expéditions Aurore et Éclipse se disputent l’accès au dernier relais de communication."
	noField       = -1
	seedField     = 2
)

var (
	seedBox      = rect(52, 667, 260, 39)
	launchButton = rect(824, 657, 162, 49)
)

func armyPanelX(army int) int {
	return 32 + army*504
}

func presetButton(army, preset int) image.Rectangle {
	return rect(armyPanelX(army)+20+preset*113, 236, 105, 37)
}

func customButton(army int) image.Rectangle {
	return rect(armyPanelX(army)+20, 286, 130, 39)
}

func customBox(army int) image.Rectangle {
	return rect(armyPanelX(army)+158, 286, 306, 39)
}

func strategyButton(army, strategy int) image.Rectangle {
	return rect(armyPanelX(army)+20+(strategy%3)*151, 463+(strategy/3)*60, 142, 52)
}

func (g *Game) updateSelection() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.selectAt(image.Pt(x, y))
		if g.w != nil {
			return
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		g.selectAll = false
		for {
			g.focus = (g.focus + 1) % (seedField + 1)
			if g.focus == seedField || g.setup.armies[g.focus].custom {
				break
			}
		}
	}

	if g.focus != noField {
		value := &g.setup.seedText
		maxChars := 24
		if g.focus != seedField {
			value = &g.setup.armies[g.focus].customText
			maxChars = 128
		}
		if ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyA) {
			g.selectAll = true
		}
		typed := ebiten.AppendInputChars(nil)
		backspace := inpututil.KeyPressDuration(ebiten.KeyBackspace)
		deleting := backspace == 1 || (backspace >= 24 && backspace%3 == 0) ||
			inpututil.IsKeyJustPressed(ebiten.KeyDelete)
		if len(typed) > 0 || deleting {
			if g.selectAll {
				*value = ""
			} else if deleting && len(*value) > 0 {
				_, size := utf8.DecodeLastRuneInString(*value)
				*value = (*value)[:len(*value)-size]
			}
			g.selectAll = false
			remaining := maxChars - utf8.RuneCountInString(*value)
			*value += string(typed[:min(len(typed), remaining)])
			g.message = ""
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.launch()
	}
}

func (g *Game) selectAt(point image.Point) {
	g.selectAll = false
	g.focus = noField
	g.message = ""
	switch {
	case point.In(launchButton):
		g.launch()
	case point.In(seedBox):
		g.focus = seedField
	default:
		for i := range g.setup.armies {
			g.updateArmyChoice(i, point)
		}
	}
}

func (g *Game) updateArmyChoice(i int, point image.Point) {
	army := &g.setup.armies[i]
	for j, name := range config.PresetNames {
		if point.In(presetButton(i, j)) {
			army.preset, army.custom = name, false
		}
	}
	if point.In(customButton(i)) || point.In(customBox(i)) {
		army.custom = true
		g.focus = i
	}
	for j := range strategyLabels {
		if point.In(strategyButton(i, j)) {
			army.strategy = agents.ArmyStrategy(j)
		}
	}
}

func (g *Game) drawSelection(dst *ebiten.Image) {
	fill(dst, rect(32, 29, 48, 4), primary)
	g.label(dst, scenarioTitle, 32, 43, 41, ink, true)
	g.label(dst, scenarioIntro, 34, 100, 17, muted, false)

	for i, army := range g.setup.armies {
		g.drawArmySelection(dst, i, army)
	}
	box(dst, rect(32, 616, 992, 110), border, panel)
	g.label(dst, "Graine", 52, 638, 17, ink, true)
	g.field(dst, seedBox, g.setup.seedText, "Aléatoire", seedField, true)
	if g.message == "" {
		g.label(dst, "Vide ou 0 : tirage au lancement.", 332, 661, 16, muted, false)
		m := g.setup.base.Map
		symmetry := m.Symmetry.String()
		if symmetry == "vertical" || symmetry == "horizontal" {
			symmetry += "e"
		}
		g.label(dst, fmt.Sprintf("Carte %d × %d · Obstacles %d %% · Symétrie %s",
			m.Size, m.Size, m.ObstacleFrequency, symmetry), 332, 685, 15, muted, false)
	} else {
		g.drawMessage(dst, g.message, 332, 653, 58)
	}
	g.button(dst, launchButton, "Lancer", primary, true)
}

func (g *Game) drawMessage(dst *ebiten.Image, message string, x, y, columns int) {
	line := ""
	for _, word := range strings.Fields(message) {
		if line != "" && utf8.RuneCountInString(line)+utf8.RuneCountInString(word)+1 > columns {
			g.label(dst, line, x, y, 15, warning, false)
			line, y = "", y+20
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	g.label(dst, line, x, y, 15, warning, false)
}

func (g *Game) drawArmySelection(dst *ebiten.Image, i int, army armyChoice) {
	x := armyPanelX(i)
	camp := camps[i]
	box(dst, rect(x, 144, 488, 453), border, panel)
	fill(dst, rect(x+1, 145, 486, 3), camp.accent)
	drawEmblem(dst, i, x+23, 171, 29)
	g.label(dst, camp.name, x+65, 165, 29, ink, true)
	g.label(dst, "Composition", x+20, 208, 16, muted, true)
	for j, name := range config.PresetNames {
		g.button(dst, presetButton(i, j), name, camp.accent, !army.custom && army.preset == name)
	}
	g.button(dst, customButton(i), "Personnalisée", camp.accent, army.custom)
	g.field(dst, customBox(i), army.customText, "Exemple : TTSS", i, army.custom)

	composition, err := army.composition()
	if err != nil {
		g.label(dst, err.Error(), x+20, 358, 15, warning, false)
	} else {
		g.label(dst, fmt.Sprintf("Effectif au départ · %d", len(composition)), x+20, 345, 16, ink, true)
		g.drawCounts(dst, x+20, 377, compositionCounts(composition), camp.accent)
	}
	fill(dst, rect(x+20, 420, 448, 1), border)
	g.label(dst, "Stratégie", x+20, 434, 16, muted, true)
	for j, name := range strategyLabels {
		r := strategyButton(i, j)
		selected := int(army.strategy) == j
		g.button(dst, r, "", camp.accent, selected)
		fg := ink
		if selected {
			fg = background
		}
		g.centered(dst, fmt.Sprintf("S%d", j), rect(r.Min.X, r.Min.Y+4, r.Dx(), 22), 16, fg)
		g.centered(dst, name, rect(r.Min.X, r.Min.Y+25, r.Dx(), 20), 13, fg)
	}
}
