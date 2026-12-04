// Package sound owns reusable sound-effect players for the application.
package sound

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"moortuzick/internal/assets"
	"moortuzick/internal/weapon"
)

const (
	sampleRate           = 44100
	ShotgunVolume        = 0.65 // Range: 0 (silent) to 1 (full volume).
	MachineGunVolume     = 0.5  // Range: 0 (silent) to 1 (full volume).
	BazookaVolume        = 1.0  // Range: 0 (silent) to 1 (full volume).
	FlamethrowerVolume   = 0.45 // Range: 0 (silent) to 1 (full volume).
	FireCrackleVolume    = 0.4  // Range: 0 (silent) to 1 (full volume).
	BruteBurnVoiceVolume = 0.75 // Range: 0 (silent) to 1 (full volume).
)

type Effects struct {
	shotgun         *audio.Player
	machineGun      *audio.Player
	bazooka         *audio.Player
	flamethrower    loopEffect
	fireCrackle     loopEffect
	bruteBurnVoices [2]*audio.Player
}

// NewEffects shares the application's single audio context across game sessions.
func NewEffects() *Effects {
	context := audio.CurrentContext()
	if context == nil {
		context = audio.NewContext(sampleRate)
	}
	shotgun := context.NewPlayerF32FromBytes(assets.ShotgunPCM(context.SampleRate()))
	shotgun.SetVolume(ShotgunVolume)
	machineGun := context.NewPlayerF32FromBytes(assets.MachineGunPCM(context.SampleRate()))
	machineGun.SetVolume(MachineGunVolume)
	bazooka := context.NewPlayerF32FromBytes(assets.BazookaPCM(context.SampleRate()))
	bazooka.SetVolume(BazookaVolume)
	return &Effects{
		shotgun: shotgun, machineGun: machineGun, bazooka: bazooka,
		flamethrower:    newLoopEffect(context, "flamethrower", assets.FlamethrowerPCM(context.SampleRate()), FlamethrowerVolume),
		fireCrackle:     newLoopEffect(context, "fire crackle", assets.FireCracklePCM(context.SampleRate()), FireCrackleVolume),
		bruteBurnVoices: newBruteBurnVoices(context),
	}
}

// PlayShot is called only after a charge was spent, for hits and misses alike.
func (effects *Effects) PlayShot(kind weapon.Kind) {
	var player *audio.Player
	switch kind {
	case weapon.Shotgun:
		player = effects.shotgun
	case weapon.MachineGun:
		player = effects.machineGun
	case weapon.Bazooka:
		player = effects.bazooka
	default:
		return
	}
	player.Pause()
	if err := player.Rewind(); err != nil {
		log.Printf("rewind %s sound: %v", kind, err)
		return
	}
	player.Play()
}
