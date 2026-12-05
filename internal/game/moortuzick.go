package game

import (
	"image/color"
	"math"
	"math/rand/v2"
)

const (
	moortuzickHalfStride = 9.0
	moortuzickHalfWidth  = 26.0 // Includes outstretched zombie arms and feet.
	moortuzickMinSpeed   = 48.0
	moortuzickMaxSpeed   = 64.0
	moortuzickMinScale   = 0.9
	moortuzickMaxScale   = 1.0

	moortuzickBaseDamage             = 70
	moortuzickDamageVariationPercent = 10
	moortuzickMinDamage              = moortuzickBaseDamage - moortuzickBaseDamage*moortuzickDamageVariationPercent/100
	moortuzickMaxDamage              = moortuzickBaseDamage + moortuzickBaseDamage*moortuzickDamageVariationPercent/100

	moortuzickBaseHealth             = 200
	moortuzickHealthVariationPercent = 10
	moortuzickMinHealth              = moortuzickBaseHealth - moortuzickBaseHealth*moortuzickHealthVariationPercent/100
	moortuzickMaxHealth              = moortuzickBaseHealth + moortuzickBaseHealth*moortuzickHealthVariationPercent/100
)

type moortuzickKind uint8

const (
	ordinaryMoortuzick moortuzickKind = iota
	runnerMoortuzick
	bruteMoortuzick
)

// Every moortuzick owns its type, movement, health, damage, appearance, and gait phase.
type moortuzick struct {
	id            uint64 // Stable within a session, including through slice compaction.
	kind          moortuzickKind
	x             float64
	groundY       float64
	direction     float64 // +1 walks right, -1 walks left.
	speed         float64 // Logical pixels per second.
	damage        int     // Hit points, sampled once when this walker spawns.
	health        int     // Current hit points; starts at the individual maximum.
	maxHealth     int     // Hit points, sampled once when this walker spawns.
	scale         float64
	phase         float64 // One complete walking cycle, in [0, 1).
	tint          color.NRGBA
	exitReached   bool
	nextBurnVoice float64 // Earliest next reaction attempt, in active session seconds.
}

func (a *arena) spawnMoortuzick(elapsed float64) moortuzick {
	platform := a.platforms[rand.IntN(len(a.platforms))]
	kind := ordinaryMoortuzick
	progress := min(1, max(0, elapsed)/spawnKindRampDuration.Seconds())
	runnerChance := runnerSpawnChanceStartPercent + (runnerSpawnChanceFinalPercent-runnerSpawnChanceStartPercent)*progress
	bruteChance := bruteSpawnChanceStartPercent + (bruteSpawnChanceFinalPercent-bruteSpawnChanceStartPercent)*progress
	// Use one roll so each special type keeps its full configured probability.
	roll := rand.Float64() * 100
	switch {
	case roll < runnerChance:
		kind = runnerMoortuzick
	case roll < runnerChance+bruteChance:
		kind = bruteMoortuzick
	}
	speed := moortuzickMinSpeed + rand.Float64()*(moortuzickMaxSpeed-moortuzickMinSpeed)
	minDamage, maxDamage := moortuzickMinDamage, moortuzickMaxDamage
	minHealth, maxHealth := moortuzickMinHealth, moortuzickMaxHealth
	switch kind {
	case runnerMoortuzick:
		speed *= runnerSpeedMultiplier
		minDamage, maxDamage = runnerMinDamage, runnerMaxDamage
		minHealth, maxHealth = runnerMinHealth, runnerMaxHealth
	case bruteMoortuzick:
		speed *= bruteSpeedMultiplier
		minDamage, maxDamage = bruteMinDamage, bruteMaxDamage
		minHealth, maxHealth = bruteMinHealth, bruteMaxHealth
	}
	fullHealth := minHealth + rand.IntN(maxHealth-minHealth+1)
	walker := moortuzick{
		kind:      kind,
		groundY:   float64(platform.Min.Y),
		direction: 1,
		speed:     speed,
		damage:    minDamage + rand.IntN(maxDamage-minDamage+1),
		health:    fullHealth,
		maxHealth: fullHealth,
		scale:     moortuzickMinScale + rand.Float64()*(moortuzickMaxScale-moortuzickMinScale),
		phase:     rand.Float64(),
		tint:      randomMoortuzickTint(kind),
	}
	margin := walker.halfWidth()
	walker.x = float64(platform.Min.X) - margin
	if rand.IntN(2) == 1 {
		walker.direction = -1
		walker.x = float64(platform.Max.X) + margin
	}
	return walker
}

func (m *moortuzick) Update(delta float64) {
	distance := m.speed * delta
	m.x += distance * m.direction
	// During half a cycle, a planted foot moves from +stride to -stride
	// relative to the body, cancelling its forward movement on the platform.
	cycleDistance := 4 * moortuzickHalfStride * m.geometryScale()
	if m.kind == runnerMoortuzick {
		cycleDistance = 2 * runnerHalfStride / runnerGroundContactFraction * m.geometryScale()
	}
	m.phase = math.Mod(m.phase+distance/cycleDistance, 1)
}

func (m *moortuzick) hasExited(width float64) bool {
	margin := m.halfWidth()
	if m.direction > 0 {
		return m.x-margin > width
	}
	return m.x+margin < 0
}

func (m *moortuzick) geometryScale() float64 {
	switch m.kind {
	case runnerMoortuzick:
		return m.scale * runnerHeightMultiplier
	case bruteMoortuzick:
		return m.scale * bruteHeightMultiplier
	}
	return m.scale
}

func (m *moortuzick) halfWidth() float64 {
	width := moortuzickHalfWidth
	if m.kind == bruteMoortuzick {
		width = bruteHalfWidth
	}
	return width * m.geometryScale()
}

// reachesExit returns true once, when the walker reaches the opposite edge.
// It continues off-screen afterwards, without inflicting damage every tick.
func (m *moortuzick) reachesExit(width float64) bool {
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
