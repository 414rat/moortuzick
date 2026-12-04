package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (s *playScreen) drawFlames(dst *ebiten.Image) {
	for i := range s.flames {
		fire := &s.flames[i]
		position := fire.position
		if index := s.walkerIndex(fire.targetID); fire.targetID != 0 && index >= 0 {
			position = s.moortuzicks[index].sectionTransform(fire.section).point(fire.local)
		}
		fade := min(1, max(0, (fire.lifetime-fire.age)/0.4))
		pulse := 0.9 + 0.1*math.Sin(fire.age*19+fire.phase)
		scale := float32(fire.visualScale())
		height := float32(flameHeight*pulse) * scale
		x, y := float32(position.x), float32(position.y)
		sway := float32(1.3*math.Sin(fire.age*23+fire.phase)) * scale
		vector.FillCircle(dst, x, y-2*scale, float32(flameHeatRadius)*scale, color.NRGBA{R: 255, G: 84, B: 12, A: uint8(45 * fade)}, true)
		var path vector.Path
		path.MoveTo(x-3*scale, y)
		path.LineTo(x-3.5*scale, y-height*0.4)
		path.LineTo(x+sway, y-height)
		path.LineTo(x+2.5*scale, y-height*0.55)
		path.LineTo(x+3*scale, y)
		path.Close()
		options := &vector.DrawPathOptions{AntiAlias: true}
		options.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 105, B: 15, A: uint8(245 * fade)})
		vector.FillPath(dst, &path, nil, options)
		vector.FillCircle(dst, x, y-2*scale, float32(1.6*pulse)*scale, color.NRGBA{R: 255, G: 237, B: 112, A: uint8(255 * fade)}, true)
	}
}
