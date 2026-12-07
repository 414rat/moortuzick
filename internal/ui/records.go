package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"moortuzick/internal/records"
)

func (t *Theme) DrawRecords(dst *ebiten.Image, entries []records.Entry, highlighted int, problem string) {
	x := float64(dst.Bounds().Dx()) / 2
	centerText(dst, "Рекорды", t.title, x, 88, foreground)
	centerText(dst, "ТОП-10 · по очкам, затем по времени", t.caption, x, 137, muted)
	if problem != "" {
		centerText(dst, "Не удалось загрузить рекорды", t.caption, x, 246, accent)
		centerText(dst, fitRecordText(problem, t.small, 800), t.small, x, 281, muted)
		return
	}
	if len(entries) == 0 {
		centerText(dst, "Пока нет рекордов", t.button, x, 267, foreground)
		centerText(dst, "Здесь появятся ваши лучшие результаты", t.caption, x, 307, muted)
		return
	}
	const left, width = float32(80), float32(800)
	vector.FillRect(dst, left, 158, width, 278, panel, false)
	drawText(dst, "№", t.hotkey, 96, 166, muted)
	drawText(dst, "ИГРОК", t.hotkey, 140, 166, muted)
	for _, heading := range []struct {
		label string
		right float64
	}{{"СЧЁТ", 730}, {"ВРЕМЯ", 862}} {
		w, _ := text.Measure(heading.label, t.hotkey, 0)
		drawText(dst, heading.label, t.hotkey, heading.right-w, 166, muted)
	}
	vector.FillRect(dst, left+12, 184, width-24, 1, border, false)
	for i := 0; i < records.Limit; i++ {
		y := float32(190 + i*24)
		ink := foreground
		if i+1 == highlighted {
			vector.FillRect(dst, left, y, width, 24, color.NRGBA{R: 239, G: 186, B: 98, A: 45}, false)
			ink = accent
		} else if i%2 == 1 {
			vector.FillRect(dst, left, y, width, 24, color.NRGBA{R: 13, G: 21, B: 29, A: 80}, false)
		}
		drawText(dst, fmt.Sprintf("%d", i+1), t.slot, 96, float64(y)+3, muted)
		if i >= len(entries) {
			drawText(dst, "—", t.caption, 140, float64(y)+1, muted)
			continue
		}
		entry := entries[i]
		drawText(dst, fitRecordText(entry.Name, t.caption, 355), t.caption, 140, float64(y)+1, ink)
		score := formatScore(entry.Score)
		face := *t.hud
		scoreWidth, _ := text.Measure(score, &face, 0)
		if scoreWidth > 222 {
			face.Size *= 222 / scoreWidth
			scoreWidth, _ = text.Measure(score, &face, 0)
		}
		drawText(dst, score, &face, 730-scoreWidth, float64(y)+1, ink)
		duration := formatSurvivalTime(float64(entry.SurvivalSeconds))
		timeWidth, _ := text.Measure(duration, t.caption, 0)
		drawText(dst, duration, t.caption, 862-timeWidth, float64(y)+1, ink)
	}
}

func (t *Theme) DrawRecordPrompt(dst *ebiten.Image, rank int, entry records.Entry, status string, failed bool) {
	w, h := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
	vector.FillRect(dst, 0, 0, w, h, color.NRGBA{A: 220}, false)
	vector.FillRect(dst, w/2-340, 72, 680, 398, border, false)
	vector.FillRect(dst, w/2-339, 73, 678, 396, panel, false)
	x := float64(w) / 2
	if rank >= 1 && rank <= records.Limit {
		centerText(dst, "Вы вошли в топ-10!", t.title, x, 116, accent)
		centerText(dst, fmt.Sprintf("Ваш результат — место №%d", rank), t.hud, x, 169, foreground)
	} else {
		centerText(dst, "Сохранить результат", t.title, x, 116, foreground)
		centerText(dst, "Результат завершённой партии", t.caption, x, 169, muted)
	}
	result := "Счёт: " + formatScore(entry.Score) + "     Время: " + formatSurvivalTime(float64(entry.SurvivalSeconds))
	centerText(dst, fitRecordText(result, t.caption, 624), t.caption, x, 205, foreground)
	drawText(dst, "Имя игрока", t.caption, x-260, 231, foreground)
	ink := muted
	if failed {
		ink = accent
	}
	centerText(dst, fitRecordText(status, t.small, 624), t.small, x, 331, ink)
	centerText(dst, "Enter — сохранить   •   Esc — пропустить", t.small, x, 514, muted)
}

func (t *Theme) DrawRecordsHint(dst *ebiten.Image) {
	centerText(dst, "Esc — главное меню", t.small, float64(dst.Bounds().Dx())/2, 520, muted)
}

func fitRecordText(label string, face text.Face, maximum float64) string {
	if width, _ := text.Measure(label, face, 0); width <= maximum {
		return label
	}
	runes := []rune(label)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		short := string(runes) + "…"
		if width, _ := text.Measure(short, face, 0); width <= maximum {
			return short
		}
	}
	return "…"
}
