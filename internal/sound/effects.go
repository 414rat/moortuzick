// Package sound owns reusable sound-effect players for the application.
package sound

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"moortuzick/internal/assets"
	"moortuzick/internal/weapon"
)

const (
	sampleRate              = 44100
	ShotgunVolume           = 0.65 // Range: 0 (silent) to 1 (full volume).
	MachineGunVolume        = 0.5  // Range: 0 (silent) to 1 (full volume).
	BazookaVolume           = 1.0  // Range: 0 (silent) to 1 (full volume).
	DryFireVolume           = 0.55 // Range: 0 (silent) to 1 (full volume).
	MusicVolume             = 0.15 // Range: 0 (silent) to 1 (full volume).
	FlamethrowerVolume      = 0.45 // Range: 0 (silent) to 1 (full volume).
	FireCrackleVolume       = 0.4  // Range: 0 (silent) to 1 (full volume).
	OrdinaryBurnVoiceVolume = 0.75 // Range: 0 (silent) to 1 (full volume).
	RunnerBurnVoiceVolume   = 0.7  // Range: 0 (silent) to 1 (full volume).
	BruteBurnVoiceVolume    = 0.75 // Range: 0 (silent) to 1 (full volume).
)

type Effects struct {
	enabled      bool
	effectsGain  float64
	musicGain    float64
	shotgun      *audio.Player
	machineGun   *audio.Player
	bazooka      *audio.Player
	dryFire      *audio.Player
	music        loopEffect
	flamethrower loopEffect
	fireCrackle  loopEffect
	burnVoices   [burnVoiceKindCount][]*audio.Player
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
	dryFire := context.NewPlayerF32FromBytes(assets.DryFirePCM(context.SampleRate()))
	dryFire.SetVolume(DryFireVolume)
	return &Effects{
		enabled: true, effectsGain: 1, musicGain: 1,
		shotgun: shotgun, machineGun: machineGun, bazooka: bazooka, dryFire: dryFire,
		music:        newLoopEffect(context, "background music", assets.RussianDancePCM(context.SampleRate()), MusicVolume),
		flamethrower: newLoopEffect(context, "flamethrower", assets.FlamethrowerPCM(context.SampleRate()), FlamethrowerVolume),
		fireCrackle:  newLoopEffect(context, "fire crackle", assets.FireCracklePCM(context.SampleRate()), FireCrackleVolume),
		burnVoices:   newBurnVoices(context),
	}
}

// SetEnabled stops every active sound immediately when muting. Re-enabling
// allows new shots and current fire ambience without resuming old reactions.
func (effects *Effects) SetEnabled(enabled bool) {
	effects.enabled = enabled
	if enabled {
		return
	}
	for _, player := range [...]*audio.Player{effects.shotgun, effects.machineGun, effects.bazooka, effects.dryFire} {
		if player != nil {
			player.Pause()
		}
	}
	effects.music.pause()
	effects.PauseFireSounds()
}

// PlayShot is called only after a charge was spent, for hits and misses alike.
func (effects *Effects) PlayShot(kind weapon.Kind) {
	if !effects.enabled || effects.effectsGain == 0 {
		return
	}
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

// PlayDryFire reports an empty trigger pull without playing a shot.
func (effects *Effects) PlayDryFire() {
	if !effects.enabled || effects.effectsGain == 0 {
		return
	}
	effects.dryFire.Pause()
	if err := effects.dryFire.Rewind(); err != nil {
		log.Printf("rewind dry-fire sound: %v", err)
		return
	}
	effects.dryFire.Play()
}
