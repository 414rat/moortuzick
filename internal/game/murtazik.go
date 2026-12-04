package game

import (
	"image/color"
	"math"
	"math/rand/v2"
)

const (
	murtazikHalfStride = 9.0
	murtazikHalfWidth  = 26.0 // Includes outstretched zombie arms and feet.
	murtazikMinSpeed   = 48.0
	murtazikMaxSpeed   = 64.0
	murtazikMinScale   = 0.9
	murtazikMaxScale   = 1.0

	murtazikBaseDamage             = 100
	murtazikDamageVariationPercent = 10
	murtazikMinDamage              = murtazikBaseDamage - murtazikBaseDamage*murtazikDamageVariationPercent/100
	murtazikMaxDamage              = murtazikBaseDamage + murtazikBaseDamage*murtazikDamageVariationPercent/100

	murtazikBaseHealth             = 200
	murtazikHealthVariationPercent = 10
	murtazikMinHealth              = murtazikBaseHealth - murtazikBaseHealth*murtazikHealthVariationPercent/100
	murtazikMaxHealth              = murtazikBaseHealth + murtazikBaseHealth*murtazikHealthVariationPercent/100
)

type murtazikKind uint8

const (
	ordinaryMurtazik murtazikKind = iota
	runnerMurtazik
	bruteMurtazik
)

// Every murtazik owns its type, movement, health, damage, appearance, and gait phase.
type murtazik struct {
	kind        murtazikKind
	x           float64
	groundY     float64
	direction   float64 // +1 walks right, -1 walks left.
	speed       float64 // Logical pixels per second.
	damage      int     // Hit points, sampled once when this walker spawns.
	health      int     // Current hit points; starts at the individual maximum.
	maxHealth   int     // Hit points, sampled once when this walker spawns.
	scale       float64
	phase       float64 // One complete walking cycle, in [0, 1).
	tint        color.NRGBA
	exitReached bool
}

func (a *arena) spawnMurtazik() murtazik {
	platform := a.platforms[rand.IntN(len(a.platforms))]
	kind := ordinaryMurtazik
	// Use one roll so each special type keeps its full configured probability.
	roll := rand.Float64() * 100
	switch {
	case roll < runnerSpawnChancePercent:
		kind = runnerMurtazik
	case roll < runnerSpawnChancePercent+bruteSpawnChancePercent:
		kind = bruteMurtazik
	}
	speed := murtazikMinSpeed + rand.Float64()*(murtazikMaxSpeed-murtazikMinSpeed)
	minDamage, maxDamage := murtazikMinDamage, murtazikMaxDamage
	minHealth, maxHealth := murtazikMinHealth, murtazikMaxHealth
	switch kind {
	case runnerMurtazik:
		speed *= runnerSpeedMultiplier
		minDamage, maxDamage = runnerMinDamage, runnerMaxDamage
		minHealth, maxHealth = runnerMinHealth, runnerMaxHealth
	case bruteMurtazik:
		speed *= bruteSpeedMultiplier
		minDamage, maxDamage = bruteMinDamage, bruteMaxDamage
		minHealth, maxHealth = bruteMinHealth, bruteMaxHealth
	}
	fullHealth := minHealth + rand.IntN(maxHealth-minHealth+1)
	walker := murtazik{
		kind:      kind,
		groundY:   float64(platform.Min.Y),
		direction: 1,
		speed:     speed,
		damage:    minDamage + rand.IntN(maxDamage-minDamage+1),
		health:    fullHealth,
		maxHealth: fullHealth,
		scale:     murtazikMinScale + rand.Float64()*(murtazikMaxScale-murtazikMinScale),
		phase:     rand.Float64(),
		tint:      randomMurtazikTint(kind),
	}
	margin := walker.halfWidth()
	walker.x = float64(platform.Min.X) - margin
	if rand.IntN(2) == 1 {
		walker.direction = -1
		walker.x = float64(platform.Max.X) + margin
	}
	return walker
}

func (m *murtazik) Update(delta float64) {
	distance := m.speed * delta
	m.x += distance * m.direction
	// During half a cycle, a planted foot moves from +stride to -stride
	// relative to the body, cancelling its forward movement on the platform.
	cycleDistance := 4 * murtazikHalfStride * m.geometryScale()
	if m.kind == runnerMurtazik {
		cycleDistance = 2 * runnerHalfStride / runnerGroundContactFraction * m.geometryScale()
	}
	m.phase = math.Mod(m.phase+distance/cycleDistance, 1)
}

func (m *murtazik) hasExited(width float64) bool {
	margin := m.halfWidth()
	if m.direction > 0 {
		return m.x-margin > width
	}
	return m.x+margin < 0
}

func (m *murtazik) geometryScale() float64 {
	switch m.kind {
	case runnerMurtazik:
		return m.scale * runnerHeightMultiplier
	case bruteMurtazik:
		return m.scale * bruteHeightMultiplier
	}
	return m.scale
}

func (m *murtazik) halfWidth() float64 {
	width := murtazikHalfWidth
	if m.kind == bruteMurtazik {
		width = bruteHalfWidth
	}
	return width * m.geometryScale()
}

// reachesExit returns true once, when the walker reaches the opposite edge.
// It continues off-screen afterwards, without inflicting damage every tick.
func (m *murtazik) reachesExit(width float64) bool {
	if m.exitReached {
		return false
	}
	reached := (m.direction > 0 && m.x >= width) || (m.direction < 0 && m.x <= 0)
	if !reached {
		return false
	}
	m.exitReached = true
	return true
}
