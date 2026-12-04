package game

import (
	"image"
	"slices"
)

func (s *playScreen) shootAt(position image.Point, damage int) {
	// Reverse draw order: overlapping figures receive one hit on the topmost
	// body part under the cursor. A shot never damages several characters.
	for i := len(s.murtaziks) - 1; i >= 0; i-- {
		walker := &s.murtaziks[i]
		if !walker.HitTest(position) {
			continue
		}
		walker.takeDamage(damage)
		if walker.health == 0 {
			s.ragdolls = append(s.ragdolls, newRagdoll(*walker, position))
			s.murtaziks = slices.Delete(s.murtaziks, i, i+1)
		}
		return
	}
	s.spawnWallChips(position, damage)
}
