package sound

import (
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"moortuzick/internal/assets"
)

type BurnVoiceKind uint8

const (
	OrdinaryBurnVoice BurnVoiceKind = iota
	RunnerBurnVoice
	BruteBurnVoice
	burnVoiceKindCount
)

var burnVoiceVolumes = [burnVoiceKindCount]float64{OrdinaryBurnVoiceVolume, RunnerBurnVoiceVolume, BruteBurnVoiceVolume}

func newBurnVoices(context *audio.Context) [burnVoiceKindCount][]*audio.Player {
	lines := [burnVoiceKindCount][]assets.BurnVoice{
		OrdinaryBurnVoice: {assets.OrdinaryAI, assets.OrdinaryOI, assets.OrdinaryUI},
		RunnerBurnVoice:   {assets.RunnerAH, assets.RunnerScream},
		BruteBurnVoice:    {assets.BruteOH, assets.BruteUH},
	}
	var players [burnVoiceKindCount][]*audio.Player
	for kind, phrases := range lines {
		for _, phrase := range phrases {
			pcm, err := assets.BurnVoicePCM(context.SampleRate(), phrase)
			if err != nil {
				log.Printf("load burn voice %d: %v", phrase, err)
				continue
			}
			player := context.NewPlayerF32FromBytes(pcm)
			player.SetVolume(burnVoiceVolumes[kind])
			players[kind] = append(players[kind], player)
		}
	}
	return players
}

func (effects *Effects) PlayBurnVoice(kind BurnVoiceKind) {
	if !effects.enabled || effects.effectsGain == 0 {
		return
	}
	// Let each reaction finish before another burning character speaks.
	for _, voices := range effects.burnVoices {
		for _, player := range voices {
			if player.IsPlaying() {
				return
			}
		}
	}
	if kind >= burnVoiceKindCount || len(effects.burnVoices[kind]) == 0 {
		return
	}
	voices := effects.burnVoices[kind]
	player := voices[rand.IntN(len(voices))]
	if err := player.Rewind(); err != nil {
		log.Printf("rewind burn voice: %v", err)
		return
	}
	player.Play()
}

func (effects *Effects) PauseBurnVoices() {
	for _, voices := range effects.burnVoices {
		for _, player := range voices {
			player.Pause()
		}
	}
}
