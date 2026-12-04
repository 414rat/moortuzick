package game

import (
	"math"
	"math/rand/v2"
)

const (
	criticalSeverChance             = 0.7
	criticalBlastBase               = 0.04
	criticalBlastScale              = 0.95
	criticalBlastResistance         = 0.75
	criticalFragmentSpeed           = 90.0
	criticalFragmentSpin            = 6.0
	criticalBlastFragmentMultiplier = 2.5
	criticalBlastSpinMultiplier     = 2.0
)

type severJoint uint8

const (
	severNeck severJoint = iota
	severBackShoulder
	severBackElbow
	severBackWrist
	severFrontShoulder
	severFrontElbow
	severFrontWrist
	severBackHip
	severBackKnee
	severBackAnkle
	severFrontHip
	severFrontKnee
	severFrontAnkle
	severJointCount
)

type severMask uint16

type ragdollSeam struct {
	a, b ragdollJoint
}

var sectionJoints = [bodySectionCount][]severJoint{
	bodyHead:          {severNeck},
	bodyBackUpperArm:  {severBackShoulder, severBackElbow},
	bodyBackForearm:   {severBackElbow, severBackWrist},
	bodyBackHand:      {severBackWrist},
	bodyFrontUpperArm: {severFrontShoulder, severFrontElbow},
	bodyFrontForearm:  {severFrontElbow, severFrontWrist},
	bodyFrontHand:     {severFrontWrist},
	bodyBackThigh:     {severBackHip, severBackKnee},
	bodyBackShin:      {severBackKnee, severBackAnkle},
	bodyBackFoot:      {severBackAnkle},
	bodyFrontThigh:    {severFrontHip, severFrontKnee},
	bodyFrontShin:     {severFrontKnee, severFrontAnkle},
	bodyFrontFoot:     {severFrontAnkle},
}

func (r *ragdoll) applyCritical(hit damageHit, healthBefore int) {
	if hit.burning {
		return
	}
	overkill := max(0, float64(hit.damage)/float64(max(1, healthBefore))-1)
	if hit.explosive {
		// A fatal blast can sever joints even at low overkill; large excess approaches 99%.
		squared := overkill * overkill
		chance := criticalBlastBase + criticalBlastScale*squared/(squared+criticalBlastResistance)
		for joint := severJoint(0); joint < severJointCount; joint++ {
			if rand.Float64() < chance {
				r.severed |= 1 << joint
			}
		}
	} else {
		candidates := sectionJoints[hit.section]
		if len(candidates) == 0 || rand.Float64() >= criticalSeverChance {
			return
		}
		nearest, distance := candidates[0], math.Inf(1)
		for _, joint := range candidates {
			point := r.nodes[r.seams[joint].a].position
			dx, dy := point.x-hit.position.x, point.y-hit.position.y
			if squared := dx*dx + dy*dy; squared < distance {
				nearest, distance = joint, squared
			}
		}
		r.severed |= 1 << nearest
	}
	if r.severed != 0 {
		speed := criticalFragmentSpeed
		spin := criticalFragmentSpin
		if hit.explosive {
			speed *= criticalBlastFragmentMultiplier * (1 + 0.4*min(overkill, 4))
			spin *= criticalBlastSpinMultiplier
		}
		r.scatterFragments(hit.position, speed, spin)
	}
}

func (r *ragdoll) scatterFragments(impact bodyPoint, speed, spinLimit float64) {
	// Connected components include every surviving support constraint.
	parent := make([]ragdollJoint, len(r.nodes))
	for i := range parent {
		parent[i] = ragdollJoint(i)
	}
	find := func(index ragdollJoint) ragdollJoint {
		for parent[index] != index {
			index = parent[index]
		}
		return index
	}
	for _, constraint := range r.constraints {
		if constraint.seamMask&r.severed == 0 {
			parent[find(constraint.b)] = find(constraint.a)
		}
	}
	centers := make([]bodyPoint, len(r.nodes))
	masses := make([]float64, len(r.nodes))
	for i, node := range r.nodes {
		root := find(ragdollJoint(i))
		mass := 1 / node.inverseMass
		centers[root].x += node.position.x * mass
		centers[root].y += node.position.y * mass
		masses[root] += mass
	}
	for root, mass := range masses {
		if mass == 0 {
			continue
		}
		center := bodyPoint{x: centers[root].x / mass, y: centers[root].y / mass}
		angle := math.Atan2(center.y-impact.y, center.x-impact.x) + (rand.Float64()-0.5)*0.7
		kick := speed * (0.8 + 0.4*rand.Float64()) / math.Sqrt(mass)
		spin := (rand.Float64()*2 - 1) * spinLimit
		for i := range r.nodes {
			if find(ragdollJoint(i)) != ragdollJoint(root) {
				continue
			}
			node := &r.nodes[i]
			node.velocity.x += math.Cos(angle)*kick - spin*(node.position.y-center.y)
			node.velocity.y += math.Sin(angle)*kick + spin*(node.position.x-center.x)
		}
	}
}
