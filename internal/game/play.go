package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"murtazik/internal/ui"
	"murtazik/internal/weapon"
)

// playScreen owns the arena, its murtaziks, and the selected weapon.
type playScreen struct {
	arena          arena
	weapons        *ui.WeaponBar
	ammo           weapon.AmmoStock
	murtaziks      []murtazik
	spawns         spawnDirector
	health         int
	defeatProgress float64
	scene          *ebiten.Image
}

func newPlay() *playScreen {
	s := &playScreen{
		arena:     newArena(),
		weapons:   ui.NewWeaponBar(image.Rect(0, arenaHeight, Width, Height)),
		ammo:      weapon.NewAmmoStock(),
		murtaziks: make([]murtazik, min(initialMurtazikCount, maxMurtazikCount), maxMurtazikCount),
		spawns:    newSpawnDirector(),
		health:    maxPlayerHealth,
		scene:     ebiten.NewImage(Width, Height),
	}
	for i := range s.murtaziks {
		s.murtaziks[i] = s.arena.spawnMurtazik()
	}
	return s
}

func (s *playScreen) Update() action {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return showMenu
	}
	delta := 1 / float64(ebiten.TPS())
	if s.health == 0 {
		s.updateDefeat(delta)
		return noAction
	}
	s.weapons.Update()
	for i := range s.murtaziks {
		walker := &s.murtaziks[i]
		walker.Update(delta)
		if walker.reachesExit(Width) {
			s.takeEscapeDamage(walker.damage)
			if s.health == 0 {
				return noAction
			}
		}
		if walker.hasExited(Width) {
			s.murtaziks[i] = s.arena.spawnMurtazik()
		}
	}
	if s.spawns.Update(delta, len(s.murtaziks)) {
		s.murtaziks = append(s.murtaziks, s.arena.spawnMurtazik())
	}
	return noAction
}

func (s *playScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	// Render the whole game into one reusable image so that the defeat palette
	// affects the arena, walkers, health bar, and weapon icons together.
	s.scene.Clear()
	s.arena.Draw(s.scene)
	for i := range s.murtaziks {
		s.murtaziks[i].Draw(s.scene)
	}
	if position, visible := s.aimPosition(); visible {
		field := s.scene.SubImage(playFieldBounds()).(*ebiten.Image)
		ui.DrawCrosshair(field, position)
	}
	theme.DrawPlayHeader(s.scene, Title, float64(s.health)*100/float64(maxPlayerHealth))
	s.weapons.Draw(s.scene, theme, &s.ammo)
	if s.health > 0 {
		dst.DrawImage(s.scene, nil)
		return
	}
	colorm.DrawImage(dst, s.scene, defeatColors(s.defeatProgress), nil)
	theme.DrawDefeat(dst, playFieldBounds())
}

func playFieldBounds() image.Rectangle {
	return image.Rect(0, ui.PlayHeaderHeight, Width, arenaHeight)
}

func (s *playScreen) aimPosition() (image.Point, bool) {
	x, y := ebiten.CursorPosition()
	position := image.Pt(x, y)
	visible := s.health > 0 && ebiten.IsFocused() && position.In(playFieldBounds())
	return position, visible
}
