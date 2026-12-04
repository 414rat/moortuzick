package game

import "math"

const (
	degreesToRadians       = math.Pi / 180
	murtazikLegLength      = 12.0
	murtazikTorsoLength    = 15.0
	murtazikNeckLength     = 4.0
	murtazikHeadOffset     = 6.0
	murtazikFootLength     = 4.0
	murtazikUpperArmLength = 10.5
	murtazikForearmLength  = 9.5

	zombieArmForwardDegrees   = 85.0
	zombieArmSwayDegrees      = 3.0
	zombieElbowBendDegrees    = 6.0
	zombieHeadTiltBackDegrees = 18.0
)

type bodyPoint struct {
	x, y float64
}

type limbPose struct {
	root, joint, tip bodyPoint
}

// Local coordinates are relative to the ground and face right. Drawing mirrors
// them for a leftward walker, including the direction in which knees bend.
type murtazikPose struct {
	hip, shoulder, neck, head bodyPoint
	backLeg, frontLeg         limbPose
	backArm, frontArm         limbPose
	backToe, frontToe         bodyPoint
	headTilt                  float64 // Local face rotation in radians.
}

func (m *murtazik) pose() murtazikPose {
	if m.kind == runnerMurtazik {
		return m.runningPose()
	}
	return m.walkingPose()
}

func (m *murtazik) walkingPose() murtazikPose {
	// The body rises twice per cycle, when the supporting foot passes below it.
	hip := bodyPoint{x: 0, y: -21 + 0.9*math.Cos(4*math.Pi*m.phase)}
	shoulder := bodyPoint{x: 2, y: hip.y - murtazikTorsoLength}
	frontFoot, frontToe := walkingFoot(m.phase)
	backPhase := math.Mod(m.phase+0.5, 1)
	backFoot, backToe := walkingFoot(backPhase)
	backHip := bodyPoint{x: hip.x - 0.8, y: hip.y}
	frontShoulder := shoulder
	backShoulder := bodyPoint{x: shoulder.x - 1.5, y: shoulder.y + 0.5}
	if m.kind == bruteMurtazik {
		frontShoulder.x += bruteShoulderSpread
		backShoulder.x -= bruteShoulderSpread
	}
	armPose := walkingArm
	if m.kind == ordinaryMurtazik {
		armPose = zombieArm
	}

	pose := murtazikPose{
		hip:      hip,
		shoulder: shoulder,
		neck:     bodyPoint{x: 3, y: shoulder.y - murtazikNeckLength},
		head:     bodyPoint{x: 3.2, y: shoulder.y - murtazikNeckLength - murtazikHeadOffset},
		backLeg: limbPose{
			root:  backHip,
			joint: bendingJoint(backHip, backFoot, murtazikLegLength, murtazikLegLength),
			tip:   backFoot,
		},
		frontLeg: limbPose{
			root:  hip,
			joint: bendingJoint(hip, frontFoot, murtazikLegLength, murtazikLegLength),
			tip:   frontFoot,
		},
		backArm:  armPose(backShoulder, backPhase),
		frontArm: armPose(frontShoulder, m.phase),
		backToe:  backToe,
		frontToe: frontToe,
	}
	if m.kind == ordinaryMurtazik {
		tilt := zombieHeadTiltBackDegrees * degreesToRadians
		pose.head = bodyPoint{
			x: pose.neck.x - murtazikHeadOffset*math.Sin(tilt),
			y: pose.neck.y - murtazikHeadOffset*math.Cos(tilt),
		}
		pose.headTilt = -tilt
	}
	return pose
}

func walkingFoot(phase float64) (ankle, toe bodyPoint) {
	if phase < 0.5 {
		// Support: keep the foot on the platform while the body passes over it.
		t := phase * 2
		ankle = bodyPoint{x: murtazikHalfStride * (1 - 2*t)}
		return ankle, bodyPoint{x: ankle.x + murtazikFootLength}
	}
	// Swing: lift the trailing foot, bend the knee, and bring it forward.
	t := (phase - 0.5) * 2
	lift := math.Sin(math.Pi * t)
	smooth := t * t * (3 - 2*t)
	angle := -0.3 * lift
	ankle = bodyPoint{
		x: murtazikHalfStride * (2*smooth - 1),
		y: -5.5 * lift,
	}
	toe = bodyPoint{x: ankle.x + murtazikFootLength*math.Cos(angle), y: ankle.y + murtazikFootLength*math.Sin(angle)}
	return ankle, toe
}

// Two bone lengths stay fixed; the knee is solved from the hip and foot.
func bendingJoint(root, tip bodyPoint, upper, lower float64) bodyPoint {
	dx, dy := tip.x-root.x, tip.y-root.y
	distance := math.Hypot(dx, dy)
	if distance < 0.0001 {
		return bodyPoint{x: root.x + upper, y: root.y}
	}
	reach := max(math.Abs(upper-lower)+0.0001, min(distance, upper+lower-0.0001))
	along := (upper*upper - lower*lower + reach*reach) / (2 * reach)
	height := math.Sqrt(max(0, upper*upper-along*along))
	return bodyPoint{
		x: root.x + dx/distance*along + dy/distance*height,
		y: root.y + dy/distance*along - dx/distance*height,
	}
}

func walkingArm(shoulder bodyPoint, phase float64) limbPose {
	angle := 2 * math.Pi * phase
	upperAngle := 0.15 - 0.5*math.Cos(angle)
	forearmAngle := upperAngle + 0.7 + 0.12*math.Sin(angle)
	elbow := bodyPoint{
		x: shoulder.x + murtazikUpperArmLength*math.Sin(upperAngle),
		y: shoulder.y + murtazikUpperArmLength*math.Cos(upperAngle),
	}
	hand := bodyPoint{
		x: elbow.x + murtazikForearmLength*math.Sin(forearmAngle),
		y: elbow.y + murtazikForearmLength*math.Cos(forearmAngle),
	}
	return limbPose{root: shoulder, joint: elbow, tip: hand}
}

func zombieArm(shoulder bodyPoint, phase float64) limbPose {
	upperAngle := (zombieArmForwardDegrees + zombieArmSwayDegrees*math.Sin(2*math.Pi*phase)) * degreesToRadians
	forearmAngle := upperAngle + zombieElbowBendDegrees*degreesToRadians
	elbow := bodyPoint{
		x: shoulder.x + murtazikUpperArmLength*math.Sin(upperAngle),
		y: shoulder.y + murtazikUpperArmLength*math.Cos(upperAngle),
	}
	hand := bodyPoint{
		x: elbow.x + murtazikForearmLength*math.Sin(forearmAngle),
		y: elbow.y + murtazikForearmLength*math.Cos(forearmAngle),
	}
	return limbPose{root: shoulder, joint: elbow, tip: hand}
}
