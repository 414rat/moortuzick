package game

import (
	"image"
	"math"
)

// Include the half-pixel anti-aliased edge of thin limbs.
const moortuzickHitPadding = 0.5

// hitRegion is the same circle or capsule used by the drawn body, in screen space.
type hitRegion struct {
	from, to bodyPoint
	radius   float64
	section  bodySection
}

func (m *moortuzick) HitTest(position image.Point) bool {
	_, hit := m.hitSection(position)
	return hit
}

func (m *moortuzick) hitSection(position image.Point) (bodySection, bool) {
	if m.health <= 0 {
		return bodyTorso, false
	}
	hit := false
	section := bodyTorso
	m.visitBody(m.pose(), func(part bodyPart) {
		if m.bodyPartHit(part, position) {
			// Later parts are drawn above earlier parts of this same figure.
			section, hit = part.section, true
		}
	})
	return section, hit
}

func (m *moortuzick) bodyPartHit(part bodyPart, position image.Point) bool {
	return m.bodyPartRegion(part).contains(bodyPoint{x: float64(position.X), y: float64(position.Y)})
}

func (m *moortuzick) bodyPartRegion(part bodyPart) hitRegion {
	x0, y0 := m.screenPoint(part.from)
	x1, y1 := m.screenPoint(part.to)
	return hitRegion{
		from:    bodyPoint{x: float64(x0), y: float64(y0)},
		to:      bodyPoint{x: float64(x1), y: float64(y1)},
		radius:  part.radius*m.scale + moortuzickHitPadding,
		section: part.section,
	}
}

func (region hitRegion) contains(point bodyPoint) bool {
	return region.distanceSquared(point) <= region.radius*region.radius
}

func (region hitRegion) distanceSquared(point bodyPoint) float64 {
	closest := region.closestOnBone(point)
	dx, dy := point.x-closest.x, point.y-closest.y
	return dx*dx + dy*dy
}

func (region hitRegion) closestOnBone(point bodyPoint) bodyPoint {
	px, py := point.x-region.from.x, point.y-region.from.y
	dx, dy := region.to.x-region.from.x, region.to.y-region.from.y

	// Find the closest point on the bone. A zero-length bone is a circle.
	projection := 0.0
	if lengthSquared := dx*dx + dy*dy; lengthSquared > 0 {
		projection = max(0, min((px*dx+py*dy)/lengthSquared, 1))
	}
	return bodyPoint{x: region.from.x + projection*dx, y: region.from.y + projection*dy}
}

// Clamp a contacting fire's anchor to the body rather than the nearby air.
func (region hitRegion) closestPoint(point bodyPoint) bodyPoint {
	closest := region.closestOnBone(point)
	dx, dy := point.x-closest.x, point.y-closest.y
	distance := math.Hypot(dx, dy)
	if distance <= region.radius {
		return point
	}
	scale := region.radius / distance
	return bodyPoint{x: closest.x + dx*scale, y: closest.y + dy*scale}
}
