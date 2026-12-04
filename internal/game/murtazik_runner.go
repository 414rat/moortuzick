package game

import "math"

// Runner settings. Geometry changes preserve bone lengths throughout the gait;
// thickness is controlled separately so longer limbs remain visibly thin.
const (
	runnerSpawnChancePercent  = 30
	runnerSpeedMultiplier     = 2.0
	runnerHeightMultiplier    = 1.14 // Compensates the lean to match ordinary visible height.
	runnerBodyWidthMultiplier = 0.5
	runnerLimbWidthMultiplier = 0.6
	runnerHeadSizeMultiplier  = 0.9

	runnerBaseDamage             = 50
	runnerDamageVariationPercent = 10
	runnerMinDamage              = runnerBaseDamage - runnerBaseDamage*runnerDamageVariationPercent/100
	runnerMaxDamage              = runnerBaseDamage + runnerBaseDamage*runnerDamageVariationPercent/100

	runnerBaseHealth             = 100
	runnerHealthVariationPercent = 10
	runnerMinHealth              = runnerBaseHealth - runnerBaseHealth*runnerHealthVariationPercent/100
	runnerMaxHealth              = runnerBaseHealth + runnerBaseHealth*runnerHealthVariationPercent/100

	runnerHipHeight             = 20.0
	runnerBodyBob               = 1.2
	runnerTorsoLeanDegrees      = 35.0
	runnerHalfStride            = 10.0
	runnerGroundContactFraction = 0.4 // Below 0.5 leaves an airborne phase.
	runnerFootLift              = 10.0
	runnerToeLiftDegrees        = -35.0
	runnerArmBackAngleDegrees   = -65.0
	runnerArmSwingDegrees       = 4.0
	runnerElbowBendDegrees      = 10.0
)

func (m *murtazik) runningPose() murtazikPose {
	// Peak body height occurs between support phases, with both feet airborne.
	flightPeak := (runnerGroundContactFraction + 0.5) / 2
	hip := bodyPoint{y: -runnerHipHeight - runnerBodyBob*math.Cos(4*math.Pi*(m.phase-flightPeak))}
	lean := runnerTorsoLeanDegrees * degreesToRadians
	forward, rise := math.Sin(lean), math.Cos(lean)
	shoulder := bodyPoint{x: hip.x + forward*murtazikTorsoLength, y: hip.y - rise*murtazikTorsoLength}
	neck := bodyPoint{x: shoulder.x + forward*murtazikNeckLength, y: shoulder.y - rise*murtazikNeckLength}
	head := bodyPoint{x: neck.x + forward*murtazikHeadOffset, y: neck.y - rise*murtazikHeadOffset}

	frontFoot, frontToe := runningFoot(m.phase)
	backPhase := math.Mod(m.phase+0.5, 1)
	backFoot, backToe := runningFoot(backPhase)
	backHip := bodyPoint{x: hip.x - 0.8, y: hip.y}
	return murtazikPose{
		hip: hip, shoulder: shoulder, neck: neck, head: head,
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
		backArm:  runningArm(bodyPoint{x: shoulder.x - 1.5, y: shoulder.y + 0.5}, backPhase),
		frontArm: runningArm(shoulder, m.phase),
		backToe:  backToe,
		frontToe: frontToe,
	}
}

func runningFoot(phase float64) (ankle, toe bodyPoint) {
	if phase < runnerGroundContactFraction {
		t := phase / runnerGroundContactFraction
		ankle = bodyPoint{x: runnerHalfStride * (1 - 2*t)}
		return ankle, bodyPoint{x: ankle.x + murtazikFootLength}
	}
	t := (phase - runnerGroundContactFraction) / (1 - runnerGroundContactFraction)
	lift := math.Sin(math.Pi * t)
	smooth := t * t * (3 - 2*t)
	angle := runnerToeLiftDegrees * degreesToRadians * lift
	ankle = bodyPoint{x: runnerHalfStride * (2*smooth - 1), y: -runnerFootLift * lift}
	toe = bodyPoint{x: ankle.x + murtazikFootLength*math.Cos(angle), y: ankle.y + murtazikFootLength*math.Sin(angle)}
	return ankle, toe
}

func runningArm(shoulder bodyPoint, phase float64) limbPose {
	angle := 2 * math.Pi * phase
	upperAngle := (runnerArmBackAngleDegrees + runnerArmSwingDegrees*math.Sin(angle)) * degreesToRadians
	forearmAngle := upperAngle + runnerElbowBendDegrees*degreesToRadians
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
