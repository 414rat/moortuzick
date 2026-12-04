package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"moortuzick/internal/weapon"
)

func newWeaponIcon(kind weapon.Kind, ink, detail color.Color) *ebiten.Image {
	dst := ebiten.NewImage(80, 40)
	switch kind {
	case weapon.Shotgun:
		fillPolygon(dst, ink, 2, 23, 18, 15, 30, 15, 30, 23, 19, 23, 10, 32, 2, 30)
		vector.FillRect(dst, 27, 14, 20, 10, ink, false)
		vector.FillRect(dst, 45, 12, 30, 4, ink, false)
		vector.FillRect(dst, 45, 18, 32, 4, ink, false)
		vector.FillRect(dst, 48, 17, 18, 1, detail, false)
		vector.StrokeLine(dst, 28, 25, 30, 31, 2, ink, true)
		vector.StrokeLine(dst, 30, 31, 39, 31, 2, ink, true)
		vector.StrokeLine(dst, 39, 31, 42, 24, 2, ink, true)
	case weapon.MachineGun:
		fillPolygon(dst, ink, 1, 12, 15, 12, 24, 17, 20, 23, 13, 21, 3, 29, 1, 29)
		vector.FillRect(dst, 20, 12, 30, 12, ink, false)
		vector.FillRect(dst, 49, 14, 24, 5, ink, false)
		vector.FillRect(dst, 70, 12, 7, 9, ink, false)
		vector.FillRect(dst, 25, 6, 18, 3, ink, false)
		vector.FillRect(dst, 25, 8, 3, 5, ink, false)
		vector.FillRect(dst, 40, 8, 3, 5, ink, false)
		fillPolygon(dst, ink, 27, 23, 34, 23, 32, 35, 25, 35)
		vector.FillRect(dst, 39, 24, 13, 12, detail, false)
		for x := float32(42); x < 51; x += 4 {
			vector.FillRect(dst, x, 26, 1, 8, ink, false)
		}
		vector.StrokeLine(dst, 60, 19, 56, 35, 2, ink, true)
		vector.StrokeLine(dst, 60, 19, 69, 35, 2, ink, true)
	case weapon.Bazooka:
		vector.FillRect(dst, 8, 10, 56, 14, ink, false)
		vector.FillRect(dst, 2, 7, 9, 20, ink, false)
		vector.FillRect(dst, 12, 12, 3, 10, detail, false)
		vector.FillRect(dst, 54, 10, 5, 14, detail, false)
		fillPolygon(dst, ink, 64, 10, 77, 17, 64, 24)
		fillPolygon(dst, ink, 30, 24, 38, 24, 35, 37, 28, 37)
		vector.FillRect(dst, 15, 25, 12, 5, ink, false)
		vector.FillRect(dst, 42, 5, 11, 3, ink, false)
		vector.FillRect(dst, 42, 7, 3, 4, ink, false)
	case weapon.Flamethrower:
		vector.FillRect(dst, 3, 10, 11, 25, ink, false)
		vector.FillRect(dst, 6, 6, 5, 4, ink, false)
		vector.FillRect(dst, 5, 17, 7, 3, detail, false)
		vector.StrokeLine(dst, 14, 29, 21, 34, 3, ink, true)
		vector.StrokeLine(dst, 21, 34, 28, 23, 3, ink, true)
		vector.FillRect(dst, 25, 15, 22, 10, ink, false)
		fillPolygon(dst, ink, 28, 25, 34, 25, 31, 36, 25, 36)
		vector.FillRect(dst, 47, 17, 15, 5, ink, false)
		vector.FillRect(dst, 60, 14, 5, 11, ink, false)
		fillPolygon(dst, color.NRGBA{R: 239, G: 103, B: 51, A: 255}, 65, 19, 71, 10, 70, 17, 79, 14, 76, 22, 79, 29, 71, 27, 65, 23)
		fillPolygon(dst, color.NRGBA{R: 255, G: 222, B: 120, A: 255}, 65, 20, 72, 17, 70, 22, 74, 25, 65, 23)
	}
	return dst
}

func fillPolygon(dst *ebiten.Image, clr color.Color, coordinates ...float32) {
	var path vector.Path
	path.MoveTo(coordinates[0], coordinates[1])
	for i := 2; i < len(coordinates); i += 2 {
		path.LineTo(coordinates[i], coordinates[i+1])
	}
	path.Close()
	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, &path, nil, options)
}
