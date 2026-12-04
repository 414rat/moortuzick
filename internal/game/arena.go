package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	arenaHeight       = 396
	platformCount     = 4
	firstPlatformY    = 120
	platformSpacing   = 82
	platformThickness = 16
)

// Platform bounds also define the future walking surfaces for the moortuzicks.
type arena struct {
	platforms [platformCount]image.Rectangle
}

func newArena() arena {
	a := arena{}
	for i := range a.platforms {
		y := firstPlatformY + i*platformSpacing
		a.platforms[i] = image.Rect(0, y, Width, y+platformThickness)
	}
	return a
}

func (a *arena) Draw(dst *ebiten.Image) {
	drawArenaBackground(dst)
	for _, bounds := range a.platforms {
		drawPlatform(dst, bounds)
	}
}

func drawArenaBackground(dst *ebiten.Image) {
	// Distant buildings and haze stay behind the four playable platforms.
	for y := 0; y < arenaHeight; y += 12 {
		shade := uint8(y * 16 / arenaHeight)
		clr := color.NRGBA{R: 18 + shade/2, G: 29 + shade, B: 41 + shade, A: 255}
		vector.FillRect(dst, 0, float32(y), Width, float32(min(12, arenaHeight-y)), clr, false)
	}
	vector.FillCircle(dst, 806, 91, 44, color.NRGBA{R: 170, G: 195, B: 170, A: 9}, true)
	vector.FillCircle(dst, 806, 91, 33, color.NRGBA{R: 170, G: 195, B: 170, A: 16}, true)
	vector.FillCircle(dst, 806, 91, 25, color.NRGBA{R: 151, G: 173, B: 157, A: 255}, true)
	vector.FillCircle(dst, 797, 85, 6, color.NRGBA{R: 125, G: 151, B: 140, A: 255}, true)
	vector.FillCircle(dst, 814, 100, 4, color.NRGBA{R: 125, G: 151, B: 140, A: 255}, true)

	buildings := [...]struct{ x, width, height int }{
		{-12, 108, 188}, {112, 90, 254}, {222, 130, 170},
		{368, 82, 226}, {470, 124, 280}, {612, 116, 188},
		{750, 92, 238}, {864, 110, 172},
	}
	for i, building := range buildings {
		top := arenaHeight - building.height
		vector.FillRect(dst, float32(building.x), float32(top), float32(building.width), float32(building.height), color.NRGBA{R: 14, G: 24, B: 33, A: 255}, false)
		vector.FillRect(dst, float32(building.x-4), float32(top), float32(building.width+8), 4, color.NRGBA{R: 22, G: 35, B: 44, A: 255}, false)
		for row, y := 0, top+15; y < arenaHeight; row, y = row+1, y+28 {
			for column, x := 0, building.x+14; x < building.x+building.width-8; column, x = column+1, x+22 {
				if (row+column+i)%4 == 0 {
					vector.FillRect(dst, float32(x), float32(y), 5, 9, color.NRGBA{R: 116, G: 143, B: 123, A: 70}, false)
				}
			}
		}
	}
	for _, x := range [...]float32{48, 320, 640, 912} {
		vector.FillRect(dst, x, 54, 8, arenaHeight-54, color.NRGBA{R: 42, G: 57, B: 64, A: 150}, false)
		vector.FillRect(dst, x+2, 54, 1, arenaHeight-54, color.NRGBA{R: 85, G: 105, B: 105, A: 50}, false)
	}
}

func drawPlatform(dst *ebiten.Image, bounds image.Rectangle) {
	x, y, w, h := float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Dx()), float32(bounds.Dy())
	vector.FillRect(dst, x, y+h, w, 7, color.NRGBA{A: 65}, false)
	vector.FillRect(dst, x, y, w, h, color.NRGBA{R: 43, G: 59, B: 67, A: 255}, false)
	vector.FillRect(dst, x, y, w, 4, color.NRGBA{R: 112, G: 138, B: 136, A: 255}, false)
	vector.FillRect(dst, x, y+4, w, 1, color.NRGBA{R: 27, G: 42, B: 49, A: 255}, false)
	vector.FillRect(dst, x, y+h-3, w, 3, color.NRGBA{R: 20, G: 33, B: 41, A: 255}, false)
	for seam := x + 24; seam < x+w; seam += 64 {
		vector.FillRect(dst, seam, y+5, 1, h-8, color.NRGBA{R: 23, G: 38, B: 47, A: 255}, false)
		vector.FillRect(dst, seam+6, y+8, 2, 2, color.NRGBA{R: 110, G: 128, B: 125, A: 255}, false)
		vector.FillRect(dst, seam+52, y+8, 2, 2, color.NRGBA{R: 110, G: 128, B: 125, A: 255}, false)
	}
}
