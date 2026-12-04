package game

import (
	"math/rand/v2"
	"time"
)

// Population and difficulty settings. All intervals use active gameplay time.
const (
	initialMoortuzickCount = 1
	maxMoortuzickCount     = 30

	spawnIntervalStartMin = 2500 * time.Millisecond
	spawnIntervalStartMax = 3500 * time.Millisecond
	spawnIntervalFinalMin = time.Second
	spawnIntervalFinalMax = 1500 * time.Millisecond

	difficultyRampDuration = 5 * time.Minute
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
	progress := 1.0
	if difficultyRampDuration > 0 {
		progress = min(d.elapsed/difficultyRampDuration.Seconds(), 1)
	}
	startMin, startMax := spawnIntervalStartMin.Seconds(), spawnIntervalStartMax.Seconds()
	finalMin, finalMax := spawnIntervalFinalMin.Seconds(), spawnIntervalFinalMax.Seconds()
	lower := startMin + (finalMin-startMin)*progress
	upper := startMax + (finalMax-startMax)*progress
	return lower + rand.Float64()*(upper-lower)
}
