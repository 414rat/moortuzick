package game

import (
	"math"
	"math/rand/v2"
	"time"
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
	seamMask             severMask
}

// Dead figures have their own physics and never occupy a living spawn slot.
type ragdoll struct {
	appearance  moortuzick
	nodes       []ragdollNode
	constraints []ragdollConstraint
	pieces      [bodySectionCount]ragdollPiece
	visuals     []ragdollVisualPart
	seams       [severJointCount]ragdollSeam
	severed     severMask
	age         float64
}

func newRagdoll(walker moortuzick, hit damageHit, healthBefore int) ragdoll {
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
		appearance:  walker,
		nodes:       make([]ragdollNode, int(ragdollJointCount), int(ragdollJointCount)+int(severJointCount)),
		constraints: make([]ragdollConstraint, 0, 64),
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
	r.addPiece(bodyTorso, ragdollHip, ragdollShoulder)
	neckLength := r.addBone(ragdollShoulder, ragdollNeck)
	r.addBone(ragdollHip, ragdollNeck)
	headRoot := r.cloneNode(ragdollNeck)
	headLength := r.addPiece(bodyHead, headRoot, ragdollHead)
	r.addSeam(severNeck, ragdollNeck, headRoot)
	r.addLimit(ragdollShoulder, ragdollHead, (neckLength+headLength)*ragdollMinHeadSpanFraction, neckLength+headLength, severNeck)
	for _, anchor := range [...]ragdollJoint{ragdollBackHip, ragdollFrontShoulder, ragdollBackShoulder} {
		r.addBone(anchor, ragdollHip)
		r.addBone(anchor, ragdollShoulder)
		r.addBone(anchor, ragdollNeck)
	}
	r.addLimb(
		[3]bodySection{bodyBackUpperArm, bodyBackForearm, bodyBackHand},
		[4]ragdollJoint{ragdollBackShoulder, ragdollBackElbow, ragdollBackHand, ragdollBackHand},
		[3]severJoint{severBackShoulder, severBackElbow, severBackWrist})
	r.addLimb(
		[3]bodySection{bodyFrontUpperArm, bodyFrontForearm, bodyFrontHand},
		[4]ragdollJoint{ragdollFrontShoulder, ragdollFrontElbow, ragdollFrontHand, ragdollFrontHand},
		[3]severJoint{severFrontShoulder, severFrontElbow, severFrontWrist})
	r.addLimb(
		[3]bodySection{bodyBackThigh, bodyBackShin, bodyBackFoot},
		[4]ragdollJoint{ragdollBackHip, ragdollBackKnee, ragdollBackFoot, ragdollBackToe},
		[3]severJoint{severBackHip, severBackKnee, severBackAnkle})
	r.addLimb(
		[3]bodySection{bodyFrontThigh, bodyFrontShin, bodyFrontFoot},
		[4]ragdollJoint{ragdollHip, ragdollFrontKnee, ragdollFrontFoot, ragdollFrontToe},
		[3]severJoint{severFrontHip, severFrontKnee, severFrontAnkle})
	r.captureVisuals(walker, pose)
	r.applyImpulse(hit.position)
	r.applyCritical(hit, healthBefore)
	return r
}

func (r *ragdoll) addBone(a, b ragdollJoint) float64 {
	from, to := r.nodes[a].position, r.nodes[b].position
	length := math.Hypot(to.x-from.x, to.y-from.y)
	r.addLimit(a, b, length, length)
	return length
}

func (r *ragdoll) addLimit(a, b ragdollJoint, minLength, maxLength float64, seams ...severJoint) {
	constraint := ragdollConstraint{a: a, b: b, minLength: minLength, maxLength: maxLength}
	for _, seam := range seams {
		constraint.seamMask |= 1 << seam
	}
	r.constraints = append(r.constraints, constraint)
}

func (r *ragdoll) cloneNode(source ragdollJoint) ragdollJoint {
	index := ragdollJoint(len(r.nodes))
	r.nodes = append(r.nodes, r.nodes[source])
	return index
}

func (r *ragdoll) addSeam(seam severJoint, a, b ragdollJoint) {
	r.seams[seam] = ragdollSeam{a: a, b: b}
	r.addLimit(a, b, 0, 0, seam)
}

func (r *ragdoll) addLimb(sections [3]bodySection, nodes [4]ragdollJoint, seams [3]severJoint) {
	root, middle, end := r.cloneNode(nodes[0]), r.cloneNode(nodes[1]), r.cloneNode(nodes[2])
	tip := nodes[3]
	if tip == nodes[2] {
		// A hand is a round piece with one independent physical node.
		tip = end
	}
	length := r.addPiece(sections[0], root, nodes[1]) + r.addPiece(sections[1], middle, nodes[2])
	r.addPiece(sections[2], end, tip)
	r.addSeam(seams[0], nodes[0], root)
	r.addSeam(seams[1], nodes[1], middle)
	r.addSeam(seams[2], nodes[2], end)
	r.addLimit(root, nodes[2], length*ragdollMinLimbSpanFraction, length, seams[1])
}

func (r *ragdoll) applyImpulse(hit bodyPoint) {
	hip := r.nodes[ragdollHip].position
	push := r.appearance.direction
	if offset := hip.x - hit.x; math.Abs(offset) > ragdollImpulseDeadZone {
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
		hitX, hitY := node.position.x-hit.x, node.position.y-hit.y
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
				if constraint.seamMask&r.severed == 0 {
					r.solveConstraint(constraint)
				}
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
