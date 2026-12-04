// Package weapon defines the weapons shared by the game and its interface.
package weapon

type Kind uint8

const (
	Shotgun Kind = iota
	MachineGun
	Bazooka
	Flamethrower
	Count
)

func (kind Kind) String() string {
	switch kind {
	case Shotgun:
		return "Дробовик"
	case MachineGun:
		return "Пулемёт"
	case Bazooka:
		return "Базука"
	case Flamethrower:
		return "Огнемёт"
	default:
		return "Неизвестное оружие"
	}
}
