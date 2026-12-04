package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func (t *Theme) DrawAppVersion(dst *ebiten.Image, version string) {
	label := "Версия " + version
	width, _ := text.Measure(label, t.small, 0)
	drawText(dst, label, t.small, float64(dst.Bounds().Max.X-48)-width, float64(dst.Bounds().Max.Y-24), muted)
}
