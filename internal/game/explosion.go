package game

import (
	"image"
	"math"
	"math/rand/v2"
)

const (
	// A radius of one and a half brute heights keeps damage high across groups.
	bazookaExplosionRadius = 1.5 * bruteStandingHeight
	// Flames within one ordinary height have at least a 99% extinguish chance.
	bazookaExtinguishCoreRadius = moortuzickStandingHeight
	bazookaExtinguishCoreChance = 0.99
)

func (s *playScreen) shootExplosion(position image.Point, maximum int) {
	if maximum <= 0 {
		return
	}
	center := bodyPoint{x: float64(position.X), y: float64(position.Y)}
	// Resolve attached anchors before blast damage can remove their carriers.
	s.extinguishFlames(center, bazookaExplosionRadius)
	// Wall debris belongs to the detonation; each victim bleeds from its own body.
	s.spawnWallChips(impactParticleCount(maximum), func() bodyPoint { return center })
	s.spawnExplosionSparks(center)
	for i := len(s.moortuzicks) - 1; i >= 0; i-- {
		walker := &s.moortuzicks[i]
		if walker.health <= 0 {
			continue
		}
		// Snapshot the whole body before a lethal hit removes the walker.
		var regions []hitRegion
		distance := math.Inf(1)
		walker.visitBody(walker.pose(), func(part bodyPart) {
			region := walker.bodyPartRegion(part)
			region.radius -= moortuzickHitPadding
			regions = append(regions, region)
			distance = min(distance, max(0, math.Sqrt(region.distanceSquared(center))-region.radius))
		})
		damage := explosionDamage(maximum, distance, bazookaExplosionRadius)
		if damage == 0 {
			continue
		}
		// Blood follows HP actually lost, so overkill cannot multiply the burst.
		lostHealth := min(damage, walker.health)
		bloodCount := min((lostHealth+impactDamagePerParticle-1)/impactDamagePerParticle, impactMaxParticleCount)
		s.blood.spawnDrops(bloodCount, func() bodyPoint { return randomBodyPoint(regions) })
		s.applyShotDamage(i, damageHit{damage: damage, position: center, explosive: true})
	}
	s.damageSuppliesInExplosion(center, maximum)
}

func explosionDamage(maximum int, distance, radius float64) int {
	if maximum <= 0 || radius <= 0 || distance > radius {
		return 0
	}
	factor := explosionFalloff(distance, radius)
	// Every body touching the radius takes at least one HP of damage.
	return min(maximum, max(1, int(math.Round(float64(maximum)*factor))))
}

// Reversed smoothstep: full at the center, half at R/2, zero at the edge.
// Used by blast damage and both regions of the extinguishing curve.
func explosionFalloff(distance, radius float64) float64 {
	if radius <= 0 || distance >= radius {
		return 0
	}
	remaining := 1 - max(0, distance)/radius
	return remaining * remaining * (3 - 2*remaining)
}

func bazookaExtinguishChance(distance, radius float64) float64 {
	if radius <= 0 || distance >= radius {
		return 0
	}
	coreRadius := min(bazookaExtinguishCoreRadius, radius)
	if distance <= coreRadius {
		// Keep the entire core near certain, with a slight decrease away from the center.
		return bazookaExtinguishCoreChance + (1-bazookaExtinguishCoreChance)*explosionFalloff(distance, coreRadius)
	}
	// Continue smoothly from 99% at the core boundary to zero at the blast edge.
	return bazookaExtinguishCoreChance * explosionFalloff(distance-coreRadius, radius-coreRadius)
}

func randomBodyPoint(regions []hitRegion) bodyPoint {
	region := regions[rand.IntN(len(regions))]
	along := rand.Float64()
	angle := rand.Float64() * 2 * math.Pi
	radius := region.radius * math.Sqrt(rand.Float64())
	// A point on a bone plus a disk offset always remains inside its capsule.
	return bodyPoint{
		x: region.from.x + (region.to.x-region.from.x)*along + math.Cos(angle)*radius,
		y: region.from.y + (region.to.y-region.from.y)*along + math.Sin(angle)*radius,
	}
}
