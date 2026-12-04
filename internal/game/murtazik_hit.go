package game

import "image"

// Include the half-pixel anti-aliased edge of thin limbs.
const murtazikHitPadding = 0.5

func (m *murtazik) HitTest(position image.Point) bool {
	if m.health <= 0 {
		return false
	}
	hit := false
	m.visitBody(m.pose(), func(part bodyPart) {
		if !hit {
			hit = m.bodyPartHit(part, position)
		}
	})
	return hit
}

func (m *murtazik) bodyPartHit(part bodyPart, position image.Point) bool {
	x0, y0 := m.screenPoint(part.from)
	x1, y1 := m.screenPoint(part.to)
	px, py := float64(position.X)-float64(x0), float64(position.Y)-float64(y0)
	dx, dy := float64(x1)-float64(x0), float64(y1)-float64(y0)

	// Find the closest point on the bone. A zero-length bone is a circle.
	projection := 0.0
	if lengthSquared := dx*dx + dy*dy; lengthSquared > 0 {
		projection = max(0, min((px*dx+py*dy)/lengthSquared, 1))
	}
	distanceX, distanceY := px-projection*dx, py-projection*dy
	radius := part.radius*m.scale + murtazikHitPadding
	return distanceX*distanceX+distanceY*distanceY <= radius*radius
}
