package game

import "math"

type bodyTransform struct {
	origin   bodyPoint
	cos, sin float64
}

func (transform bodyTransform) point(local bodyPoint) bodyPoint {
	return bodyPoint{
		x: transform.origin.x + local.x*transform.cos - local.y*transform.sin,
		y: transform.origin.y + local.x*transform.sin + local.y*transform.cos,
	}
}

func (transform bodyTransform) local(point bodyPoint) bodyPoint {
	dx, dy := point.x-transform.origin.x, point.y-transform.origin.y
	return bodyPoint{x: dx*transform.cos + dy*transform.sin, y: -dx*transform.sin + dy*transform.cos}
}

// The same section frame follows walking, running, mirroring and limb animation.
func (m *moortuzick) sectionTransform(section bodySection) bodyTransform {
	pose := m.pose()
	from, to := pose.hip, pose.shoulder
	switch section {
	case bodyHead:
		from, to = pose.neck, pose.head
	case bodyBackUpperArm:
		from, to = pose.backArm.root, pose.backArm.joint
	case bodyBackForearm:
		from, to = pose.backArm.joint, pose.backArm.tip
	case bodyBackHand:
		from, to = pose.backArm.tip, pose.backArm.tip
	case bodyFrontUpperArm:
		from, to = pose.frontArm.root, pose.frontArm.joint
	case bodyFrontForearm:
		from, to = pose.frontArm.joint, pose.frontArm.tip
	case bodyFrontHand:
		from, to = pose.frontArm.tip, pose.frontArm.tip
	case bodyBackThigh:
		from, to = pose.backLeg.root, pose.backLeg.joint
	case bodyBackShin:
		from, to = pose.backLeg.joint, pose.backLeg.tip
	case bodyBackFoot:
		from, to = pose.backLeg.tip, pose.backToe
	case bodyFrontThigh:
		from, to = pose.frontLeg.root, pose.frontLeg.joint
	case bodyFrontShin:
		from, to = pose.frontLeg.joint, pose.frontLeg.tip
	case bodyFrontFoot:
		from, to = pose.frontLeg.tip, pose.frontToe
	}
	x0, y0 := m.screenPoint(from)
	x1, y1 := m.screenPoint(to)
	angle := math.Atan2(float64(y1-y0), float64(x1-x0))
	return bodyTransform{origin: bodyPoint{x: float64(x0), y: float64(y0)}, cos: math.Cos(angle), sin: math.Sin(angle)}
}
