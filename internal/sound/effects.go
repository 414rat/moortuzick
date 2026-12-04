// Package sound owns reusable sound-effect players for the application.
package sound

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"murtazik/internal/assets"
	"murtazik/internal/weapon"
)

const (
	sampleRate    = 44100
	ShotgunVolume = 0.65 // Range: 0 (silent) to 1 (full volume).
)

type Effects struct {
	shotgun *audio.Player
}

// NewEffects shares the application's single audio context across game sessions.
func NewEffects() *Effects {
	context := audio.CurrentContext()
	if context == nil {
		context = audio.NewContext(sampleRate)
	}
	shotgun := context.NewPlayerF32FromBytes(assets.ShotgunPCM(context.SampleRate()))
	shotgun.SetVolume(ShotgunVolume)
	return &Effects{shotgun: shotgun}
}

// PlayShot is called only after a charge was spent, for hits and misses alike.
func (effects *Effects) PlayShot(kind weapon.Kind) {
	if kind != weapon.Shotgun {
		return
	}
	effects.shotgun.Pause()
	if err := effects.shotgun.Rewind(); err != nil {
		log.Printf("rewind shotgun sound: %v", err)
		return
	}
	effects.shotgun.Play()
}
