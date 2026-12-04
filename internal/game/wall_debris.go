package game

import (
	"image/color"
	"math"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	wallChipMaxActive = 512

	wallChipGravity    = 720.0 // Logical pixels per second squared.
	wallChipMinSpeed   = 60.0
	wallChipMaxSpeed   = 180.0
	wallChipUpwardBias = 60.0
	wallChipMinSize    = 2.0
	wallChipMaxSize    = 5.0
	wallChipMaxSpin    = 8.0 // Radians per second, in either direction.
	wallChipMinLife    = 900 * time.Millisecond
	wallChipMaxLife    = 1400 * time.Millisecond
	wallChipFadeTime   = 350 * time.Millisecond
)

type wallChip struct {
	position, velocity bodyPoint
	size, stretch      float64
	angle, spin        float64
	age, lifetime      float64
	tint               color.NRGBA
}

func (s *playScreen) spawnWallChips(count int, origin func() bodyPoint) {
	if count <= 0 {
		return
	}
	count = min(count, wallChipMaxActive)
	if excess := len(s.wallChips) + count - wallChipMaxActive; excess > 0 {
		// Keep the newest impacts visible during sustained fire.
		s.wallChips = s.wallChips[excess:]
	}
	palette := [...]color.NRGBA{
		{R: 154, G: 163, B: 160, A: 255},
		{R: 112, G: 133, B: 134, A: 255},
		{R: 183, G: 177, B: 159, A: 255},
		{R: 88, G: 109, B: 119, A: 255},
	}
	for i := 0; i < count; i++ {
		s.wallChips = append(s.wallChips, newWallChip(origin(), 1, palette[rand.IntN(len(palette))]))
	}
}

// Sparks reuse this particle's geometry, movement, rotation, fade and culling.
func newWallChip(position bodyPoint, speedMultiplier float64, tint color.NRGBA) wallChip {
	angle := rand.Float64() * 2 * math.Pi
	speed := (wallChipMinSpeed + rand.Float64()*(wallChipMaxSpeed-wallChipMinSpeed)) * speedMultiplier
	return wallChip{
		position: position,
		velocity: bodyPoint{x: math.Cos(angle) * speed, y: math.Sin(angle)*speed - wallChipUpwardBias},
		size:     wallChipMinSize + rand.Float64()*(wallChipMaxSize-wallChipMinSize),
		stretch:  0.6 + rand.Float64()*0.4,
		angle:    rand.Float64() * 2 * math.Pi,
		spin:     (rand.Float64()*2 - 1) * wallChipMaxSpin,
		lifetime: wallChipMinLife.Seconds() + rand.Float64()*(wallChipMaxLife-wallChipMinLife).Seconds(),
		tint:     tint,
	}
}

func (chip *wallChip) Update(delta float64) {
	chip.age += delta
	chip.position.x += chip.velocity.x * delta
	chip.position.y += chip.velocity.y*delta + 0.5*wallChipGravity*delta*delta
	chip.velocity.y += wallChipGravity * delta
	chip.angle = math.Mod(chip.angle+chip.spin*delta, 2*math.Pi)
}

func (chip *wallChip) Draw(dst *ebiten.Image) {
	// An irregular rotating quadrilateral represents a small fragment.
	shape := [...]bodyPoint{{x: -0.55, y: -0.35}, {x: 0.4, y: -0.5}, {x: 0.6, y: 0.25}, {x: -0.3, y: 0.55}}
	cos, sin := math.Cos(chip.angle), math.Sin(chip.angle)
	var path vector.Path
	for i, corner := range shape {
		x, y := corner.x*chip.size, corner.y*chip.size*chip.stretch
		worldX := float32(chip.position.x + x*cos - y*sin)
		worldY := float32(chip.position.y + x*sin + y*cos)
		if i == 0 {
			path.MoveTo(worldX, worldY)
		} else {
			path.LineTo(worldX, worldY)
		}
	}
	path.Close()
	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(chip.tint)
	opacity := max(0, min((chip.lifetime-chip.age)/wallChipFadeTime.Seconds(), 1))
	options.ColorScale.ScaleAlpha(float32(opacity))
	vector.FillPath(dst, &path, nil, options)
}

func (chip *wallChip) finished() bool {
	return chip.age >= chip.lifetime ||
		chip.position.y-chip.size > float64(arenaHeight) ||
		chip.position.x+chip.size < 0 || chip.position.x-chip.size > float64(Width)
}

func (s *playScreen) updateWallChips(delta float64) {
	remaining := s.wallChips[:0]
	for i := range s.wallChips {
		chip := &s.wallChips[i]
		chip.Update(delta)
		if !chip.finished() {
			remaining = append(remaining, *chip)
		}
	}
	clear(s.wallChips[len(remaining):])
	s.wallChips = remaining
}
