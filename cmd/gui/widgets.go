package gui

import (
	"bytes"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

var (
	background = color.RGBA{12, 19, 30, 255}
	panel      = color.RGBA{23, 34, 50, 255}
	inputFill  = color.RGBA{14, 24, 38, 255}
	border     = color.RGBA{53, 71, 93, 255}
	buttonFill = color.RGBA{31, 47, 67, 255}
	hoverFill  = color.RGBA{44, 64, 87, 255}
	primary    = color.RGBA{118, 224, 208, 255}
	ink        = color.RGBA{237, 244, 250, 255}
	muted      = color.RGBA{169, 190, 211, 255}
	warning    = color.RGBA{255, 164, 147, 255}
)

type fonts struct {
	regular *text.GoTextFaceSource
	bold    *text.GoTextFaceSource
}

func loadFonts() (fonts, error) {
	regular, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return fonts{}, err
	}
	bold, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	return fonts{regular: regular, bold: bold}, err
}

func rect(x, y, w, h int) image.Rectangle {
	return image.Rect(x, y, x+w, y+h)
}

func hovered(r image.Rectangle) bool {
	x, y := ebiten.CursorPosition()
	return image.Pt(x, y).In(r)
}

func fill(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	vector.DrawFilledRect(dst, float32(r.Min.X), float32(r.Min.Y),
		float32(r.Dx()), float32(r.Dy()), c, false)
}

func box(dst *ebiten.Image, r image.Rectangle, frame, inside color.Color) {
	fill(dst, r, frame)
	fill(dst, r.Inset(1), inside)
}

func (g *Game) label(dst *ebiten.Image, s string, x, y int, size float64, c color.Color, bold bool) {
	source := g.fonts.regular
	if bold {
		source = g.fonts.bold
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, &text.GoTextFace{Source: source, Size: size}, op)
}

func (g *Game) centered(dst *ebiten.Image, s string, r image.Rectangle, size float64, c color.Color) {
	w, h := text.Measure(s, &text.GoTextFace{Source: g.fonts.bold, Size: size}, 0)
	g.label(dst, s, r.Min.X+(r.Dx()-int(w))/2, r.Min.Y+(r.Dy()-int(h))/2, size, c, true)
}

func (g *Game) button(dst *ebiten.Image, r image.Rectangle, s string, accent color.RGBA, selected bool) {
	frame, inside, fg := border, buttonFill, ink
	if hovered(r) {
		inside = hoverFill
	}
	if selected {
		frame, inside, fg = accent, accent, background
		if hovered(r) {
			inside = color.RGBA{accent.R/2 + 127, accent.G/2 + 127, accent.B/2 + 127, 255}
		}
	}
	box(dst, r, frame, inside)
	g.centered(dst, s, r, 15, fg)
}

func (g *Game) field(dst *ebiten.Image, r image.Rectangle, value, placeholder string, index int, enabled bool) {
	frame, inside, fg := border, inputFill, ink
	if !enabled {
		value, fg = "", muted
	}
	if g.focus == index {
		frame = primary
		if g.selectAll {
			inside = hoverFill
		}
	}
	box(dst, r, frame, inside)
	if value == "" {
		value, fg = placeholder, muted
	} else {
		chars := []rune(value)
		face := &text.GoTextFace{Source: g.fonts.regular, Size: 16}
		for len(chars) > 0 {
			width, _ := text.Measure(string(chars), face, 0)
			if int(width) <= r.Dx()-29 {
				break
			}
			chars = chars[1:]
		}
		value = string(chars)
	}
	g.label(dst, value, r.Min.X+12, r.Min.Y+10, 16, fg, false)
	if g.focus == index && g.frame%60 < 30 {
		fill(dst, rect(r.Max.X-8, r.Min.Y+10, 1, r.Dy()-20), primary)
	}
}
