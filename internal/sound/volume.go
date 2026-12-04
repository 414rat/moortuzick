package sound

import "github.com/hajimehoshi/ebiten/v2/audio"

// SetVolumes accepts independent channel levels in [0, 1]. Music uses a
// quadratic curve for finer quiet settings. Zero immediately silences a channel;
// raising its level does not resume old shots or reactions.
func (effects *Effects) SetVolumes(effectsLevel, musicLevel float64) {
	effects.effectsGain = max(0, min(1, effectsLevel))
	musicLevel = max(0, min(1, musicLevel))
	effects.musicGain = musicLevel * musicLevel
	shots := [...]struct {
		player *audio.Player
		volume float64
	}{
		{effects.shotgun, ShotgunVolume},
		{effects.machineGun, MachineGunVolume},
		{effects.bazooka, BazookaVolume},
		{effects.dryFire, DryFireVolume},
	}
	for _, shot := range shots {
		setPlayerVolume(shot.player, shot.volume*effects.effectsGain)
	}
	for kind, voices := range effects.burnVoices {
		for _, player := range voices {
			setPlayerVolume(player, burnVoiceVolumes[kind]*effects.effectsGain)
		}
	}
	effects.flamethrower.setVolume(FlamethrowerVolume * effects.effectsGain)
	effects.fireCrackle.setVolume(FireCrackleVolume * effects.effectsGain)
	effects.music.setVolume(MusicVolume * effects.musicGain)
}

func setPlayerVolume(player *audio.Player, volume float64) {
	if player == nil {
		return
	}
	player.SetVolume(volume)
	if volume == 0 {
		player.Pause()
	}
}

func (effect *loopEffect) setVolume(volume float64) {
	effect.volume = volume
	if volume == 0 {
		effect.pause()
	} else if effect.player != nil {
		effect.player.SetVolume(volume * effect.gain)
	}
}
