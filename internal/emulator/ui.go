package emulator

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) layoutButtons(sw, sh int) {
	btnH := 32
	gap := 8
	margin := 16

	widths := []int{100, 124, 124, 190, 36, 136, 36}
	buttons := []*Button{
		g.debugToggleBtn,
		g.loadROMBtn,
		g.loadConfigBtn,
		nil, // cpuTypeSelector
		g.speedDownBtn,
		g.speedLabelBtn,
		g.speedUpBtn,
	}

	totalW := gap * (len(widths) - 1)
	for _, w := range widths {
		totalW += w
	}

	x := (sw - totalW) / 2
	y := sh - btnH - margin

	for i, w := range widths {
		rect := image.Rect(x, y, x+w, y+btnH)
		if buttons[i] != nil {
			buttons[i].Rect = rect
		} else {
			g.cpuTypeSelector.Rect = rect
		}
		x += w + gap
	}
}

func drawTextBox(dst *ebiten.Image, s string, face text.Face, lineHeight, x, y float64, alignRight bool) {
	tw, th := text.Measure(s, face, lineHeight)
	bx := x
	if alignRight {
		bx = x - tw
	}

	padding := 4.0
	vector.FillRect(dst,
		float32(bx-padding), float32(y-padding),
		float32(tw+padding*2), float32(th+padding*2),
		color.RGBA{0, 0, 0, 160}, false)

	op := &text.DrawOptions{}
	op.LineSpacing = lineHeight
	op.GeoM.Translate(bx, y)
	text.Draw(dst, s, face, op)
}

func drawCenteredTextBox(dst *ebiten.Image, s string, face text.Face, lineHeight, screenW, screenH float64) {
	tw, th := text.Measure(s, face, lineHeight)

	padding := 8.0

	x := (screenW - tw) / 2
	y := (screenH - th) / 2

	vector.FillRect(
		dst,
		float32(x-padding),
		float32(y-padding),
		float32(tw+padding*2),
		float32(th+padding*2),
		color.RGBA{0, 0, 0, 180},
		false,
	)

	op := &text.DrawOptions{}
	op.LineSpacing = lineHeight
	op.GeoM.Translate(x, y)
	text.Draw(dst, s, face, op)
}
