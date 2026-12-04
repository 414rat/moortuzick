package game

import (
	"image"
	"math"
	"math/rand/v2"
	"time"

	"moortuzick/internal/weapon"
)

const (
	shotgunRecoilAmplitude = 2.5 // Logical pixels, before rounding to whole pixels.
	shotgunRecoilDuration  = 150 * time.Millisecond
	bazookaRecoilAmplitude = 10.0
	bazookaRecoilDuration  = time.Second
	recoilHorizontalHz     = 17.0
	recoilVerticalHz       = 23.0
)

// Separate pulses let a shotgun kick add to an ongoing bazooka tremor.
type recoilState struct {
	shotgun, bazooka recoilPulse
}

type recoilPulse struct {
	age, duration, amplitude, phase float64
}

func (recoil *recoilState) trigger(kind weapon.Kind) {
	switch kind {
	case weapon.Shotgun:
		recoil.shotgun = newRecoilPulse(shotgunRecoilAmplitude, shotgunRecoilDuration)
	case weapon.Bazooka:
		recoil.bazooka = newRecoilPulse(bazookaRecoilAmplitude, bazookaRecoilDuration)
	}
}

func newRecoilPulse(amplitude float64, duration time.Duration) recoilPulse {
	return recoilPulse{
		duration: duration.Seconds(), amplitude: amplitude,
		phase: rand.Float64() * 2 * math.Pi,
	}
}

func (recoil *recoilState) update(delta float64) {
	delta = max(0, delta)
	recoil.shotgun.age = min(recoil.shotgun.duration, recoil.shotgun.age+delta)
	recoil.bazooka.age = min(recoil.bazooka.duration, recoil.bazooka.age+delta)
}

func (recoil recoilState) offset() image.Point {
	shotgun, bazooka := recoil.shotgun.offset(), recoil.bazooka.offset()
	// Integer translations keep the arena sharp and match mouse hit coordinates.
	return image.Pt(int(math.Round(shotgun.x+bazooka.x)), int(math.Round(shotgun.y+bazooka.y)))
}

func (pulse recoilPulse) offset() bodyPoint {
	if pulse.duration <= 0 || pulse.age >= pulse.duration {
		return bodyPoint{}
	}
	amplitude := pulse.amplitude * (1 - pulse.age/pulse.duration)
	angle := pulse.age * 2 * math.Pi
	return bodyPoint{
		x: amplitude * 0.75 * math.Sin(angle*recoilHorizontalHz+pulse.phase),
		y: -amplitude * math.Cos(angle*recoilVerticalHz),
	}
}
