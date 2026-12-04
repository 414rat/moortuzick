package sound

import (
	"bytes"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const fireSoundFadeDuration = 50 * time.Millisecond

type loopEffect struct {
	player       *audio.Player
	volume, gain float64
}

func newLoopEffect(context *audio.Context, name string, pcm []byte, volume float64) loopEffect {
	source := audio.NewInfiniteLoopF32(bytes.NewReader(pcm), int64(len(pcm)))
	player, err := context.NewPlayerF32(source)
	if err != nil {
		log.Printf("create %s sound: %v", name, err)
		return loopEffect{}
	}
	player.SetVolume(0)
	return loopEffect{player: player, volume: volume}
}

func (effect *loopEffect) update(active bool, delta float64) {
	if effect.player == nil || delta <= 0 {
		return
	}
	step := delta / fireSoundFadeDuration.Seconds()
	if active {
		effect.gain = min(1, effect.gain+step)
	} else {
		effect.gain = max(0, effect.gain-step)
	}
	if effect.gain <= 1e-9 {
		effect.pause()
		return
	}
	effect.player.SetVolume(effect.volume * effect.gain)
	if !effect.player.IsPlaying() {
		effect.player.Play()
	}
}

func (effect *loopEffect) pause() {
	if effect.player == nil {
		return
	}
	effect.player.Pause()
	effect.player.SetVolume(0)
	effect.gain = 0
}

// UpdateFireSounds keeps two independent loops running without restarting on
// each shot: the gas jet follows the trigger, crackling follows active flames.
func (effects *Effects) UpdateFireSounds(firing, burning bool, delta float64) {
	if !effects.enabled || effects.effectsGain == 0 {
		return
	}
	effects.flamethrower.update(firing, delta)
	effects.fireCrackle.update(burning, delta)
}

// PauseFireSounds silences fire loops and burn reactions when gameplay is suspended.
func (effects *Effects) PauseFireSounds() {
	effects.flamethrower.pause()
	effects.fireCrackle.pause()
	effects.PauseBurnVoices()
}
