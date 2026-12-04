package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	moortuzickHealthBarWidth  = 28.0
	moortuzickHealthBarHeight = 5.0
	moortuzickHealthBarGap    = 2.0
	moortuzickHealthBarBorder = 1.0

	moortuzickHealthyTintRGB  = 0x4CD266
	moortuzickCriticalTintRGB = 0xE84138
)

func (m *moortuzick) healthFraction() float64 {
	if m.maxHealth <= 0 {
		return 0
	}
	return max(0, min(float64(m.health)/float64(m.maxHealth), 1))
}

func (m *moortuzick) takeDamage(damage int) {
	if damage > 0 {
		m.health = max(0, m.health-damage)
	}
}

func (m *moortuzick) drawHealthBar(dst *ebiten.Image, head bodyPoint, headSize float64) {
	const width, height, gap, border = moortuzickHealthBarWidth, moortuzickHealthBarHeight, moortuzickHealthBarGap, moortuzickHealthBarBorder
	headX, headY := m.screenPoint(head)
	radius := float32(moortuzickHeadRadius * headSize * m.scale)
	x := headX - width/2
	y := headY - radius - gap - height
	laneTop := float32(max(float64(playFieldBounds().Min.Y), m.groundY-platformSpacing+platformThickness)) + gap
	// Keep the bar centered and inside its lane, overlapping the head when
	// there is too little space above it. The bar is drawn after the face.
	y = max(y, laneTop)

	fraction := m.healthFraction()
	ink := blendMoortuzickColor(tintFromRGB(moortuzickCriticalTintRGB), tintFromRGB(moortuzickHealthyTintRGB), fraction)
	// The colored outline remains visible even when the bar is empty.
	vector.FillRect(dst, x, y, width, height, ink, false)
	vector.FillRect(dst, x+border, y+border, width-2*border, height-2*border, color.NRGBA{R: 14, G: 18, B: 21, A: 255}, false)
	if fraction > 0 {
		vector.FillRect(dst, x+border, y+border, (width-2*border)*float32(fraction), height-2*border, ink, false)
	}
}
