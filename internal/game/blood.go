package game

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	bloodMaxActive   = 2048
	bloodGravity     = 720.0
	bloodMinSpeed    = 60.0
	bloodMaxSpeed    = 180.0
	bloodUpwardBias  = 60.0
	bloodMinRadius   = 1.0
	bloodMaxRadius   = 2.2
	bloodDripSpeed   = 36.0
	bloodStainSpread = 1.8
	bloodMaxLifetime = 6 * time.Second
)

type bloodDrop struct {
	position, velocity bodyPoint
	radius             float64
	tint               color.NRGBA
	age                float64
	nextPlatform       int
	dripping           bool
}

// The wet map and cached stain image have a fixed size for one game session.
type bloodState struct {
	drops []bloodDrop
	wet   [platformCount][Width]bool
	layer *ebiten.Image
}

func (blood *bloodState) spawnDrops(count int, origin func() bodyPoint) {
	if count <= 0 {
		return
	}
	count = min(count, bloodMaxActive)
	if excess := len(blood.drops) + count - bloodMaxActive; excess > 0 {
		blood.drops = blood.drops[excess:]
	}
	palette := [...]color.NRGBA{
		{R: 74, G: 205, B: 36, A: 255},
		{R: 98, G: 230, B: 48, A: 255},
		{R: 48, G: 165, B: 25, A: 255},
		{R: 116, G: 213, B: 42, A: 255},
	}
	for i := 0; i < count; i++ {
		angle := rand.Float64() * 2 * math.Pi
		speed := bloodMinSpeed + rand.Float64()*(bloodMaxSpeed-bloodMinSpeed)
		blood.drops = append(blood.drops, bloodDrop{
			position: origin(),
			velocity: bodyPoint{x: math.Cos(angle) * speed, y: math.Sin(angle)*speed - bloodUpwardBias},
			radius:   bloodMinRadius + rand.Float64()*(bloodMaxRadius-bloodMinRadius),
			tint:     palette[rand.IntN(len(palette))],
		})
	}
}

func (blood *bloodState) Update(delta float64, platforms [platformCount]image.Rectangle) {
	if delta <= 0 {
		return
	}
	remaining := blood.drops[:0]
	for i := range blood.drops {
		drop := &blood.drops[i]
		drop.age += delta
		if drop.age < bloodMaxLifetime.Seconds() && blood.advanceDrop(drop, delta, platforms) {
			remaining = append(remaining, *drop)
		}
	}
	clear(blood.drops[len(remaining):])
	blood.drops = remaining
}

func (blood *bloodState) advanceDrop(drop *bloodDrop, delta float64, platforms [platformCount]image.Rectangle) bool {
	for drop.nextPlatform < len(platforms) {
		platform := platforms[drop.nextPlatform]
		height := float64(platform.Min.Y) - drop.position.y
		if height < 0 {
			// Only catch surfaces at or below the drop's current position.
			drop.nextPlatform++
			continue
		}
		// Solve the downward crossing, including a possible upward launch first.
		vy := drop.velocity.y
		crossing := (-vy + math.Sqrt(vy*vy+2*bloodGravity*height)) / bloodGravity
		if crossing > delta {
			break
		}
		drop.advance(crossing)
		delta -= crossing
		x := int(math.Floor(drop.position.x))
		if x >= platform.Min.X && x < platform.Max.X && x >= 0 && x < Width {
			if !blood.wet[drop.nextPlatform][x] {
				blood.deposit(*drop, drop.nextPlatform, platform)
				return false
			}
			// An occupied spot sheds the same drop from the underside, vertically.
			drop.position.y = float64(platform.Max.Y) + drop.radius
			drop.velocity = bodyPoint{y: bloodDripSpeed}
			drop.dripping = true
		}
		drop.nextPlatform++
	}
	drop.advance(delta)
	return drop.position.x+drop.radius >= 0 && drop.position.x-drop.radius < Width &&
		drop.position.y-drop.radius < arenaHeight
}

func (drop *bloodDrop) advance(delta float64) {
	drop.position.x += drop.velocity.x * delta
	drop.position.y += drop.velocity.y*delta + 0.5*bloodGravity*delta*delta
	drop.velocity.y += bloodGravity * delta
}

func (blood *bloodState) deposit(drop bloodDrop, platformIndex int, platform image.Rectangle) {
	if blood.layer == nil {
		blood.layer = ebiten.NewImage(Width, arenaHeight)
	}
	radius := drop.radius * bloodStainSpread
	left := max(0, platform.Min.X, int(math.Floor(drop.position.x-radius)))
	right := min(Width, platform.Max.X, int(math.Ceil(drop.position.x+radius)))
	ink := color.NRGBA{R: drop.tint.R / 4 * 3, G: drop.tint.G / 4 * 3, B: drop.tint.B / 4 * 3, A: 240}
	for x := left; x < right; x++ {
		reach := 1 - math.Abs(float64(x)+0.5-drop.position.x)/radius
		if reach <= 0 || blood.wet[platformIndex][x] {
			continue
		}
		blood.wet[platformIndex][x] = true
		vector.FillRect(blood.layer, float32(x), float32(platform.Min.Y)-1, 1, float32(1+2*reach), ink, false)
	}
}

func (blood *bloodState) Draw(dst *ebiten.Image) {
	if blood.layer != nil {
		dst.DrawImage(blood.layer, nil)
	}
	for i := range blood.drops {
		drop := &blood.drops[i]
		x, y, radius := float32(drop.position.x), float32(drop.position.y), float32(drop.radius)
		if drop.dripping {
			vector.StrokeLine(dst, x, y-3*radius, x, y, 2*radius, drop.tint, true)
		} else {
			vector.FillCircle(dst, x, y, radius, drop.tint, true)
		}
	}
}
