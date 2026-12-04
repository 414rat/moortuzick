package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ragdollPiece struct {
	root, tip    ragdollJoint
	initialAngle float64
}

type ragdollVisualPart struct {
	from, to bodyPoint // Local coordinates in one rigid piece.
	radius   float64
	ink      color.NRGBA
	piece    bodySection
}

func (r *ragdoll) addPiece(section bodySection, root, tip ragdollJoint) float64 {
	from, to := r.nodes[root].position, r.nodes[tip].position
	r.pieces[section] = ragdollPiece{root: root, tip: tip, initialAngle: math.Atan2(to.y-from.y, to.x-from.x)}
	if root == tip {
		return 0
	}
	return r.addBone(root, tip)
}

func (r *ragdoll) captureVisuals(walker moortuzick, pose moortuzickPose) {
	back := shadeMoortuzick(walker.tint, 0.62)
	joints, face := walker.detailColors()
	visit := func(part bodyPart) {
		piece := r.pieces[part.section]
		origin := r.nodes[piece.root].position
		cos, sin := math.Cos(piece.initialAngle), math.Sin(piece.initialAngle)
		local := func(point bodyPoint) bodyPoint {
			x, y := walker.screenPoint(point)
			dx, dy := float64(x)-origin.x, float64(y)-origin.y
			return bodyPoint{x: dx*cos + dy*sin, y: -dx*sin + dy*cos}
		}
		ink := walker.tint
		switch part.ink {
		case rearBodyInk:
			ink = back
		case jointBodyInk:
			ink = joints
		case faceBodyInk:
			ink = face
		}
		r.visuals = append(r.visuals, ragdollVisualPart{
			from: local(part.from), to: local(part.to), radius: part.radius * walker.scale,
			ink: ink, piece: part.section,
		})
	}
	walker.visitBody(pose, visit)
	walker.visitFace(pose, visit)
}

func (r *ragdoll) Draw(dst *ebiten.Image) {
	var transforms [bodySectionCount]bodyTransform
	for i, piece := range r.pieces {
		from, to := r.nodes[piece.root].position, r.nodes[piece.tip].position
		angle := piece.initialAngle
		if math.Hypot(to.x-from.x, to.y-from.y) > 1e-8 {
			angle = math.Atan2(to.y-from.y, to.x-from.x)
		}
		transforms[i] = bodyTransform{origin: from, cos: math.Cos(angle), sin: math.Sin(angle)}
	}
	for _, part := range r.visuals {
		from, to := transforms[part.piece].point(part.from), transforms[part.piece].point(part.to)
		if part.from == part.to {
			vector.FillCircle(dst, float32(from.x), float32(from.y), float32(part.radius), part.ink, true)
		} else {
			vector.StrokeLine(dst, float32(from.x), float32(from.y), float32(to.x), float32(to.y), float32(2*part.radius), part.ink, true)
		}
	}
	_, limbWidth, _ := r.appearance.bodyProportions()
	radius := float32(max(0.75, 1.3*limbWidth*r.appearance.scale))
	for joint, seam := range r.seams {
		if r.severed&(1<<severJoint(joint)) == 0 {
			continue
		}
		for _, index := range [...]ragdollJoint{seam.a, seam.b} {
			point := r.nodes[index].position
			vector.FillCircle(dst, float32(point.x), float32(point.y), radius, color.NRGBA{R: 60, G: 164, B: 35, A: 255}, true)
		}
	}
}
