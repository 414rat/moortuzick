package game

import (
	"image"
	"math"
	"math/rand/v2"

	"moortuzick/internal/weapon"
)

// Pick one impact center per fired shot; every damage and particle effect shares it.
func scatteredShotPosition(aim image.Point, settings weapon.Settings) image.Point {
	field := playFieldBounds()
	accuracy := max(0, min(settings.Accuracy, 1))
	if !aim.In(field) || accuracy >= 1 || settings.SpreadRadius < 1 {
		return aim
	}
	if rand.Float64() < accuracy {
		return aim
	}
	reach := int(math.Floor(settings.SpreadRadius))
	minX, maxX := max(field.Min.X, aim.X-reach), min(field.Max.X-1, aim.X+reach)
	minY, maxY := max(field.Min.Y, aim.Y-reach), min(field.Max.Y-1, aim.Y+reach)
	radiusSquared := settings.SpreadRadius * settings.SpreadRadius
	// Rejection sampling gives a uniform disk of distinct, in-field pixel centers.
	for attempt := 0; attempt < 32; attempt++ {
		point := image.Pt(minX+rand.IntN(maxX-minX+1), minY+rand.IntN(maxY-minY+1))
		dx, dy := point.X-aim.X, point.Y-aim.Y
		if point != aim && float64(dx*dx+dy*dy) <= radiusSquared {
			return point
		}
	}
	// An inaccurate shot must still move if random sampling exhausts its attempts.
	for _, offset := range [...]image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		if point := aim.Add(offset); point.In(field) {
			return point
		}
	}
	return aim
}
