package sound

import (
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"moortuzick/internal/assets"
)

func newBruteBurnVoices(context *audio.Context) [2]*audio.Player {
	var players [2]*audio.Player
	for i := range players {
		pcm, err := assets.BruteBurnVoicePCM(context.SampleRate(), i == 1)
		if err != nil {
			log.Printf("load brute burn voice %d: %v", i, err)
			continue
		}
		players[i] = context.NewPlayerF32FromBytes(pcm)
		players[i].SetVolume(BruteBurnVoiceVolume)
	}
	return players
}

func (effects *Effects) PlayBruteBurnVoice() {
	// Let each word finish instead of restarting it for another burning brute.
	for _, player := range effects.bruteBurnVoices {
		if player != nil && player.IsPlaying() {
			return
		}
	}
	player := effects.bruteBurnVoices[rand.IntN(len(effects.bruteBurnVoices))]
	if player == nil {
		return
	}
	if err := player.Rewind(); err != nil {
		log.Printf("rewind brute burn voice: %v", err)
		return
	}
	player.Play()
}

func (effects *Effects) PauseBruteBurnVoices() {
	for _, player := range effects.bruteBurnVoices {
		if player != nil {
			player.Pause()
		}
	}
}
