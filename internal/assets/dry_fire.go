package assets

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"time"
)

const DryFireSoundDuration = 60 * time.Millisecond

// DryFirePCM synthesizes a short metallic hammer-and-latch click as stereo,
// little-endian float32 PCM, independent of gameplay's random stream.
func DryFirePCM(sampleRate int) []byte {
	frames := int(DryFireSoundDuration.Seconds() * float64(sampleRate))
	pcm := make([]byte, frames*8)
	noise := rand.New(rand.NewPCG(0x64727966697265, 0x636c69636b))
	low := 0.0
	filter := 1 - math.Exp(-2*math.Pi*1400/float64(sampleRate))
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(sampleRate)
		white := noise.Float64()*2 - 1
		low += filter * (white - low)
		snap := 0.65 * (white - low) * math.Exp(-t/0.002)
		ring := (0.25*math.Sin(2*math.Pi*1800*t) + 0.12*math.Sin(2*math.Pi*3300*t)) * math.Exp(-t/0.008)
		latch := 0.0
		if age := t - 0.014; age >= 0 {
			latch = 0.3 * (white - low) * min(1, age/0.00015) * math.Exp(-age/0.0025)
		}
		attack := min(1, t/0.00015)
		fade := min(1, float64(frames-1-i)/(0.004*float64(sampleRate)))
		sample := float32(0.9 * math.Tanh((snap+ring+latch)*1.8) * attack * fade)
		bits := math.Float32bits(sample)
		binary.LittleEndian.PutUint32(pcm[i*8:], bits)
		binary.LittleEndian.PutUint32(pcm[i*8+4:], bits)
	}
	return pcm
}
