package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const PlayHeaderHeight = 54

func (t *Theme) DrawPlayHeader(dst *ebiten.Image, title string, healthPercent float64) {
	w := float32(dst.Bounds().Dx())
	vector.FillRect(dst, 0, 0, w, PlayHeaderHeight, color.NRGBA{R: 13, G: 21, B: 29, A: 245}, false)
	vector.FillRect(dst, 0, PlayHeaderHeight-1, w, 1, border, false)
	drawText(dst, title, t.hud, 24, 14, foreground)
	t.drawHealthBar(dst, healthPercent)
	hint := "Esc — меню"
	hintWidth, _ := text.Measure(hint, t.small, 0)
	drawText(dst, hint, t.small, float64(w)-24-hintWidth, 18, muted)
}

func (t *Theme) drawHealthBar(dst *ebiten.Image, percent float64) {
	percent = max(0, min(percent, 100))
	const width, height = float32(220), float32(12)
	x := (float32(dst.Bounds().Dx()) - width) / 2
	fill := color.NRGBA{R: 137, G: 197, B: 124, A: 255}
	if percent <= 50 {
		fill = accent
	}
	if percent <= 20 {
		fill = color.NRGBA{R: 235, G: 69, B: 57, A: 255}
	}
	drawText(dst, "ЗДОРОВЬЕ", t.hotkey, float64(x), 7, muted)
	label := strings.Replace(strconv.FormatFloat(percent, 'f', 1, 64), ".", ",", 1) + "%"
	labelWidth, _ := text.Measure(label, t.hotkey, 0)
	drawText(dst, label, t.hotkey, float64(x+width)-labelWidth, 7, fill)
	vector.FillRect(dst, x, 28, width, height, border, false)
	vector.FillRect(dst, x+1, 29, width-2, height-2, background, false)
	if percent > 0 {
		vector.FillRect(dst, x+1, 29, (width-2)*float32(percent)/100, height-2, fill, false)
	}
}

func (t *Theme) DrawDefeat(dst *ebiten.Image, bounds image.Rectangle) {
	x := float64(bounds.Min.X+bounds.Max.X) / 2
	y := float64(bounds.Min.Y+bounds.Max.Y) / 2
	width := min(float32(bounds.Dx()-48), 520)
	vector.FillRect(dst, float32(x)-width/2, float32(y)-56, width, 112, color.NRGBA{A: 215}, false)
	centerText(dst, "Вы проиграли!", t.title, x+2, y-10+2, color.NRGBA{A: 255})
	centerText(dst, "Вы проиграли!", t.title, x, y-10, color.NRGBA{R: 255, G: 48, B: 40, A: 255})
	centerText(dst, "Esc — главное меню", t.caption, x, y+33, color.NRGBA{R: 198, G: 58, B: 52, A: 255})
}
