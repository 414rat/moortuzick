package weapon

import "time"

const (
	ShotgunReloadDuration      = time.Second
	MachineGunReloadDuration   = 100 * time.Millisecond
	BazookaReloadDuration      = 4 * time.Second
	FlamethrowerReloadDuration = 50 * time.Millisecond

	// Damage accounts for the full health variation: ordinary 180–220 HP,
	// brute 450–550 HP. Three full machine-gun hits cover an ordinary target.
	ShotgunDamage      = 220
	MachineGunDamage   = 74
	BazookaDamage      = 550
	FlamethrowerDamage = 8 // Damage per burn pulse from one flame.

	FlamethrowerBurnDuration = 8 * time.Second
	FlamethrowerBurnInterval = 500 * time.Millisecond

	// Logical pixels: the splash diameter matches an ordinary head at scale 1.
	ShotgunSplashRadius    = 6.0
	MachineGunSplashRadius = ShotgunSplashRadius / 3

	// Probability that the impact center stays exactly at the aimed point.
	ShotgunAccuracy      = 0.95
	MachineGunAccuracy   = 0.85
	BazookaAccuracy      = 0.65
	FlamethrowerAccuracy = 0.55

	// Maximum impact-center deviation, in logical pixels, on an inaccurate shot.
	ShotgunSpreadRadius      = 4.0
	MachineGunSpreadRadius   = 8.0
	BazookaSpreadRadius      = 20.0
	FlamethrowerSpreadRadius = 36.0
)

// Settings describes the individual behavior of each weapon kind.
type Settings struct {
	Damage         int
	ReloadDuration time.Duration
	AnimateReload  bool
	SplashRadius   float64 // Silhouette-based splash; bazooka uses its own radial blast.
	Accuracy       float64 // Chance [0, 1] of keeping the aimed impact point.
	SpreadRadius   float64 // Maximum deviation of the impact center in logical pixels.
	BurnDuration   time.Duration
	BurnInterval   time.Duration
}

func (kind Kind) Settings() Settings {
	switch kind {
	case Shotgun:
		return Settings{
			Damage: ShotgunDamage, ReloadDuration: ShotgunReloadDuration, AnimateReload: true,
			SplashRadius: ShotgunSplashRadius, Accuracy: ShotgunAccuracy, SpreadRadius: ShotgunSpreadRadius,
		}
	case MachineGun:
		return Settings{
			Damage: MachineGunDamage, ReloadDuration: MachineGunReloadDuration, AnimateReload: true,
			SplashRadius: MachineGunSplashRadius, Accuracy: MachineGunAccuracy, SpreadRadius: MachineGunSpreadRadius,
		}
	case Bazooka:
		return Settings{
			Damage: BazookaDamage, ReloadDuration: BazookaReloadDuration, AnimateReload: true,
			Accuracy: BazookaAccuracy, SpreadRadius: BazookaSpreadRadius,
		}
	case Flamethrower:
		return Settings{
			Damage: FlamethrowerDamage, ReloadDuration: FlamethrowerReloadDuration, AnimateReload: false,
			Accuracy: FlamethrowerAccuracy, SpreadRadius: FlamethrowerSpreadRadius,
			BurnDuration: FlamethrowerBurnDuration, BurnInterval: FlamethrowerBurnInterval,
		}
	default:
		return Settings{}
	}
}
