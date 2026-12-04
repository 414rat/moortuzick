package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"moortuzick/internal/ui"
)

func (kit *supply) Draw(dst *ebiten.Image, theme *ui.Theme) {
	x, y := float32(kit.position.x), float32(kit.position.y)
	tint := kit.kind.tint()
	canopyX := x + float32(3*math.Sin(kit.age*2.2+kit.phase))
	canopyY := y - 22
	cord := color.NRGBA{R: 190, G: 205, B: 192, A: 230}
	vector.StrokeLine(dst, canopyX-20, canopyY, x-6, y-supplyBodyHeight/2, 1, cord, true)
	vector.StrokeLine(dst, canopyX, canopyY, x, y-supplyBodyHeight/2, 1, cord, true)
	vector.StrokeLine(dst, canopyX+20, canopyY, x+6, y-supplyBodyHeight/2, 1, cord, true)
	var canopy vector.Path
	for i := 0; i <= 16; i++ {
		angle := math.Pi * (1 - float64(i)/16)
		px := canopyX + float32(20*math.Cos(angle))
		py := canopyY - float32(16*math.Sin(angle))
		if i == 0 {
			canopy.MoveTo(px, py)
		} else {
			canopy.LineTo(px, py)
		}
	}
	canopy.LineTo(canopyX+10, canopyY-3)
	canopy.LineTo(canopyX, canopyY)
	canopy.LineTo(canopyX-10, canopyY-3)
	canopy.Close()
	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(color.NRGBA{R: 128 + tint.R/2, G: 128 + tint.G/2, B: 128 + tint.B/2, A: 255})
	vector.FillPath(dst, &canopy, nil, options)
	vector.StrokeLine(dst, canopyX, canopyY-16, canopyX-10, canopyY-3, 1, cord, true)
	vector.StrokeLine(dst, canopyX, canopyY-16, canopyX, canopyY, 1, cord, true)
	vector.StrokeLine(dst, canopyX, canopyY-16, canopyX+10, canopyY-3, 1, cord, true)
	left, top := x-supplyBodyWidth/2, y-supplyBodyHeight/2
	vector.FillRect(dst, left+1.5, top+1.5, supplyBodyWidth, supplyBodyHeight, color.NRGBA{A: 90}, false)
	vector.FillRect(dst, left, top, supplyBodyWidth, supplyBodyHeight, tint, false)
	inside := color.NRGBA{R: 28 + tint.R/8, G: 28 + tint.G/8, B: 28 + tint.B/8, A: 255}
	if kit.kind == supplyMedkit {
		inside = color.NRGBA{R: 239, G: 242, B: 218, A: 255}
	}
	vector.FillRect(dst, left+1, top+1, supplyBodyWidth-2, supplyBodyHeight-2, inside, false)
	kit.kind.drawMarker(dst, x, y, tint)
	vector.FillRect(dst, x-10, y+supplyBodyHeight/2+4, 20, 3, color.NRGBA{R: 24, G: 43, B: 34, A: 255}, false)
	vector.FillRect(dst, x-9, y+supplyBodyHeight/2+5, 18*float32(kit.health)/supplyMaxHealth, 1, tint, false)
	label := fmt.Sprintf("+%d HP", supplyHealing)
	if kit.kind != supplyMedkit {
		kind, amount := kit.kind.ammoReward()
		label = fmt.Sprintf("%d · %s +%d", int(kind)+1, kind.String(), amount)
	}
	theme.DrawSupplyLabel(dst, label, float64(x), float64(y)+supplyBodyHeight/2+11, tint)
}

func (kind supplyKind) tint() color.NRGBA {
	switch kind {
	case supplyMedkit:
		return color.NRGBA{R: 65, G: 168, B: 91, A: 255}
	case supplyShotgunAmmo:
		return color.NRGBA{R: 239, G: 190, B: 75, A: 255}
	case supplyMachineGunAmmo:
		return color.NRGBA{R: 90, G: 173, B: 235, A: 255}
	case supplyBazookaAmmo:
		return color.NRGBA{R: 238, G: 112, B: 75, A: 255}
	default:
		return color.NRGBA{R: 212, G: 134, B: 240, A: 255}
	}
}

func (kind supplyKind) drawMarker(dst *ebiten.Image, x, y float32, tint color.NRGBA) {
	switch kind {
	case supplyMedkit:
		vector.FillRect(dst, x-1.5, y-4.5, 3, 9, tint, false)
		vector.FillRect(dst, x-4.5, y-1.5, 9, 3, tint, false)
	case supplyShotgunAmmo:
		for _, offset := range [...]float32{-5, 1} {
			vector.FillRect(dst, x+offset, y-4, 4, 8, tint, false)
			vector.FillRect(dst, x+offset, y+2, 4, 2, color.NRGBA{R: 250, G: 232, B: 165, A: 255}, false)
		}
	case supplyMachineGunAmmo:
		for _, offset := range [...]float32{-5, -1, 3} {
			vector.FillRect(dst, x+offset, y-2, 2, 6, tint, false)
			vector.FillCircle(dst, x+offset+1, y-2, 1, tint, true)
		}
	case supplyBazookaAmmo:
		var rocket vector.Path
		rocket.MoveTo(x-6, y-4)
		rocket.LineTo(x-2, y-2)
		rocket.LineTo(x+2, y-2)
		rocket.LineTo(x+6, y)
		rocket.LineTo(x+2, y+2)
		rocket.LineTo(x-2, y+2)
		rocket.LineTo(x-6, y+4)
		rocket.LineTo(x-5, y)
		rocket.Close()
		options := &vector.DrawPathOptions{AntiAlias: true}
		options.ColorScale.ScaleWithColor(tint)
		vector.FillPath(dst, &rocket, nil, options)
	case supplyFlamethrowerAmmo:
		vector.FillRect(dst, x-4, y-3, 8, 8, tint, false)
		vector.StrokeLine(dst, x-2, y-3, x-2, y-5, 1, tint, false)
		vector.StrokeLine(dst, x-2, y-5, x+2, y-5, 1, tint, false)
		vector.StrokeLine(dst, x+2, y-5, x+2, y-3, 1, tint, false)
	}
}
