package game

import (
	"image"
	"math"
)

const (
	impactBaseParticleCount = 4
	impactDamagePerParticle = 12
	impactMaxParticleCount  = 64
)

func (s *playScreen) spawnPointImpact(position image.Point, damage int, hit bool) {
	fraction := 0.0
	if hit {
		fraction = 1
	}
	origin := bodyPoint{x: float64(position.X), y: float64(position.Y)}
	s.spawnImpactParticles(damage, fraction, func(bool) bodyPoint { return origin })
}

func (s *playScreen) spawnSplashImpact(splash *shotSplash, damage int) {
	s.spawnImpactParticles(damage, splash.hitFraction(), splash.particleOrigin)
}

func (s *playScreen) spawnImpactParticles(damage int, hitFraction float64, origin func(blood bool) bodyPoint) {
	count := impactParticleCount(damage)
	if count == 0 {
		return
	}
	// Split one shared budget: partial hits cannot add two separate base bursts.
	bloodCount := int(math.Round(float64(count) * max(0, min(hitFraction, 1))))
	s.spawnWallChips(count-bloodCount, func() bodyPoint { return origin(false) })
	s.blood.spawnDrops(bloodCount, func() bodyPoint { return origin(true) })
}

func impactParticleCount(damage int) int {
	if damage <= 0 {
		return 0
	}
	count := impactBaseParticleCount + (damage+impactDamagePerParticle-1)/impactDamagePerParticle
	// An even budget makes a half hit an exact 50/50 split of whole particles.
	return min((count+1)/2*2, impactMaxParticleCount)
}
