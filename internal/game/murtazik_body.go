package game

type bodyInk uint8

const (
	mainBodyInk bodyInk = iota
	rearBodyInk
	jointBodyInk
)

// A body part is a circle (from == to) or a bone segment. Coordinates follow
// geometryScale, while radius follows scale, just like the drawn line widths.
type bodyPart struct {
	from, to bodyPoint
	radius   float64
	ink      bodyInk
}

func (m *murtazik) bodyProportions() (bodyWidth, limbWidth, headSize float64) {
	switch m.kind {
	case runnerMurtazik:
		return runnerBodyWidthMultiplier, runnerLimbWidthMultiplier, runnerHeadSizeMultiplier
	case bruteMurtazik:
		return bruteBodyWidthMultiplier, bruteLimbWidthMultiplier, bruteHeadSizeMultiplier
	default:
		return 1, 1, 1
	}
}

// Rendering and hit detection use the same body parts and current pose.
// Shadows, facial details, and health bars are not separate body parts.
func (m *murtazik) visitBody(pose murtazikPose, visit func(bodyPart)) {
	bodyWidth, limbWidth, headSize := m.bodyProportions()
	bone := func(from, to bodyPoint, width float64, ink bodyInk) {
		visit(bodyPart{from: from, to: to, radius: width / 2, ink: ink})
	}
	dot := func(point bodyPoint, radius float64, ink bodyInk) {
		visit(bodyPart{from: point, to: point, radius: radius, ink: ink})
	}
	limb := func(part limbPose, ink, joint bodyInk) {
		bone(part.root, part.joint, 2.8*limbWidth, ink)
		bone(part.joint, part.tip, 2.6*limbWidth, ink)
		dot(part.root, 1.8*limbWidth, ink)
		dot(part.joint, 1.8*limbWidth, joint)
		dot(part.tip, 1.4*limbWidth, ink)
	}

	limb(pose.backLeg, rearBodyInk, rearBodyInk)
	bone(pose.backLeg.tip, pose.backToe, 3*limbWidth, rearBodyInk)
	limb(pose.backArm, rearBodyInk, rearBodyInk)
	dot(pose.backArm.tip, 2*limbWidth, rearBodyInk)

	bone(pose.hip, pose.shoulder, 7*bodyWidth, mainBodyInk)
	dot(pose.hip, 3.5*bodyWidth, mainBodyInk)
	dot(pose.shoulder, 3.5*bodyWidth, mainBodyInk)
	if m.kind == bruteMurtazik {
		belly := bodyPoint{
			x: pose.hip.x + (pose.shoulder.x-pose.hip.x)*bruteBellyPosition,
			y: pose.hip.y + (pose.shoulder.y-pose.hip.y)*bruteBellyPosition,
		}
		dot(belly, bruteBellyRadius, mainBodyInk)
	}
	bone(pose.shoulder, pose.neck, 3*limbWidth, mainBodyInk)
	bone(pose.neck, pose.head, 3*limbWidth, mainBodyInk)
	dot(pose.head, 6*headSize, mainBodyInk)

	limb(pose.frontLeg, mainBodyInk, jointBodyInk)
	bone(pose.frontLeg.tip, pose.frontToe, 3*limbWidth, mainBodyInk)
	limb(pose.frontArm, mainBodyInk, jointBodyInk)
	dot(pose.frontArm.tip, 2*limbWidth, mainBodyInk)
}
