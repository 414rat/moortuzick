package weapon

import "time"

const (
	ShotgunReloadDuration      = 2 * time.Second
	MachineGunReloadDuration   = 200 * time.Millisecond
	BazookaReloadDuration      = 4 * time.Second
	FlamethrowerReloadDuration = 100 * time.Millisecond

	// Damage accounts for the full health variation: ordinary 180–220 HP,
	// brute 450–550 HP. Two machine-gun hits and four flame hits cannot kill
	// a full-health ordinary murtazik; the next hit always does.
	ShotgunDamage      = 220
	MachineGunDamage   = 74
	BazookaDamage      = 550
	FlamethrowerDamage = 44
)

// Settings describes the individual behavior of each weapon kind.
type Settings struct {
	Damage         int
	ReloadDuration time.Duration
	AnimateReload  bool
}

func (kind Kind) Settings() Settings {
	switch kind {
	case Shotgun:
		return Settings{Damage: ShotgunDamage, ReloadDuration: ShotgunReloadDuration, AnimateReload: true}
	case MachineGun:
		return Settings{Damage: MachineGunDamage, ReloadDuration: MachineGunReloadDuration, AnimateReload: true}
	case Bazooka:
		return Settings{Damage: BazookaDamage, ReloadDuration: BazookaReloadDuration, AnimateReload: true}
	case Flamethrower:
		return Settings{Damage: FlamethrowerDamage, ReloadDuration: FlamethrowerReloadDuration, AnimateReload: false}
	default:
		return Settings{}
	}
}
