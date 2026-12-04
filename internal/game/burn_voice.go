package game

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"moortuzick/internal/sound"
)

const (
	burnVoiceChance      = 0.7
	burnVoiceIntervalMin = 0.75
	burnVoiceIntervalMax = 1.5
)

func (s *playScreen) updateBurnVoices() {
	if len(s.flames) == 0 || !ebiten.IsFocused() {
		return
	}
	burning := make(map[uint64]bool)
	for _, fire := range s.flames {
		if fire.targetID != 0 && fire.age < fire.lifetime {
			burning[fire.targetID] = true
		}
	}
	for i := range s.moortuzicks {
		walker := &s.moortuzicks[i]
		if walker.health <= 0 || !burning[walker.id] || s.survivalTime < walker.nextBurnVoice {
			continue
		}
		// One attempt per character, independent of the number of attached flames.
		walker.nextBurnVoice = s.survivalTime + burnVoiceIntervalMin +
			rand.Float64()*(burnVoiceIntervalMax-burnVoiceIntervalMin)
		if rand.Float64() >= burnVoiceChance {
			continue
		}
		switch walker.kind {
		case ordinaryMoortuzick:
			s.sounds.PlayBurnVoice(sound.OrdinaryBurnVoice)
		case runnerMoortuzick:
			s.sounds.PlayBurnVoice(sound.RunnerBurnVoice)
		case bruteMoortuzick:
			s.sounds.PlayBurnVoice(sound.BruteBurnVoice)
		}
	}
}
