package game

import (
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"moortuzick/internal/weapon"
)

const (
	supplySpawnInterval   = 2500 * time.Millisecond
	supplyFinalInterval   = 20 * time.Second
	supplySupportDuration = 8 * time.Minute
	supplyMedkitChance    = 0.1
	supplyAmmoChance      = 0.2
	supplyMaxMedkits      = 2
	supplyMaxAmmo         = 2
	supplyMaxHealth       = 40
	supplyHealing         = 100
	supplyMinFallSpeed    = 12.0
	supplyMaxFallSpeed    = 16.0
	supplyBodyWidth       = 18.0
	supplyBodyHeight      = 14.0
	supplyCanopyHeight    = 38.0 // Total height above the case center.
	supplySway            = 5.0
	supplySpawnMargin     = 36.0
)

type supplyKind uint8

const (
	supplyMedkit supplyKind = iota
	// Ammo supplies follow the weapon selection order, 1–4.
	supplyShotgunAmmo
	supplyMachineGunAmmo
	supplyBazookaAmmo
	supplyFlamethrowerAmmo
)

type supply struct {
	kind              supplyKind
	position          bodyPoint
	baseX, age, phase float64
	fallSpeed         float64
	health            int
}

func newSupply(kind supplyKind) supply {
	baseX := supplySpawnMargin + rand.Float64()*(Width-2*supplySpawnMargin)
	phase := rand.Float64() * 2 * math.Pi
	return supply{
		kind:     kind,
		position: bodyPoint{x: baseX + supplySway*math.Sin(phase), y: float64(playFieldBounds().Min.Y) - supplyBodyHeight/2},
		baseX:    baseX, phase: phase, health: supplyMaxHealth,
		fallSpeed: supplyMinFallSpeed + rand.Float64()*(supplyMaxFallSpeed-supplyMinFallSpeed),
	}
}

func (s *playScreen) updateSupplies(delta float64) {
	remaining := s.supplies[:0]
	medkits, ammo := 0, 0
	for _, kit := range s.supplies {
		kit.age += delta
		kit.position.x = kit.baseX + supplySway*math.Sin(kit.age*1.6+kit.phase)
		kit.position.y += kit.fallSpeed * delta
		if kit.position.y-supplyCanopyHeight < arenaHeight {
			remaining = append(remaining, kit)
			if kit.kind == supplyMedkit {
				medkits++
			} else {
				ammo++
			}
		}
	}
	clear(s.supplies[len(remaining):])
	s.supplies = remaining
	availability := supplyAvailability(s.survivalTime)
	if availability <= 0 {
		return
	}
	s.supplySpawnRemaining -= delta
	if s.supplySpawnRemaining > 0 {
		return
	}
	// Missed checks never build up into a burst after the active-object cap.
	start, finish := supplySpawnInterval.Seconds(), supplyFinalInterval.Seconds()
	s.supplySpawnRemaining = start + (finish-start)*(1-availability)
	if medkits < supplyMaxMedkits && rand.Float64() < supplyMedkitChance*availability {
		s.supplies = append(s.supplies, newSupply(supplyMedkit))
	}
	if ammo < supplyMaxAmmo && rand.Float64() < supplyAmmoChance*availability {
		kind := supplyShotgunAmmo + supplyKind(rand.IntN(int(weapon.Count)))
		s.supplies = append(s.supplies, newSupply(kind))
	}
}

// Limited support makes total available ammunition and healing finite.
func supplyAvailability(elapsed float64) float64 {
	if supplySupportDuration <= 0 {
		return 0
	}
	return max(0, 1-max(0, elapsed)/supplySupportDuration.Seconds())
}

func (kit *supply) contains(point bodyPoint) bool {
	return math.Abs(point.x-kit.position.x) <= supplyBodyWidth/2 &&
		math.Abs(point.y-kit.position.y) <= supplyBodyHeight/2
}

func (kit *supply) distanceTo(point bodyPoint) float64 {
	dx := max(0, math.Abs(point.x-kit.position.x)-supplyBodyWidth/2)
	dy := max(0, math.Abs(point.y-kit.position.y)-supplyBodyHeight/2)
	return math.Hypot(dx, dy)
}

func (s *playScreen) hitSupplyAt(position image.Point, damage int) bool {
	if damage <= 0 {
		return false
	}
	point := bodyPoint{x: float64(position.X), y: float64(position.Y)}
	for i := len(s.supplies) - 1; i >= 0; i-- {
		if s.supplies[i].contains(point) {
			s.damageSupply(i, damage)
			return true
		}
	}
	return false
}

func (s *playScreen) damageSuppliesWithSplash(splash *shotSplash, maximum int) {
	if maximum <= 0 || splash.totalWeight <= 0 {
		return
	}
	for i := len(s.supplies) - 1; i >= 0; i-- {
		kit := &s.supplies[i]
		if kit.distanceTo(splash.center) > splash.radius {
			continue
		}
		weight := 0.0
		for _, sample := range splash.samples {
			if kit.contains(sample.point) {
				weight += sample.weight
			}
		}
		if weight > 0 {
			damage := min(maximum, max(1, int(math.Round(float64(maximum)*weight/splash.totalWeight))))
			s.damageSupply(i, damage)
		}
	}
}

func (s *playScreen) damageSuppliesInExplosion(center bodyPoint, maximum int) {
	for i := len(s.supplies) - 1; i >= 0; i-- {
		damage := explosionDamage(maximum, s.supplies[i].distanceTo(center), bazookaExplosionRadius)
		if damage > 0 {
			s.damageSupply(i, damage)
		}
	}
}

func (s *playScreen) damageSupply(index, damage int) {
	if damage <= 0 || s.health <= 0 {
		return
	}
	kit := &s.supplies[index]
	kit.health = max(0, kit.health-damage)
	if kit.health == 0 {
		if kit.kind == supplyMedkit {
			s.health = min(maxPlayerHealth, s.health+supplyHealing)
		} else {
			kind, amount := kit.kind.ammoReward()
			s.ammo.Add(kind, amount)
		}
		s.supplies = slices.Delete(s.supplies, index, index+1)
	}
}

func (kind supplyKind) ammoReward() (weapon.Kind, int) {
	switch kind {
	case supplyShotgunAmmo:
		return weapon.Shotgun, weapon.ShotgunSupplyAmmo
	case supplyMachineGunAmmo:
		return weapon.MachineGun, weapon.MachineGunSupplyAmmo
	case supplyBazookaAmmo:
		return weapon.Bazooka, weapon.BazookaSupplyAmmo
	case supplyFlamethrowerAmmo:
		return weapon.Flamethrower, weapon.FlamethrowerSupplyAmmo
	default:
		return weapon.Count, 0
	}
}
