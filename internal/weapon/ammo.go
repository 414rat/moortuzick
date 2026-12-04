package weapon

const (
	ShotgunInitialAmmo      = 50
	MachineGunInitialAmmo   = 500
	BazookaInitialAmmo      = 10
	FlamethrowerInitialAmmo = 500
)

// Total reserve capacity, independently of the weapon's reload timer.
const (
	ShotgunMaxAmmo      = 100
	MachineGunMaxAmmo   = 750
	BazookaMaxAmmo      = 15
	FlamethrowerMaxAmmo = 750
)

func (kind Kind) MaxAmmo() int {
	switch kind {
	case Shotgun:
		return ShotgunMaxAmmo
	case MachineGun:
		return MachineGunMaxAmmo
	case Bazooka:
		return BazookaMaxAmmo
	case Flamethrower:
		return FlamethrowerMaxAmmo
	default:
		return 0
	}
}

// Ammunition awarded by the corresponding parachute supply crate.
const (
	ShotgunSupplyAmmo      = 20
	MachineGunSupplyAmmo   = 100
	BazookaSupplyAmmo      = 3
	FlamethrowerSupplyAmmo = 100
)

// AmmoStock belongs to a game session, independently of weapon selection.
type AmmoStock struct {
	remaining [Count]int
}

func NewAmmoStock() AmmoStock {
	stock := AmmoStock{}
	stock.Add(Shotgun, ShotgunInitialAmmo)
	stock.Add(MachineGun, MachineGunInitialAmmo)
	stock.Add(Bazooka, BazookaInitialAmmo)
	stock.Add(Flamethrower, FlamethrowerInitialAmmo)
	return stock
}

func (stock *AmmoStock) Remaining(kind Kind) int {
	if kind >= Count {
		return 0
	}
	return stock.remaining[kind]
}

// Add replenishes a weapon up to its capacity, including an empty reserve.
func (stock *AmmoStock) Add(kind Kind, amount int) {
	if kind >= Count || amount <= 0 {
		return
	}
	room := max(0, kind.MaxAmmo()-stock.remaining[kind])
	stock.remaining[kind] += min(amount, room)
}

// Consume spends one charge, returning false if that weapon has no ammo left.
func (stock *AmmoStock) Consume(kind Kind) bool {
	if kind >= Count || stock.remaining[kind] <= 0 {
		return false
	}
	stock.remaining[kind]--
	return true
}
