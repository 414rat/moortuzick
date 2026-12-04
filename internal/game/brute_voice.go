package game

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	bruteBurnVoiceChance      = 0.4
	bruteBurnVoiceIntervalMin = 1.5
	bruteBurnVoiceIntervalMax = 3.0
)

func (s *playScreen) updateBruteBurnVoices() {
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
		if walker.kind != bruteMoortuzick || walker.health <= 0 || !burning[walker.id] || s.survivalTime < walker.nextBurnVoice {
			continue
		}
		// One attempt per character, independent of the number of attached flames.
		walker.nextBurnVoice = s.survivalTime + bruteBurnVoiceIntervalMin +
			rand.Float64()*(bruteBurnVoiceIntervalMax-bruteBurnVoiceIntervalMin)
		if rand.Float64() < bruteBurnVoiceChance {
			s.sounds.PlayBruteBurnVoice()
		}
	}
}
