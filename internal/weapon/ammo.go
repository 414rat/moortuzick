package weapon

const (
	ShotgunInitialAmmo      = 100
	MachineGunInitialAmmo   = 500
	BazookaInitialAmmo      = 10
	FlamethrowerInitialAmmo = 200
)

// AmmoStock belongs to a game session, independently of weapon selection.
type AmmoStock struct {
	remaining [Count]int
}

func NewAmmoStock() AmmoStock {
	return AmmoStock{remaining: [Count]int{
		Shotgun:      ShotgunInitialAmmo,
		MachineGun:   MachineGunInitialAmmo,
		Bazooka:      BazookaInitialAmmo,
		Flamethrower: FlamethrowerInitialAmmo,
	}}
}

func (stock *AmmoStock) Remaining(kind Kind) int {
	if kind >= Count {
		return 0
	}
	return stock.remaining[kind]
}

// Consume spends one charge, returning false if that weapon has no ammo left.
func (stock *AmmoStock) Consume(kind Kind) bool {
	if kind >= Count || stock.remaining[kind] <= 0 {
		return false
	}
	stock.remaining[kind]--
	return true
}
