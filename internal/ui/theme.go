package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"moortuzick/internal/assets"
)

var (
	background = color.NRGBA{R: 18, G: 24, B: 35, A: 255}
	panel      = color.NRGBA{R: 28, G: 37, B: 51, A: 255}
	border     = color.NRGBA{R: 49, G: 62, B: 80, A: 255}
	foreground = color.NRGBA{R: 237, G: 240, B: 244, A: 255}
	muted      = color.NRGBA{R: 145, G: 159, B: 179, A: 255}
	accent     = color.NRGBA{R: 239, G: 186, B: 98, A: 255}
	accentDown = color.NRGBA{R: 209, G: 153, B: 65, A: 255}
)

type Theme struct {
	title   *text.GoTextFace
	caption *text.GoTextFace
	button  *text.GoTextFace
	hint    *text.GoTextFace
	hud     *text.GoTextFace
	small   *text.GoTextFace
	slot    *text.GoTextFace
	hotkey  *text.GoTextFace
}

func NewTheme(fonts assets.Fonts) *Theme {
	return &Theme{
		title:   &text.GoTextFace{Source: fonts.Bold, Size: 56},
		caption: &text.GoTextFace{Source: fonts.Regular, Size: 19},
		button:  &text.GoTextFace{Source: fonts.Regular, Size: 25},
		hint:    &text.GoTextFace{Source: fonts.Regular, Size: 17},
		hud:     &text.GoTextFace{Source: fonts.Bold, Size: 20},
		small:   &text.GoTextFace{Source: fonts.Regular, Size: 14},
		slot:    &text.GoTextFace{Source: fonts.Regular, Size: 16},
		hotkey:  &text.GoTextFace{Source: fonts.Bold, Size: 13},
	}
}

func (t *Theme) DrawBackground(dst *ebiten.Image) {
	dst.Fill(background)
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	vector.FillRect(dst, 48, 44, float32(w-96), 1, border, false)
	vector.FillRect(dst, 48, float32(h-76), float32(w-96), 1, border, false)
}

func (t *Theme) DrawHeader(dst *ebiten.Image, title, caption string) {
	x := float64(dst.Bounds().Dx()) / 2
	centerText(dst, title, t.title, x, 139, foreground)
	centerText(dst, caption, t.caption, x, 197, muted)
	vector.FillRect(dst, float32(x)-24, 232, 48, 3, accent, false)
}

func (t *Theme) DrawHint(dst *ebiten.Image, hint string) {
	x := float64(dst.Bounds().Dx()) / 2
	y := float64(dst.Bounds().Dy()) - 41
	centerText(dst, hint, t.hint, x, y, muted)
}

func (t *Theme) drawButton(dst *ebiten.Image, b button, focused, hovered, pressed bool) {
	fill, outline, label := panel, border, foreground
	if hovered {
		outline = accent
	}
	if focused {
		fill, outline, label = accent, accent, background
	}
	if pressed {
		fill, outline, label = accentDown, accentDown, background
	}
	r := b.bounds
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	vector.FillRect(dst, x, y+4, w, h, color.NRGBA{A: 70}, false)
	vector.FillRect(dst, x, y, w, h, outline, false)
	vector.FillRect(dst, x+1, y+1, w-2, h-2, fill, false)
	centerText(dst, b.label, t.button, float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2, label)
}

func centerText(dst *ebiten.Image, label string, face text.Face, x, y float64, clr color.Color) {
	w, h := text.Measure(label, face, 0)
	drawText(dst, label, face, x-w/2, y-h/2, clr)
}

func drawText(dst *ebiten.Image, label string, face text.Face, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, label, face, op)
}
