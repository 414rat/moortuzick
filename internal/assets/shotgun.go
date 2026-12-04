package assets

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"time"
)

const ShotgunSoundDuration = 450 * time.Millisecond

// ShotgunPCM synthesizes a short blast as stereo, little-endian float32 PCM.
// It needs no external recording and does not change gameplay's random stream.
func ShotgunPCM(sampleRate int) []byte {
	frames := int(ShotgunSoundDuration.Seconds() * float64(sampleRate))
	mono := make([]float64, frames)
	noise := rand.New(rand.NewPCG(0x73686F7467756E, 0x626C617374))
	low := 0.0
	filter := 1 - math.Exp(-2*math.Pi*650/float64(sampleRate))
	for i := range mono {
		t := float64(i) / float64(sampleRate)
		white := noise.Float64()*2 - 1
		low += filter * (white - low)
		// A noisy crack, low rumble, and descending bass transient.
		crack := 0.9 * (white - low) * math.Exp(-t/0.032)
		rumble := 0.65 * low * math.Exp(-t/0.095)
		phase := 2 * math.Pi * (60*t + 140*0.045*(1-math.Exp(-t/0.045)))
		thump := 0.38 * math.Sin(phase) * math.Exp(-t/0.08)
		attack := min(1, t/0.0005)
		mono[i] = attack * (crack + rumble + thump)
	}

	echoes := [...]struct {
		delay int
		gain  float64
	}{
		{delay: sampleRate * 35 / 1000, gain: 0.22},
		{delay: sampleRate * 75 / 1000, gain: 0.14},
		{delay: sampleRate * 120 / 1000, gain: 0.08},
	}
	pcm := make([]byte, frames*8) // Two channels, four bytes per sample.
	for i, dry := range mono {
		mixed := dry
		for _, echo := range echoes {
			if i >= echo.delay {
				mixed += mono[i-echo.delay] * echo.gain
			}
		}
		// Soft clipping and a fade to silence keep the ends free of clicks.
		fade := min(1, float64(frames-1-i)/(0.04*float64(sampleRate)))
		sample := float32(0.9 * math.Tanh(mixed*1.7) * fade)
		bits := math.Float32bits(sample)
		binary.LittleEndian.PutUint32(pcm[i*8:], bits)
		binary.LittleEndian.PutUint32(pcm[i*8+4:], bits)
	}
	return pcm
}
