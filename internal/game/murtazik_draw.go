package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (m *murtazik) Draw(dst *ebiten.Image) {
	pose := m.pose()
	back := shadeMurtazik(m.tint, 0.62)
	joints, face := m.detailColors()
	bodyWidth, limbWidth, headSize := 1.0, 1.0, 1.0
	switch m.kind {
	case runnerMurtazik:
		bodyWidth, limbWidth, headSize = runnerBodyWidthMultiplier, runnerLimbWidthMultiplier, runnerHeadSizeMultiplier
	case bruteMurtazik:
		bodyWidth, limbWidth, headSize = bruteBodyWidthMultiplier, bruteLimbWidthMultiplier, bruteHeadSizeMultiplier
	}

	shadowScale := m.geometryScale()
	vector.FillRect(dst, float32(m.x-11*shadowScale), float32(m.groundY+1), float32(22*shadowScale), 2, color.NRGBA{A: 90}, false)
	m.drawLimb(dst, pose.backLeg, back, back, limbWidth)
	m.drawBone(dst, pose.backLeg.tip, pose.backToe, 3*limbWidth, back)
	m.drawLimb(dst, pose.backArm, back, back, limbWidth)
	m.drawDot(dst, pose.backArm.tip, 2*limbWidth, back)

	// A small capsule torso and round head keep the figure schematic.
	m.drawBone(dst, pose.hip, pose.shoulder, 7*bodyWidth, m.tint)
	m.drawDot(dst, pose.hip, 3.5*bodyWidth, m.tint)
	m.drawDot(dst, pose.shoulder, 3.5*bodyWidth, m.tint)
	if m.kind == bruteMurtazik {
		belly := bodyPoint{
			x: pose.hip.x + (pose.shoulder.x-pose.hip.x)*bruteBellyPosition,
			y: pose.hip.y + (pose.shoulder.y-pose.hip.y)*bruteBellyPosition,
		}
		m.drawDot(dst, belly, bruteBellyRadius, m.tint)
	}
	m.drawBone(dst, pose.shoulder, pose.neck, 3*limbWidth, m.tint)
	m.drawBone(dst, pose.neck, pose.head, 3*limbWidth, m.tint)
	m.drawDot(dst, pose.head, 6*headSize, m.tint)

	m.drawLimb(dst, pose.frontLeg, m.tint, joints, limbWidth)
	m.drawBone(dst, pose.frontLeg.tip, pose.frontToe, 3*limbWidth, m.tint)
	m.drawLimb(dst, pose.frontArm, m.tint, joints, limbWidth)
	m.drawDot(dst, pose.frontArm.tip, 2*limbWidth, m.tint)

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

func (m *murtazik) drawLimb(dst *ebiten.Image, limb limbPose, ink, joint color.Color, thickness float64) {
	m.drawBone(dst, limb.root, limb.joint, 2.8*thickness, ink)
	m.drawBone(dst, limb.joint, limb.tip, 2.6*thickness, ink)
	m.drawDot(dst, limb.root, 1.8*thickness, ink)
	m.drawDot(dst, limb.joint, 1.8*thickness, joint)
	m.drawDot(dst, limb.tip, 1.4*thickness, ink)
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
