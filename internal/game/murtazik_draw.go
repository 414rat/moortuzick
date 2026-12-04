package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (m *murtazik) Draw(dst *ebiten.Image) {
	pose := m.pose()
	shadowScale := m.geometryScale()
	vector.FillRect(dst, float32(m.x-11*shadowScale), float32(m.groundY+1), float32(22*shadowScale), 2, color.NRGBA{A: 90}, false)
	m.drawPose(dst, pose)
	_, _, headSize := m.bodyProportions()
	m.drawHealthBar(dst, pose.head, headSize)
}

// drawPose renders just the figure, also allowing a falling ragdoll to supply
// its physics pose without a platform shadow or a health bar.
func (m *murtazik) drawPose(dst *ebiten.Image, pose murtazikPose) {
	back := shadeMurtazik(m.tint, 0.62)
	joints, face := m.detailColors()
	_, _, headSize := m.bodyProportions()

	m.visitBody(pose, func(part bodyPart) {
		ink := m.tint
		switch part.ink {
		case rearBodyInk:
			ink = back
		case jointBodyInk:
			ink = joints
		}
		if part.from == part.to {
			m.drawDot(dst, part.from, part.radius, ink)
		} else {
			m.drawBone(dst, part.from, part.to, 2*part.radius, ink)
		}
	})

	faceScale := headSize * m.scale / m.geometryScale()
	faceCos, faceSin := math.Cos(pose.headTilt), math.Sin(pose.headTilt)
	facePoint := func(x, y float64) bodyPoint {
		return bodyPoint{
			x: pose.head.x + (x*faceCos-y*faceSin)*faceScale,
			y: pose.head.y + (x*faceSin+y*faceCos)*faceScale,
		}
	}
	m.drawDot(dst, facePoint(1, -1), 0.9*headSize, face)
	m.drawDot(dst, facePoint(4, -1), 0.9*headSize, face)
	m.drawBone(dst, facePoint(2, 2.8), facePoint(4.5, 2.8), headSize, face)
}

func (m *murtazik) drawBone(dst *ebiten.Image, from, to bodyPoint, width float64, clr color.Color) {
	x0, y0 := m.screenPoint(from)
	x1, y1 := m.screenPoint(to)
	vector.StrokeLine(dst, x0, y0, x1, y1, float32(width*m.scale), clr, true)
}

func (m *murtazik) drawDot(dst *ebiten.Image, point bodyPoint, radius float64, clr color.Color) {
	x, y := m.screenPoint(point)
	vector.FillCircle(dst, x, y, float32(radius*m.scale), clr, true)
}

func (m *murtazik) screenPoint(point bodyPoint) (float32, float32) {
	scale := m.geometryScale()
	return float32(m.x + point.x*scale*m.direction), float32(m.groundY + point.y*scale)
}

func shadeMurtazik(clr color.NRGBA, factor float64) color.NRGBA {
	return color.NRGBA{
		R: uint8(float64(clr.R) * factor),
		G: uint8(float64(clr.G) * factor),
		B: uint8(float64(clr.B) * factor),
		A: clr.A,
	}
}
