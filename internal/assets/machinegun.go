package assets

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"time"
)

const MachineGunSoundDuration = 80 * time.Millisecond

// MachineGunPCM synthesizes a dry, short shot as stereo, little-endian float32 PCM.
// Its local random source keeps sound generation independent of gameplay.
func MachineGunPCM(sampleRate int) []byte {
	frames := int(MachineGunSoundDuration.Seconds() * float64(sampleRate))
	pcm := make([]byte, frames*8) // Two channels, four bytes per sample.
	noise := rand.New(rand.NewPCG(0x6d616368696e65, 0x67756e))
	low := 0.0
	filter := 1 - math.Exp(-2*math.Pi*900/float64(sampleRate))
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(sampleRate)
		white := noise.Float64()*2 - 1
		low += filter * (white - low)
		// A sharp crack and a brief body decay well before the next shot.
		crack := 0.9 * (white - low) * math.Exp(-t/0.008)
		body := 0.4 * low * math.Exp(-t/0.018)
		phase := 2 * math.Pi * (130*t + 170*0.009*(1-math.Exp(-t/0.009)))
		thump := 0.3 * math.Sin(phase) * math.Exp(-t/0.012)
		attack := min(1, t/0.0002)
		fade := min(1, float64(frames-1-i)/(0.005*float64(sampleRate)))
		sample := float32(0.9 * math.Tanh((crack+body+thump)*1.6) * attack * fade)
		bits := math.Float32bits(sample)
		binary.LittleEndian.PutUint32(pcm[i*8:], bits)
		binary.LittleEndian.PutUint32(pcm[i*8+4:], bits)
	}
	return pcm
}
