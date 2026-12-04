package assets

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"io"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// Lower the already deep spoken recordings further for the brute's voice.
const BruteBurnVoicePitch = 0.75

//go:embed audio/brute_oh.wav
var bruteOhWAV []byte

//go:embed audio/brute_uh.wav
var bruteUhWAV []byte

// BruteBurnVoicePCM decodes one bundled Russian interjection as stereo float32
// PCM, lowering its pitch and matching the application's audio sample rate.
func BruteBurnVoicePCM(sampleRate int, sayUh bool) ([]byte, error) {
	data := bruteOhWAV
	if sayUh {
		data = bruteUhWAV
	}
	stream, err := wav.DecodeF32(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	voiceRate := int(float64(stream.SampleRate()) * BruteBurnVoicePitch)
	pcm, err := io.ReadAll(audio.ResampleReaderF32(stream, stream.Length(), voiceRate, sampleRate))
	if err != nil {
		return nil, err
	}
	return prepareBruteVoicePCM(pcm, sampleRate), nil
}

// Remove the synthesizer's long silent tail and bring each word to a clear,
// consistent level above the fire ambience. Short fades keep the cuts clean.
func prepareBruteVoicePCM(pcm []byte, sampleRate int) []byte {
	read := func(offset int) float64 {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[offset:])))
	}
	peak := 0.0
	for offset := 0; offset+4 <= len(pcm); offset += 4 {
		peak = max(peak, math.Abs(read(offset)))
	}
	if peak == 0 {
		return pcm
	}
	frames := len(pcm) / 8
	threshold := max(0.0001, peak*0.004)
	quiet := func(frame int) bool {
		return math.Abs(read(frame*8)) < threshold && math.Abs(read(frame*8+4)) < threshold
	}
	first, last := 0, frames
	for first < last && quiet(first) {
		first++
	}
	for last > first && quiet(last-1) {
		last--
	}
	padding := sampleRate * 15 / 1000
	first, last = max(0, first-padding), min(frames, last+padding)
	pcm = pcm[first*8 : last*8]
	frames = last - first
	fadeFrames := float64(max(1, sampleRate*5/1000))
	for frame := 0; frame < frames; frame++ {
		fade := min(1, float64(frame)/fadeFrames, float64(frames-1-frame)/fadeFrames)
		for channel := 0; channel < 2; channel++ {
			offset := frame*8 + channel*4
			sample := float32(read(offset) * (0.9 / peak) * fade)
			binary.LittleEndian.PutUint32(pcm[offset:], math.Float32bits(sample))
		}
	}
	return pcm
}
