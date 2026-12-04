package game

import (
	"image"
	"math"
	"math/rand/v2"

	"moortuzick/internal/weapon"
)

const (
	flameMaxActive     = 512
	flameGravity       = 480.0
	flameFallSpeed     = 24.0
	flameDripSpeed     = 36.0
	flameHeight        = 10.0
	flameAttachRadius  = 2.5
	flameHeatRadius    = 8.0
	flameGroundSpacing = 6.0
	flameMinScale      = 1.0
	flameMaxScale      = 4.5
	// Area density doubles when the previous spacing is divided by sqrt(2).
	flameBodySpacing   = 1.6 * moortuzickHeadRadius / math.Sqrt2
	flameCollisionStep = 1.5
	flameTimeTolerance = 1e-9
)

type flame struct {
	position, velocity bodyPoint
	age, lifetime      float64
	interval, phase    float64
	initialScale       float64
	damage             int
	targetID           uint64
	ignoredTargetID    uint64 // A displaced flame falls through its former carrier.
	section            bodySection
	local              bodyPoint
	platform           int // -1 while falling or attached to a character.
	nextPlatform       int
	nextDamage         map[uint64]float64
}

// Reuse a pose snapshot throughout the fire update, even when damage removes actors.
type flameTarget struct {
	id      uint64
	regions []hitRegion
	minimum bodyPoint
	maximum bodyPoint
	alive   bool
}

func (s *playScreen) shootFlame(position image.Point, settings weapon.Settings) {
	if settings.Damage <= 0 || settings.BurnDuration <= 0 || settings.BurnInterval <= 0 {
		return
	}
	fire := flame{
		position: bodyPoint{x: float64(position.X), y: float64(position.Y)},
		velocity: bodyPoint{y: flameFallSpeed}, platform: -1,
		lifetime: settings.BurnDuration.Seconds(), interval: settings.BurnInterval.Seconds(),
		damage: settings.Damage, phase: rand.Float64() * 2 * math.Pi,
		initialScale: flameMinScale + rand.Float64()*(flameMaxScale-flameMinScale),
	}
	if !s.hitSupplyAt(position, settings.Damage) {
		for i := len(s.moortuzicks) - 1; i >= 0; i-- {
			walker := &s.moortuzicks[i]
			if section, hit := walker.hitSection(position); hit {
				s.attachFlame(&fire, walker, section, fire.position)
				break
			}
		}
	}
	if fire.targetID == 0 {
		for i, platform := range s.arena.platforms {
			if position.In(platform) {
				// A shot into the platform's front face ignites its upper surface.
				fire.position.y = float64(platform.Min.Y)
				fire.nextPlatform = i
				break
			}
		}
	}
	if excess := len(s.flames) + 1 - flameMaxActive; excess > 0 {
		clear(s.flames[:excess])
		s.flames = s.flames[excess:]
	}
	s.flames = append(s.flames, fire)
}

// Size follows the remaining fuel; attachment and falling never restart it.
func (fire *flame) visualScale() float64 {
	if fire.lifetime <= 0 {
		return 0
	}
	return fire.initialScale * min(1, max(0, 1-fire.age/fire.lifetime))
}

func (s *playScreen) extinguishFlames(center bodyPoint, radius float64) {
	if radius <= 0 || len(s.flames) == 0 {
		return
	}
	remaining := s.flames[:0]
	for _, fire := range s.flames {
		if fire.age >= fire.lifetime {
			continue
		}
		if fire.targetID != 0 {
			if index := s.walkerIndex(fire.targetID); index >= 0 {
				fire.position = s.moortuzicks[index].sectionTransform(fire.section).point(fire.local)
			}
		}
		distance := math.Hypot(fire.position.x-center.x, fire.position.y-center.y)
		chance := bazookaExtinguishChance(distance, radius)
		if chance > 0 && rand.Float64() < chance {
			continue
		}
		remaining = append(remaining, fire)
	}
	// Remove extinguished sources immediately so they cannot burn this tick or
	// keep a platform spot and the fire ambience active after the blast.
	clear(s.flames[len(remaining):])
	s.flames = remaining
}

func (s *playScreen) attachFlame(fire *flame, walker *moortuzick, section bodySection, position bodyPoint) {
	// Displace only nearby flames on this character, across all body sections.
	// Use current animated anchors so moving limbs don't leave stale occupied spots.
	for i := range s.flames {
		other := &s.flames[i]
		if other != fire && other.targetID == walker.id && other.age < other.lifetime {
			anchor := walker.sectionTransform(other.section).point(other.local)
			dx, dy := anchor.x-position.x, anchor.y-position.y
			if dx*dx+dy*dy < flameBodySpacing*flameBodySpacing {
				other.position = anchor
				other.detach()
			}
		}
	}
	fire.position = position
	fire.targetID = walker.id
	fire.ignoredTargetID = 0
	fire.section = section
	fire.local = walker.sectionTransform(section).local(position)
	fire.velocity = bodyPoint{}
	fire.platform = -1
}

func (fire *flame) detach() {
	if fire.targetID != 0 {
		fire.ignoredTargetID = fire.targetID
	}
	fire.targetID = 0
	fire.platform = -1
	fire.nextPlatform = 0
	fire.velocity = bodyPoint{y: flameFallSpeed}
}

func (s *playScreen) flameTargets() []flameTarget {
	targets := make([]flameTarget, 0, len(s.moortuzicks))
	for i := range s.moortuzicks {
		walker := &s.moortuzicks[i]
		if walker.health <= 0 {
			continue
		}
		target := flameTarget{
			id: walker.id, alive: true, regions: make([]hitRegion, 0, 40),
			minimum: bodyPoint{x: math.Inf(1), y: math.Inf(1)},
			maximum: bodyPoint{x: math.Inf(-1), y: math.Inf(-1)},
		}
		walker.visitBody(walker.pose(), func(part bodyPart) {
			region := walker.bodyPartRegion(part)
			target.regions = append(target.regions, region)
			target.minimum.x = min(target.minimum.x, min(region.from.x, region.to.x)-region.radius)
			target.minimum.y = min(target.minimum.y, min(region.from.y, region.to.y)-region.radius)
			target.maximum.x = max(target.maximum.x, max(region.from.x, region.to.x)+region.radius)
			target.maximum.y = max(target.maximum.y, max(region.from.y, region.to.y)+region.radius)
		})
		targets = append(targets, target)
	}
	return targets
}

func (target *flameTarget) contact(point bodyPoint, radius float64) (hitRegion, bool) {
	if !target.alive || point.x+radius < target.minimum.x || point.x-radius > target.maximum.x ||
		point.y+radius < target.minimum.y || point.y-radius > target.maximum.y {
		return hitRegion{}, false
	}
	for i := len(target.regions) - 1; i >= 0; i-- {
		region := target.regions[i]
		reach := radius + region.radius
		if region.distanceSquared(point) <= reach*reach {
			return region, true
		}
	}
	return hitRegion{}, false
}

func flameTargetByID(targets []flameTarget, id uint64) *flameTarget {
	for i := range targets {
		if targets[i].id == id && targets[i].alive {
			return &targets[i]
		}
	}
	return nil
}

func (s *playScreen) updateFlames(delta float64) {
	if delta <= 0 || len(s.flames) == 0 {
		return
	}
	// Expire all sources first so extinguished spots are immediately available.
	for i := range s.flames {
		s.flames[i].age += delta
	}
	targets := s.flameTargets()
	for i := range s.flames {
		fire := &s.flames[i]
		if fire.age >= fire.lifetime {
			continue
		}
		if fire.targetID != 0 {
			index := s.walkerIndex(fire.targetID)
			if index < 0 {
				fire.detach()
			} else {
				fire.position = s.moortuzicks[index].sectionTransform(fire.section).point(fire.local)
			}
		}
		if fire.targetID == 0 && fire.platform < 0 {
			s.advanceFlame(fire, delta, targets)
		}
		if fire.targetID != 0 {
			if target := flameTargetByID(targets, fire.targetID); target != nil {
				s.burnTarget(fire, target, fire.section, fire.position)
				if !target.alive {
					fire.detach()
				}
			} else {
				fire.detach()
			}
		} else if fire.platform >= 0 {
			for j := len(targets) - 1; j >= 0; j-- {
				target := &targets[j]
				if region, hit := target.contact(fire.position, flameHeatRadius); hit {
					s.burnTarget(fire, target, region.section, region.closestPoint(fire.position))
				}
			}
		}
		scale := fire.visualScale()
		if fire.position.x+flameHeatRadius*scale < 0 || fire.position.x-flameHeatRadius*scale >= Width ||
			fire.position.y-flameHeight*scale >= arenaHeight {
			fire.age = fire.lifetime
		}
	}
	// Collision queries above see one consistent list; compact only when finished.
	remaining := s.flames[:0]
	for _, fire := range s.flames {
		if fire.age < fire.lifetime {
			remaining = append(remaining, fire)
		}
	}
	clear(s.flames[len(remaining):])
	s.flames = remaining
}

func (s *playScreen) burnTarget(fire *flame, target *flameTarget, section bodySection, position bodyPoint) {
	if next, seen := fire.nextDamage[target.id]; seen && s.survivalTime+flameTimeTolerance < next {
		return
	}
	index := s.walkerIndex(target.id)
	if index < 0 {
		target.alive = false
		return
	}
	if fire.nextDamage == nil {
		fire.nextDamage = make(map[uint64]float64)
	}
	fire.nextDamage[target.id] = s.survivalTime + fire.interval
	health := s.moortuzicks[index].health
	lost := min(health, fire.damage)
	s.blood.spawnDrops((lost+impactDamagePerParticle-1)/impactDamagePerParticle, func() bodyPoint { return position })
	s.applyShotDamage(index, damageHit{damage: fire.damage, position: position, section: section, burning: true})
	if lost == health {
		target.alive = false
	}
}

func (s *playScreen) attachFallingFlame(fire *flame, targets []flameTarget) bool {
	for i := len(targets) - 1; i >= 0; i-- {
		target := &targets[i]
		if target.id == fire.ignoredTargetID {
			continue
		}
		if region, hit := target.contact(fire.position, flameAttachRadius); hit {
			if index := s.walkerIndex(target.id); index >= 0 {
				s.attachFlame(fire, &s.moortuzicks[index], region.section, region.closestPoint(fire.position))
				return true
			}
		}
	}
	return false
}

func (s *playScreen) flameSpotOccupied(platform int, x float64) bool {
	for i := range s.flames {
		other := &s.flames[i]
		if other.age < other.lifetime && other.platform == platform && math.Abs(other.position.x-x) < flameGroundSpacing {
			return true
		}
	}
	return false
}

func (s *playScreen) advanceFlame(fire *flame, delta float64, targets []flameTarget) {
	remaining := delta
	for remaining > flameTimeTolerance {
		if s.attachFallingFlame(fire, targets) {
			return
		}
		// Small spatial steps catch thin moving limbs even during a fast fall.
		step := min(remaining, 1.0/120, flameCollisionStep/max(1, math.Abs(fire.velocity.y)+flameGravity*remaining))
		endY := fire.position.y + fire.velocity.y*step + 0.5*flameGravity*step*step
		for fire.nextPlatform < len(s.arena.platforms) && float64(s.arena.platforms[fire.nextPlatform].Min.Y) < fire.position.y {
			fire.nextPlatform++
		}
		if fire.nextPlatform < len(s.arena.platforms) {
			platform := s.arena.platforms[fire.nextPlatform]
			if endY >= float64(platform.Min.Y) {
				height := float64(platform.Min.Y) - fire.position.y
				vy := fire.velocity.y
				crossing := (-vy + math.Sqrt(vy*vy+2*flameGravity*height)) / flameGravity
				remaining -= crossing
				fire.position.y = float64(platform.Min.Y)
				fire.velocity.y += flameGravity * crossing
				if s.attachFallingFlame(fire, targets) {
					return
				}
				if !s.flameSpotOccupied(fire.nextPlatform, fire.position.x) {
					fire.platform = fire.nextPlatform
					fire.position.y--
					fire.velocity = bodyPoint{}
					return
				}
				fire.position.y = float64(platform.Max.Y) + flameHeight*fire.visualScale()
				fire.velocity = bodyPoint{y: flameDripSpeed}
				fire.nextPlatform++
				continue
			}
		}
		fire.position.y = endY
		fire.velocity.y += flameGravity * step
		remaining -= step
		if fire.position.y-flameHeight*fire.visualScale() >= arenaHeight {
			fire.age = fire.lifetime
			return
		}
	}
	s.attachFallingFlame(fire, targets)
}
