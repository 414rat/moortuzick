package game

import (
	"image"
	"math"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ragdollGravity              = 720.0 // Logical pixels per second squared.
	ragdollSubsteps             = 4
	ragdollConstraintIterations = 10
	ragdollLinearDrag           = 0.15 // Velocity damping per second.
	ragdollInitialFallSpeed     = 24.0
	ragdollWalkInertia          = 0.45
	ragdollSpinMin              = 1.8 // Radians per second.
	ragdollSpinMax              = 3.2
	ragdollLimbVelocity         = 30.0
	ragdollShotImpulse          = 60.0
	ragdollImpulseDeadZone      = 2.0

	ragdollTorsoInverseMass    = 0.45
	ragdollHeadInverseMass     = 0.75
	ragdollLimbInverseMass     = 1.0
	ragdollMinLimbSpanFraction = 0.2
	ragdollMinHeadSpanFraction = 0.4
	ragdollCullPadding         = 20.0
	ragdollMaxLifetime         = 4 * time.Second
)

type ragdollJoint uint8

const (
	ragdollHip ragdollJoint = iota
	ragdollBackHip
	ragdollShoulder
	ragdollFrontShoulder
	ragdollBackShoulder
	ragdollNeck
	ragdollHead
	ragdollBackElbow
	ragdollBackHand
	ragdollFrontElbow
	ragdollFrontHand
	ragdollBackKnee
	ragdollBackFoot
	ragdollBackToe
	ragdollFrontKnee
	ragdollFrontFoot
	ragdollFrontToe
	ragdollJointCount
)

type ragdollNode struct {
	position, previous, velocity bodyPoint // World coordinates and pixels/second.
	inverseMass                  float64
}

type ragdollConstraint struct {
	a, b                 ragdollJoint
	minLength, maxLength float64
}

// Dead figures have their own physics and never occupy a living spawn slot.
type ragdoll struct {
	appearance     murtazik
	nodes          [ragdollJointCount]ragdollNode
	constraints    []ragdollConstraint
	headTiltOffset float64
	age            float64
}

func newRagdoll(walker murtazik, hit image.Point) ragdoll {
	pose := walker.pose()
	points := [ragdollJointCount]bodyPoint{
		ragdollHip:           pose.hip,
		ragdollBackHip:       pose.backLeg.root,
		ragdollShoulder:      pose.shoulder,
		ragdollFrontShoulder: pose.frontArm.root,
		ragdollBackShoulder:  pose.backArm.root,
		ragdollNeck:          pose.neck,
		ragdollHead:          pose.head,
		ragdollBackElbow:     pose.backArm.joint,
		ragdollBackHand:      pose.backArm.tip,
		ragdollFrontElbow:    pose.frontArm.joint,
		ragdollFrontHand:     pose.frontArm.tip,
		ragdollBackKnee:      pose.backLeg.joint,
		ragdollBackFoot:      pose.backLeg.tip,
		ragdollBackToe:       pose.backToe,
		ragdollFrontKnee:     pose.frontLeg.joint,
		ragdollFrontFoot:     pose.frontLeg.tip,
		ragdollFrontToe:      pose.frontToe,
	}
	r := ragdoll{
		appearance:     walker,
		constraints:    make([]ragdollConstraint, 0, 32),
		headTiltOffset: pose.headTilt - math.Atan2(pose.head.x-pose.neck.x, pose.neck.y-pose.head.y),
	}
	bodyWidth, _, headSize := walker.bodyProportions()
	for i, point := range points {
		x, y := walker.screenPoint(point)
		inverseMass := ragdollLimbInverseMass
		if i <= int(ragdollNeck) {
			inverseMass = ragdollTorsoInverseMass / bodyWidth
		} else if i == int(ragdollHead) {
			inverseMass = ragdollHeadInverseMass / headSize
		}
		r.nodes[i] = ragdollNode{
			position:    bodyPoint{x: float64(x), y: float64(y)},
			inverseMass: inverseMass,
		}
	}

	// Triangulate the torso and shoulder/hip anchors. Limb joints remain free
	// to bend while each actual bone retains its length from the death pose.
	r.addBone(ragdollHip, ragdollShoulder)
	neckLength := r.addBone(ragdollShoulder, ragdollNeck)
	r.addBone(ragdollHip, ragdollNeck)
	headLength := r.addBone(ragdollNeck, ragdollHead)
	r.addLimit(ragdollShoulder, ragdollHead, (neckLength+headLength)*ragdollMinHeadSpanFraction, neckLength+headLength)
	for _, anchor := range [...]ragdollJoint{ragdollBackHip, ragdollFrontShoulder, ragdollBackShoulder} {
		r.addBone(anchor, ragdollHip)
		r.addBone(anchor, ragdollShoulder)
		r.addBone(anchor, ragdollNeck)
	}
	r.addLimb(ragdollBackShoulder, ragdollBackElbow, ragdollBackHand)
	r.addLimb(ragdollFrontShoulder, ragdollFrontElbow, ragdollFrontHand)
	r.addLimb(ragdollBackHip, ragdollBackKnee, ragdollBackFoot)
	r.addLimb(ragdollHip, ragdollFrontKnee, ragdollFrontFoot)
	r.addBone(ragdollBackFoot, ragdollBackToe)
	r.addBone(ragdollFrontFoot, ragdollFrontToe)
	r.applyImpulse(hit)
	return r
}

func (r *ragdoll) addBone(a, b ragdollJoint) float64 {
	from, to := r.nodes[a].position, r.nodes[b].position
	length := math.Hypot(to.x-from.x, to.y-from.y)
	r.addLimit(a, b, length, length)
	return length
}

func (r *ragdoll) addLimit(a, b ragdollJoint, minLength, maxLength float64) {
	r.constraints = append(r.constraints, ragdollConstraint{a: a, b: b, minLength: minLength, maxLength: maxLength})
}

func (r *ragdoll) addLimb(root, joint, tip ragdollJoint) {
	length := r.addBone(root, joint) + r.addBone(joint, tip)
	r.addLimit(root, tip, length*ragdollMinLimbSpanFraction, length)
}

func (r *ragdoll) applyImpulse(hit image.Point) {
	hip := r.nodes[ragdollHip].position
	push := r.appearance.direction
	if offset := hip.x - float64(hit.X); math.Abs(offset) > ragdollImpulseDeadZone {
		push = math.Copysign(1, offset)
	}
	spin := push * (ragdollSpinMin + rand.Float64()*(ragdollSpinMax-ragdollSpinMin))
	nearest, nearestDistance := 0, math.Inf(1)
	for i := range r.nodes {
		node := &r.nodes[i]
		dx, dy := node.position.x-hip.x, node.position.y-hip.y
		node.velocity = bodyPoint{
			x: r.appearance.speed*r.appearance.direction*ragdollWalkInertia - spin*dy,
			y: ragdollInitialFallSpeed + spin*dx,
		}
		if i >= int(ragdollBackElbow) {
			node.velocity.x += (rand.Float64()*2 - 1) * ragdollLimbVelocity
			node.velocity.y += (rand.Float64()*2 - 1) * ragdollLimbVelocity
		}
		hitX, hitY := node.position.x-float64(hit.X), node.position.y-float64(hit.Y)
		if distance := hitX*hitX + hitY*hitY; distance < nearestDistance {
			nearest, nearestDistance = i, distance
		}
	}
	r.nodes[nearest].velocity.x += push * ragdollShotImpulse * r.nodes[nearest].inverseMass
}

func (r *ragdoll) Update(delta float64) {
	if delta <= 0 {
		return
	}
	r.age += delta
	step := delta / ragdollSubsteps
	damping := math.Exp(-ragdollLinearDrag * step)
	for substep := 0; substep < ragdollSubsteps; substep++ {
		for i := range r.nodes {
			node := &r.nodes[i]
			node.previous = node.position
			node.velocity.x *= damping
			node.velocity.y = (node.velocity.y + ragdollGravity*step) * damping
			node.position.x += node.velocity.x * step
			node.position.y += node.velocity.y * step
		}
		for iteration := 0; iteration < ragdollConstraintIterations; iteration++ {
			for _, constraint := range r.constraints {
				r.solveConstraint(constraint)
			}
		}
		for i := range r.nodes {
			node := &r.nodes[i]
			node.velocity.x = (node.position.x - node.previous.x) / step
			node.velocity.y = (node.position.y - node.previous.y) / step
		}
	}
}

func (r *ragdoll) solveConstraint(constraint ragdollConstraint) {
	a, b := &r.nodes[constraint.a], &r.nodes[constraint.b]
	dx, dy := b.position.x-a.position.x, b.position.y-a.position.y
	distance := math.Hypot(dx, dy)
	if distance < 1e-8 {
		return
	}
	target := max(constraint.minLength, min(distance, constraint.maxLength))
	correction := (distance - target) / (distance * (a.inverseMass + b.inverseMass))
	a.position.x += dx * correction * a.inverseMass
	a.position.y += dy * correction * a.inverseMass
	b.position.x -= dx * correction * b.inverseMass
	b.position.y -= dy * correction * b.inverseMass
}

func (r *ragdoll) pose() murtazikPose {
	var points [ragdollJointCount]bodyPoint
	scale := r.appearance.geometryScale()
	for i, node := range r.nodes {
		points[i] = bodyPoint{
			x: (node.position.x - r.appearance.x) / (scale * r.appearance.direction),
			y: (node.position.y - r.appearance.groundY) / scale,
		}
	}
	return murtazikPose{
		hip: points[ragdollHip], shoulder: points[ragdollShoulder],
		neck: points[ragdollNeck], head: points[ragdollHead],
		backLeg:  limbPose{root: points[ragdollBackHip], joint: points[ragdollBackKnee], tip: points[ragdollBackFoot]},
		frontLeg: limbPose{root: points[ragdollHip], joint: points[ragdollFrontKnee], tip: points[ragdollFrontFoot]},
		backArm:  limbPose{root: points[ragdollBackShoulder], joint: points[ragdollBackElbow], tip: points[ragdollBackHand]},
		frontArm: limbPose{root: points[ragdollFrontShoulder], joint: points[ragdollFrontElbow], tip: points[ragdollFrontHand]},
		backToe:  points[ragdollBackToe], frontToe: points[ragdollFrontToe],
		headTilt: math.Atan2(points[ragdollHead].x-points[ragdollNeck].x, points[ragdollNeck].y-points[ragdollHead].y) + r.headTiltOffset,
	}
}

func (r *ragdoll) Draw(dst *ebiten.Image) {
	r.appearance.drawPose(dst, r.pose())
}

func (r *ragdoll) finished() bool {
	if r.age >= ragdollMaxLifetime.Seconds() {
		return true
	}
	for _, node := range r.nodes {
		if node.position.y <= float64(arenaHeight)+ragdollCullPadding {
			return false
		}
	}
	return true
}

func (s *playScreen) updateRagdolls(delta float64) {
	remaining := s.ragdolls[:0]
	for i := range s.ragdolls {
		r := &s.ragdolls[i]
		r.Update(delta)
		if !r.finished() {
			remaining = append(remaining, *r)
		}
	}
	clear(s.ragdolls[len(remaining):])
	s.ragdolls = remaining
}
