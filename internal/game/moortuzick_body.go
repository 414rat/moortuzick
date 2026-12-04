package game

import "math"

const (
	moortuzickHeadRadius = 6.0
	moortuzickFootWidth  = 3.0
	// Nominal height at scale 1, including the head and feet, without gait bob or head tilt.
	moortuzickStandingHeight = moortuzickHipHeight + moortuzickTorsoLength + moortuzickNeckLength +
		moortuzickHeadOffset + moortuzickHeadRadius + moortuzickFootWidth/2
)

type bodyInk uint8

const (
	mainBodyInk bodyInk = iota
	rearBodyInk
	jointBodyInk
	faceBodyInk
)

// Sections become separate rigid pieces when a fatal hit severs a joint.
type bodySection uint8

const (
	bodyTorso bodySection = iota
	bodyHead
	bodyBackUpperArm
	bodyBackForearm
	bodyBackHand
	bodyFrontUpperArm
	bodyFrontForearm
	bodyFrontHand
	bodyBackThigh
	bodyBackShin
	bodyBackFoot
	bodyFrontThigh
	bodyFrontShin
	bodyFrontFoot
	bodySectionCount
)

// A body part is a circle (from == to) or a bone segment. Coordinates follow
// geometryScale, while radius follows scale, just like the drawn line widths.
type bodyPart struct {
	from, to bodyPoint
	radius   float64
	ink      bodyInk
	section  bodySection
}

func (m *moortuzick) bodyProportions() (bodyWidth, limbWidth, headSize float64) {
	switch m.kind {
	case runnerMoortuzick:
		return runnerBodyWidthMultiplier, runnerLimbWidthMultiplier, runnerHeadSizeMultiplier
	case bruteMoortuzick:
		return bruteBodyWidthMultiplier, bruteLimbWidthMultiplier, bruteHeadSizeMultiplier
	default:
		return 1, 1, 1
	}
}

// Rendering and hit detection use the same body parts and current pose.
// Shadows, facial details, and health bars are not separate body parts.
func (m *moortuzick) visitBody(pose moortuzickPose, visit func(bodyPart)) {
	bodyWidth, limbWidth, headSize := m.bodyProportions()
	bone := func(from, to bodyPoint, width float64, ink bodyInk, section bodySection) {
		visit(bodyPart{from: from, to: to, radius: width / 2, ink: ink, section: section})
	}
	dot := func(point bodyPoint, radius float64, ink bodyInk, section bodySection) {
		visit(bodyPart{from: point, to: point, radius: radius, ink: ink, section: section})
	}
	limb := func(part limbPose, ink, joint bodyInk, upper, lower bodySection) {
		bone(part.root, part.joint, 2.8*limbWidth, ink, upper)
		bone(part.joint, part.tip, 2.6*limbWidth, ink, lower)
		dot(part.root, 1.8*limbWidth, ink, upper)
		dot(part.joint, 1.8*limbWidth, joint, lower)
		dot(part.tip, 1.4*limbWidth, ink, lower)
	}

	limb(pose.backLeg, rearBodyInk, rearBodyInk, bodyBackThigh, bodyBackShin)
	bone(pose.backLeg.tip, pose.backToe, moortuzickFootWidth*limbWidth, rearBodyInk, bodyBackFoot)
	limb(pose.backArm, rearBodyInk, rearBodyInk, bodyBackUpperArm, bodyBackForearm)
	dot(pose.backArm.tip, 2*limbWidth, rearBodyInk, bodyBackHand)

	bone(pose.hip, pose.shoulder, 7*bodyWidth, mainBodyInk, bodyTorso)
	dot(pose.hip, 3.5*bodyWidth, mainBodyInk, bodyTorso)
	dot(pose.shoulder, 3.5*bodyWidth, mainBodyInk, bodyTorso)
	if m.kind == bruteMoortuzick {
		belly := bodyPoint{
			x: pose.hip.x + (pose.shoulder.x-pose.hip.x)*bruteBellyPosition,
			y: pose.hip.y + (pose.shoulder.y-pose.hip.y)*bruteBellyPosition,
		}
		dot(belly, bruteBellyRadius, mainBodyInk, bodyTorso)
	}
	bone(pose.shoulder, pose.neck, 3*limbWidth, mainBodyInk, bodyTorso)
	bone(pose.neck, pose.head, 3*limbWidth, mainBodyInk, bodyHead)
	dot(pose.head, moortuzickHeadRadius*headSize, mainBodyInk, bodyHead)

	limb(pose.frontLeg, mainBodyInk, jointBodyInk, bodyFrontThigh, bodyFrontShin)
	bone(pose.frontLeg.tip, pose.frontToe, moortuzickFootWidth*limbWidth, mainBodyInk, bodyFrontFoot)
	limb(pose.frontArm, mainBodyInk, jointBodyInk, bodyFrontUpperArm, bodyFrontForearm)
	dot(pose.frontArm.tip, 2*limbWidth, mainBodyInk, bodyFrontHand)
}

func (m *moortuzick) visitFace(pose moortuzickPose, visit func(bodyPart)) {
	_, _, headSize := m.bodyProportions()
	faceScale := headSize * m.scale / m.geometryScale()
	faceCos, faceSin := math.Cos(pose.headTilt), math.Sin(pose.headTilt)
	point := func(x, y float64) bodyPoint {
		return bodyPoint{
			x: pose.head.x + (x*faceCos-y*faceSin)*faceScale,
			y: pose.head.y + (x*faceSin+y*faceCos)*faceScale,
		}
	}
	eye := func(at bodyPoint) {
		visit(bodyPart{from: at, to: at, radius: 0.9 * headSize, ink: faceBodyInk, section: bodyHead})
	}
	eye(point(1, -1))
	eye(point(4, -1))
	visit(bodyPart{from: point(2, 2.8), to: point(4.5, 2.8), radius: headSize / 2, ink: faceBodyInk, section: bodyHead})
}
