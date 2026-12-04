package game

import (
	"image"
	"slices"

	"moortuzick/internal/weapon"
)

type damageHit struct {
	damage    int
	position  bodyPoint
	section   bodySection
	explosive bool
	burning   bool
}

func (s *playScreen) shootAt(position image.Point, kind weapon.Kind) {
	settings := kind.Settings()
	position = scatteredShotPosition(position, settings)
	if kind == weapon.Flamethrower {
		s.shootFlame(position, settings)
		return
	}
	if kind == weapon.Bazooka {
		s.shootExplosion(position, settings.Damage)
		return
	}
	if settings.SplashRadius > 0 {
		s.shootSplash(position, settings.Damage, settings.SplashRadius)
		return
	}
	if s.hitSupplyAt(position, settings.Damage) {
		s.spawnPointImpact(position, settings.Damage, false)
		return
	}
	// Point weapons hit the topmost living figure under the cursor.
	for i := len(s.moortuzicks) - 1; i >= 0; i-- {
		walker := &s.moortuzicks[i]
		section, hit := walker.hitSection(position)
		if !hit {
			continue
		}
		s.applyShotDamage(i, damageHit{damage: settings.Damage, position: bodyPoint{x: float64(position.X), y: float64(position.Y)}, section: section})
		s.spawnPointImpact(position, settings.Damage, true)
		return
	}
	s.spawnPointImpact(position, settings.Damage, false)
}

func (s *playScreen) shootSplash(position image.Point, damage int, radius float64) {
	splash := newShotSplash(position, radius)
	// Reverse iteration keeps every remaining index valid when a hit is lethal.
	for i := len(s.moortuzicks) - 1; i >= 0; i-- {
		hit := splash.damageTo(&s.moortuzicks[i], damage)
		if hit.damage <= 0 {
			continue
		}
		s.applyShotDamage(i, hit)
	}
	s.damageSuppliesWithSplash(&splash, damage)
	s.spawnSplashImpact(&splash, damage)
}

func (s *playScreen) applyShotDamage(index int, hit damageHit) {
	walker := &s.moortuzicks[index]
	healthBefore := walker.health
	walker.takeDamage(hit.damage)
	if healthBefore > 0 && walker.health == 0 {
		// Bank all damage needed to kill this enemy only on death. Partial wounds
		// and overkill award nothing extra, regardless of the weapon or burns.
		s.score += uint64(walker.maxHealth)
		s.ragdolls = append(s.ragdolls, newRagdoll(*walker, hit, healthBefore))
		s.moortuzicks = slices.Delete(s.moortuzicks, index, index+1)
	}
}
