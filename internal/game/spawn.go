package game

import (
	"math"
	"math/rand/v2"
	"time"
)

// Population and difficulty settings. All intervals use active gameplay time.
const (
	initialMoortuzickCount = 1
	maxMoortuzickCount     = 30

	spawnIntervalStartMin = 2500 * time.Millisecond
	spawnIntervalStartMax = 3500 * time.Millisecond
	spawnIntervalFloorMin = 200 * time.Millisecond
	spawnIntervalFloorMax = 350 * time.Millisecond

	spawnIntervalHalfLife = 2 * time.Minute
	spawnKindRampDuration = 4 * time.Minute
)

// spawnDirector schedules additional walkers independently of replacements
// for walkers that have crossed the arena. Times are stored in seconds.
type spawnDirector struct {
	elapsed   float64
	remaining float64
}

func newSpawnDirector() spawnDirector {
	director := spawnDirector{}
	director.remaining = director.nextInterval()
	return director
}

// Update returns true when one additional walker can enter the arena.
func (d *spawnDirector) Update(delta float64, population int) bool {
	d.elapsed += delta
	d.remaining -= delta
	if d.remaining > 0 {
		return false
	}
	// Reschedule even at the population cap: missed spawns must not accumulate
	// into a burst if free slots become available later.
	d.remaining = d.nextInterval()
	return population < maxMoortuzickCount
}

func (d *spawnDirector) nextInterval() float64 {
	factor := 0.0
	if spawnIntervalHalfLife > 0 {
		factor = math.Exp2(-max(0, d.elapsed) / spawnIntervalHalfLife.Seconds())
	}
	startMin, startMax := spawnIntervalStartMin.Seconds(), spawnIntervalStartMax.Seconds()
	floorMin, floorMax := spawnIntervalFloorMin.Seconds(), spawnIntervalFloorMax.Seconds()
	// The gap to the fastest tempo halves every two minutes; pressure keeps rising.
	lower := floorMin + (startMin-floorMin)*factor
	upper := floorMax + (startMax-floorMax)*factor
	return lower + rand.Float64()*(upper-lower)
}
