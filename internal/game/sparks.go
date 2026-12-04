package game

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	bazookaSparkCount           = 300
	bazookaSparkSpeedMultiplier = 3.0
	bazookaSparkMaxActive       = 2048
)

type explosionSpark struct {
	wallChip
	heat float64
}

func (s *playScreen) spawnExplosionSparks(position bodyPoint) {
	count := min(bazookaSparkCount, bazookaSparkMaxActive)
	if excess := len(s.sparks) + count - bazookaSparkMaxActive; excess > 0 {
		s.sparks = s.sparks[excess:]
	}
	for i := 0; i < count; i++ {
		heat := 0.5 + 0.5*rand.Float64()
		s.sparks = append(s.sparks, explosionSpark{
			wallChip: newWallChip(position, bazookaSparkSpeedMultiplier, hotMetalColor(heat)),
			heat:     heat,
		})
	}
}

func (spark *explosionSpark) Draw(dst *ebiten.Image) {
	// Cooling changes only the color; the shared fragment renderer handles fading.
	particle := spark.wallChip
	particle.tint = hotMetalColor(spark.heat * max(0, 1-spark.age/spark.lifetime))
	particle.Draw(dst)
}

func hotMetalColor(heat float64) color.NRGBA {
	heat = max(0, min(heat, 1))
	return color.NRGBA{R: 255, G: uint8(32 + 223*heat), B: uint8(4 + 60*heat), A: 255}
}

func (s *playScreen) updateSparks(delta float64) {
	remaining := s.sparks[:0]
	for i := range s.sparks {
		spark := &s.sparks[i]
		spark.Update(delta)
		if !spark.finished() {
			remaining = append(remaining, *spark)
		}
	}
	clear(s.sparks[len(remaining):])
	s.sparks = remaining
}
