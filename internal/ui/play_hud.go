package ui

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const PlayHeaderHeight = 54

// DrawSupplyLabel identifies the reward while keeping it inside the play field.
func (t *Theme) DrawSupplyLabel(dst *ebiten.Image, label string, centerX, y float64, ink color.NRGBA) {
	width, height := text.Measure(label, t.hotkey, 0)
	bounds := dst.Bounds()
	x := max(float64(bounds.Min.X)+4, min(centerX-width/2, float64(bounds.Max.X)-width-4))
	vector.FillRect(dst, float32(x-3), float32(y-1), float32(width+6), float32(height+2), color.NRGBA{R: 13, G: 21, B: 29, A: 220}, false)
	drawText(dst, label, t.hotkey, x, y, ink)
}

func (t *Theme) DrawPlayHeader(dst *ebiten.Image, title string, healthPercent, survivalTime float64, score uint64) {
	w := float32(dst.Bounds().Dx())
	vector.FillRect(dst, 0, 0, w, PlayHeaderHeight, color.NRGBA{R: 13, G: 21, B: 29, A: 245}, false)
	vector.FillRect(dst, 0, PlayHeaderHeight-1, w, 1, border, false)
	drawText(dst, title, t.hud, 24, 5, foreground)
	if healthPercent > 0 {
		drawText(dst, "Esc — меню", t.small, 24, 34, muted)
	}
	t.drawHealthBar(dst, healthPercent)
	timer := "ВРЕМЯ " + formatSurvivalTime(survivalTime)
	timerWidth, _ := text.Measure(timer, t.hud, 0)
	drawText(dst, timer, t.hud, float64(w)-24-timerWidth, 5, foreground)
	scoreLabel := "СЧЁТ " + formatScore(score)
	scoreWidth, _ := text.Measure(scoreLabel, t.hud, 0)
	drawText(dst, scoreLabel, t.hud, float64(w)-24-scoreWidth, 29, foreground)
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

func (t *Theme) DrawDefeat(dst *ebiten.Image, bounds image.Rectangle, survivalTime float64, score uint64, showContinueHint bool) {
	x := float64(bounds.Min.X+bounds.Max.X) / 2
	y := float64(bounds.Min.Y+bounds.Max.Y) / 2
	width := min(float32(bounds.Dx()-48), 520)
	vector.FillRect(dst, float32(x)-width/2, float32(y)-100, width, 200, color.NRGBA{A: 215}, false)
	centerText(dst, "Вы проиграли!", t.title, x+2, y-55+2, color.NRGBA{A: 255})
	centerText(dst, "Вы проиграли!", t.title, x, y-55, color.NRGBA{R: 255, G: 48, B: 40, A: 255})
	centerText(dst, "Продержались: "+formatSurvivalTime(survivalTime), t.caption, x, y-5, foreground)
	centerText(dst, "Счёт: "+formatScore(score), t.hud, x, y+27, foreground)
	if showContinueHint {
		centerText(dst, "Нажмите любую кнопку", t.caption, x, y+70, foreground)
	}
}

func formatScore(score uint64) string {
	digits := strconv.FormatUint(score, 10)
	var label strings.Builder
	for i := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			label.WriteByte(' ')
		}
		label.WriteByte(digits[i])
	}
	return label.String()
}

func formatSurvivalTime(seconds float64) string {
	// Absorb floating-point residue at whole-second simulation boundaries.
	total := int64(max(0, seconds) + 1e-6)
	if total >= 3600 {
		return fmt.Sprintf("%02d:%02d:%02d", total/3600, total/60%60, total%60)
	}
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}
