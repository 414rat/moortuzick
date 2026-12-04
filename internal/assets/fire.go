package assets

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"time"
)

const (
	FlamethrowerSoundDuration = 2 * time.Second
	FireCrackleSoundDuration  = 6 * time.Second
	fireLoopCrossfade         = 50 * time.Millisecond
)

// FlamethrowerPCM synthesizes a continuous gas-burner hiss and fluttering roar.
// Both fire sounds are stereo float32 PCM with a seamless, crossfaded loop.
func FlamethrowerPCM(sampleRate int) []byte {
	frames := int(FlamethrowerSoundDuration.Seconds() * float64(sampleRate))
	overlap := max(2, int(fireLoopCrossfade.Seconds()*float64(sampleRate)))
	left, right := make([]float64, frames+overlap), make([]float64, frames+overlap)
	noise := rand.New(rand.NewPCG(0x6761736275726e65, 0x72666c616d65))
	low, mid := 0.0, 0.0
	lowFilter := 1 - math.Exp(-2*math.Pi*180/float64(sampleRate))
	midFilter := 1 - math.Exp(-2*math.Pi*1600/float64(sampleRate))
	for i := range left {
		t := float64(i) / float64(sampleRate)
		white := noise.Float64()*2 - 1
		low += lowFilter * (white - low)
		mid += midFilter * (white - mid)
		flutter := 0.8 + 0.12*math.Sin(2*math.Pi*13*t) + 0.06*math.Sin(2*math.Pi*31*t+0.4)
		roar := 1.4*low + 0.7*(mid-low) + 0.3*(white-mid)
		combustion := 0.07 * math.Sin(2*math.Pi*95*t+2*low)
		left[i] = flutter * (roar + combustion)
		right[i] = 0.96*left[i] + 0.04*(noise.Float64()*2-1)
	}
	return fireLoopPCM(left, right, overlap)
}

// FireCracklePCM layers irregular, panned pops over the quiet rush of a fire.
// Local seeded randomness leaves gameplay's random stream untouched.
func FireCracklePCM(sampleRate int) []byte {
	frames := int(FireCrackleSoundDuration.Seconds() * float64(sampleRate))
	overlap := max(2, int(fireLoopCrossfade.Seconds()*float64(sampleRate)))
	left, right := make([]float64, frames+overlap), make([]float64, frames+overlap)
	noise := rand.New(rand.NewPCG(0x6669726563726163, 0x6b6c65706f7073))
	lowLeft, lowRight := 0.0, 0.0
	filter := 1 - math.Exp(-2*math.Pi*380/float64(sampleRate))
	for i := range left {
		whiteLeft, whiteRight := noise.Float64()*2-1, noise.Float64()*2-1
		lowLeft += filter * (whiteLeft - lowLeft)
		lowRight += filter * (whiteRight - lowRight)
		left[i] = 0.3*lowLeft + 0.025*(whiteLeft-lowLeft)
		right[i] = 0.3*lowRight + 0.025*(whiteRight-lowRight)
	}
	for start := noise.ExpFloat64() / 15; start < float64(len(left))/float64(sampleRate); start += noise.ExpFloat64() / 15 {
		duration := 0.012 + 0.065*noise.Float64()
		amplitude := 0.25 + 0.8*math.Pow(noise.Float64(), 3)
		pitch := 500 + 2000*noise.Float64()
		pan := 0.1 + 0.8*noise.Float64()
		leftGain, rightGain := math.Sqrt(1-pan), math.Sqrt(pan)
		offset := int(start * float64(sampleRate))
		for i := 0; i < int(duration*float64(sampleRate)) && offset+i < len(left); i++ {
			t := float64(i) / float64(sampleRate)
			envelope := min(1, t/0.0003) * math.Exp(-6*t/duration)
			pop := amplitude * envelope * (0.85*(noise.Float64()*2-1) + 0.25*math.Sin(2*math.Pi*pitch*t))
			left[offset+i] += pop * leftGain
			right[offset+i] += pop * rightGain
		}
	}
	return fireLoopPCM(left, right, overlap)
}

// Blend the continuation after the loop end into its beginning. The final
// sample then flows into its original successor, without a gap or a click.
func fireLoopPCM(left, right []float64, overlap int) []byte {
	frames := len(left) - overlap
	pcm := make([]byte, frames*8)
	for i := 0; i < frames; i++ {
		l, r := left[i], right[i]
		if i < overlap {
			weight := 0.5 - 0.5*math.Cos(math.Pi*float64(i)/float64(overlap-1))
			l = left[frames+i]*(1-weight) + l*weight
			r = right[frames+i]*(1-weight) + r*weight
		}
		binary.LittleEndian.PutUint32(pcm[i*8:], math.Float32bits(float32(0.9*math.Tanh(l*1.6))))
		binary.LittleEndian.PutUint32(pcm[i*8+4:], math.Float32bits(float32(0.9*math.Tanh(r*1.6))))
	}
	return pcm
}
