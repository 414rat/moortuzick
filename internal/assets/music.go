package assets

import (
	"encoding/binary"
	"math"
)

const (
	RussianDanceTempoBPM = 144
	musicStepsPerBeat    = 4 // One step is a sixteenth note.
	musicBeatsPerBar     = 2
	musicPasses          = 2
)

type musicNote struct {
	pitch uint8 // MIDI note number.
	steps uint8
}

type musicChord struct {
	root     uint8
	dominant bool
}

type musicVoice uint8

const (
	musicReed musicVoice = iota
	musicKeys
	musicBass
	musicChordVoice
)

const (
	noteG4 = 67
	noteA4 = 69
	noteB4 = 71
	noteC5 = 72
	noteD5 = 74
	noteE5 = 76
	noteF5 = 77
	noteG5 = 79
)

// Tchaikovsky, Swan Lake, Op.20, No.20a, Danse russe: opening Allegro vivo
// theme, simplified to sixteen bars. The long G5 notes retain the barline ties.
// Source: Jurgenson full score (1895), printed pp.626–628, plate 4432;
// https://s9.imslp.org/files/imglnks/usimg/a/a4/IMSLP05326-Swan_Lake_-_supplement.pdf
// This is an original game arrangement of the public-domain composition.
var russianDanceMelody = [...]musicNote{
	{noteG4, 1}, {noteA4, 1}, {noteB4, 1}, {noteC5, 1}, {noteD5, 4}, // 1
	{noteD5, 4}, {noteD5, 4}, // 2
	{noteE5, 2}, {noteC5, 2}, {noteG5, 8}, {noteG5, 2}, {noteE5, 2}, // 3–4
	{noteF5, 1}, {noteG5, 1}, {noteF5, 2}, {noteE5, 2}, {noteD5, 2}, // 5
	{noteE5, 1}, {noteF5, 1}, {noteE5, 2}, {noteD5, 2}, {noteC5, 2}, // 6
	{noteF5, 1}, {noteG5, 1}, {noteF5, 2}, {noteE5, 2}, {noteD5, 2}, // 7
	{noteE5, 1}, {noteF5, 1}, {noteE5, 2}, {noteD5, 2}, {noteC5, 2}, // 8
	{noteG4, 1}, {noteA4, 1}, {noteB4, 1}, {noteC5, 1}, {noteD5, 4}, // 9
	{noteD5, 4}, {noteD5, 4}, // 10
	{noteE5, 2}, {noteC5, 2}, {noteG5, 8}, {noteG5, 2}, {noteE5, 2}, // 11–12
	{noteF5, 1}, {noteG5, 1}, {noteF5, 2}, {noteE5, 2}, {noteD5, 2}, // 13
	{noteC5, 1}, {noteD5, 1}, {noteC5, 2}, {noteA4, 2}, {noteC5, 2}, // 14
	{noteD5, 1}, {noteE5, 1}, {noteD5, 2}, {noteC5, 2}, {noteB4, 2}, // 15
	{noteC5, 1}, {noteD5, 1}, {noteC5, 2}, {noteB4, 2}, {noteA4, 2}, // 16
}

// A deliberately simple bass-and-offbeat-chord accompaniment in C major.
var russianDanceChords = [...]musicChord{
	{43, true}, {43, true}, {36, false}, {36, false},
	{41, false}, {36, false}, {41, false}, {36, false},
	{43, true}, {43, true}, {36, false}, {36, false},
	{41, false}, {41, false}, {43, true}, {43, true},
}

// RussianDancePCM renders a looping, deliberately primitive MIDI-style theme as
// stereo float32 PCM. Oscillators and note data need no soundfonts or MIDI device.
func RussianDancePCM(sampleRate int) []byte {
	step := 60.0 / RussianDanceTempoBPM / musicStepsPerBeat
	stepsPerPass := len(russianDanceChords) * musicBeatsPerBar * musicStepsPerBeat
	frames := int(math.Round(float64(stepsPerPass*musicPasses) * step * float64(sampleRate)))
	mono := make([]float64, frames)
	for pass := 0; pass < musicPasses; pass++ {
		cursor := pass * stepsPerPass
		voice := musicReed
		if pass%2 == 1 {
			voice = musicKeys
		}
		for _, note := range russianDanceMelody {
			mixMusicNote(mono, sampleRate, float64(cursor)*step, float64(note.steps)*step*0.94, note.pitch, voice, 0.4)
			cursor += int(note.steps)
		}
		for bar, chord := range russianDanceChords {
			start := float64(pass*stepsPerPass+bar*musicBeatsPerBar*musicStepsPerBeat) * step
			mixMusicNote(mono, sampleRate, start, 3*step, chord.root, musicBass, 0.24)
			mixMusicNote(mono, sampleRate, start+4*step, 3*step, chord.root+7, musicBass, 0.19)
			for _, offbeat := range [...]float64{2, 6} {
				for _, interval := range [...]uint8{12, 16, 19} {
					mixMusicNote(mono, sampleRate, start+offbeat*step, 1.5*step, chord.root+interval, musicChordVoice, 0.065)
				}
				if chord.dominant {
					mixMusicNote(mono, sampleRate, start+offbeat*step, 1.5*step, chord.root+22, musicChordVoice, 0.05)
				}
			}
		}
	}
	pcm := make([]byte, frames*8)
	for i, mixed := range mono {
		// Eight-bit amplitude steps give the old synth a slightly grainy texture.
		sample := float32(math.Round(0.9*math.Tanh(mixed)*127) / 127)
		bits := math.Float32bits(sample)
		binary.LittleEndian.PutUint32(pcm[i*8:], bits)
		binary.LittleEndian.PutUint32(pcm[i*8+4:], bits)
	}
	return pcm
}

func mixMusicNote(mono []float64, sampleRate int, start, duration float64, pitch uint8, voice musicVoice, gain float64) {
	first := int(math.Round(start * float64(sampleRate)))
	frames := min(int(math.Round(duration*float64(sampleRate))), len(mono)-first)
	frequency := 440 * math.Exp2((float64(pitch)-69)/12)
	for frame := 0; frame < frames; frame++ {
		t := float64(frame) / float64(sampleRate)
		phase := 2 * math.Pi * frequency * t
		var wave float64
		switch voice {
		case musicReed:
			wave = 0.7*math.Sin(phase) + 0.22*math.Sin(3*phase) + 0.08*math.Sin(5*phase)
		case musicKeys:
			wave = math.Sin(phase + 1.4*math.Sin(2*phase)*math.Exp(-t/0.13))
		case musicBass:
			wave = 0.8*math.Sin(phase) + 0.2*math.Sin(2*phase)
		case musicChordVoice:
			wave = 0.85*math.Sin(phase) - 0.1*math.Sin(3*phase) + 0.05*math.Sin(5*phase)
		}
		attack := min(1, t/0.003)
		release := min(1, float64(frames-1-frame)/(0.012*float64(sampleRate)))
		envelope := attack * release * (0.65 + 0.35*math.Exp(-t/0.15))
		mono[first+frame] += wave * envelope * gain
	}
}
