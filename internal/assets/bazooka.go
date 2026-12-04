package assets

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"time"
)

const BazookaSoundDuration = 1200 * time.Millisecond

// BazookaPCM synthesizes a heavy blast as stereo, little-endian float32 PCM.
// Its local random source keeps sound generation independent of gameplay.
func BazookaPCM(sampleRate int) []byte {
	frames := int(BazookaSoundDuration.Seconds() * float64(sampleRate))
	mono := make([]float64, frames)
	noise := rand.New(rand.NewPCG(0x62617a6f6f6b61, 0x626f6f6d))
	low := 0.0
	filter := 1 - math.Exp(-2*math.Pi*260/float64(sampleRate))
	for i := range mono {
		t := float64(i) / float64(sampleRate)
		white := noise.Float64()*2 - 1
		low += filter * (white - low)
		// A sharp blast gives way to a descending bass hit and a deep rumble.
		crack := 0.95 * (white - low) * math.Exp(-t/0.025)
		rumble := 1.6 * low * math.Exp(-t/0.3)
		phase := 2 * math.Pi * (38*t + 130*0.055*(1-math.Exp(-t/0.055)))
		boom := 0.9 * math.Sin(phase) * math.Exp(-t/0.24)
		sub := 0.35 * math.Sin(2*math.Pi*46*t) * math.Exp(-t/0.32)
		attack := min(1, t/0.0008)
		mono[i] = attack * (crack + rumble + boom + sub)
	}

	echoes := [...]struct {
		delay int
		gain  float64
	}{
		{delay: sampleRate * 55 / 1000, gain: 0.3},
		{delay: sampleRate * 130 / 1000, gain: 0.18},
		{delay: sampleRate * 240 / 1000, gain: 0.1},
	}
	stereoDelay := sampleRate * 11 / 1000
	pcm := make([]byte, frames*8) // Two channels, four bytes per sample.
	for i, dry := range mono {
		left, right := dry, dry
		for _, echo := range echoes {
			if i >= echo.delay {
				left += mono[i-echo.delay] * echo.gain
			}
			if delay := echo.delay + stereoDelay; i >= delay {
				right += mono[i-delay] * echo.gain
			}
		}
		// Soft clipping keeps the loud blast in range; the fade ends it cleanly.
		fade := min(1, float64(frames-1-i)/(0.08*float64(sampleRate)))
		leftSample := float32(0.98 * math.Tanh(left*1.8) * fade)
		rightSample := float32(0.98 * math.Tanh(right*1.8) * fade)
		binary.LittleEndian.PutUint32(pcm[i*8:], math.Float32bits(leftSample))
		binary.LittleEndian.PutUint32(pcm[i*8+4:], math.Float32bits(rightSample))
	}
	return pcm
}
