package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (m *moortuzick) Draw(dst *ebiten.Image) {
	pose := m.pose()
	shadowScale := m.geometryScale()
	vector.FillRect(dst, float32(m.x-11*shadowScale), float32(m.groundY+1), float32(22*shadowScale), 2, color.NRGBA{A: 90}, false)
	m.drawPose(dst, pose)
	_, _, headSize := m.bodyProportions()
	m.drawHealthBar(dst, pose.head, headSize)
}

// drawPose renders the figure from its supplied pose.
func (m *moortuzick) drawPose(dst *ebiten.Image, pose moortuzickPose) {
	back := shadeMoortuzick(m.tint, 0.62)
	joints, face := m.detailColors()
	draw := func(part bodyPart) {
		ink := m.tint
		switch part.ink {
		case rearBodyInk:
			ink = back
		case jointBodyInk:
			ink = joints
		case faceBodyInk:
			ink = face
		}
		if part.from == part.to {
			m.drawDot(dst, part.from, part.radius, ink)
		} else {
			m.drawBone(dst, part.from, part.to, 2*part.radius, ink)
		}
	}
	m.visitBody(pose, draw)
	m.visitFace(pose, draw)
}

func (m *moortuzick) drawBone(dst *ebiten.Image, from, to bodyPoint, width float64, clr color.Color) {
	x0, y0 := m.screenPoint(from)
	x1, y1 := m.screenPoint(to)
	vector.StrokeLine(dst, x0, y0, x1, y1, float32(width*m.scale), clr, true)
}

func (m *moortuzick) drawDot(dst *ebiten.Image, point bodyPoint, radius float64, clr color.Color) {
	x, y := m.screenPoint(point)
	vector.FillCircle(dst, x, y, float32(radius*m.scale), clr, true)
}

func (m *moortuzick) screenPoint(point bodyPoint) (float32, float32) {
	scale := m.geometryScale()
	return float32(m.x + point.x*scale*m.direction), float32(m.groundY + point.y*scale)
}

func shadeMoortuzick(clr color.NRGBA, factor float64) color.NRGBA {
	return color.NRGBA{
		R: uint8(float64(clr.R) * factor),
		G: uint8(float64(clr.G) * factor),
		B: uint8(float64(clr.B) * factor),
		A: clr.A,
	}
}
