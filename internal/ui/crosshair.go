package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	crosshairInnerRadius  = 5.0
	crosshairOuterRadius  = 12.0
	crosshairHalfLength   = 18.0
	crosshairLineWidth    = 1.2
	crosshairOutlineWidth = 3.2
)

// DrawCrosshair draws a high contrast reticle centered on the logical cursor
// position. The caller clips the destination to the playable area.
func DrawCrosshair(dst *ebiten.Image, position image.Point) {
	x, y := float32(position.X), float32(position.Y)
	outline := color.NRGBA{R: 8, G: 14, B: 22, A: 230}
	ink := color.NRGBA{R: 232, G: 243, B: 247, A: 255}
	for _, radius := range [...]float32{crosshairInnerRadius, crosshairOuterRadius} {
		vector.StrokeCircle(dst, x, y, radius, crosshairOutlineWidth, outline, true)
		vector.StrokeCircle(dst, x, y, radius, crosshairLineWidth, ink, true)
	}
	vector.StrokeLine(dst, x-crosshairHalfLength, y, x+crosshairHalfLength, y, crosshairOutlineWidth, outline, true)
	vector.StrokeLine(dst, x, y-crosshairHalfLength, x, y+crosshairHalfLength, crosshairOutlineWidth, outline, true)
	vector.StrokeLine(dst, x-crosshairHalfLength, y, x+crosshairHalfLength, y, crosshairLineWidth, ink, true)
	vector.StrokeLine(dst, x, y-crosshairHalfLength, x, y+crosshairHalfLength, crosshairLineWidth, ink, true)
}
