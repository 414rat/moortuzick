package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"moortuzick/internal/sound"
	"moortuzick/internal/ui"
	"moortuzick/internal/weapon"
)

// playScreen owns the arena, its moortuzicks, and the selected weapon.
type playScreen struct {
	arena          arena
	weapons        *ui.WeaponBar
	ammo           weapon.AmmoStock
	firing         weapon.FiringState
	sounds         *sound.Effects
	moortuzicks    []moortuzick
	ragdolls       []ragdoll
	wallChips      []wallChip
	sparks         []explosionSpark
	flames         []flame
	blood          bloodState
	spawns         spawnDirector
	health         int
	survivalTime   float64
	score          uint64 // Total HP actually removed from enemies during this session.
	recordHandled  bool
	nextWalkerID   uint64
	defeatProgress float64
	scene          *ebiten.Image
}

func newPlay(sounds *sound.Effects) *playScreen {
	s := &playScreen{
		arena:       newArena(),
		weapons:     ui.NewWeaponBar(image.Rect(0, arenaHeight, Width, Height)),
		ammo:        weapon.NewAmmoStock(),
		sounds:      sounds,
		moortuzicks: make([]moortuzick, min(initialMoortuzickCount, maxMoortuzickCount), maxMoortuzickCount),
		spawns:      newSpawnDirector(),
		health:      maxPlayerHealth,
		scene:       ebiten.NewImage(Width, Height),
	}
	for i := range s.moortuzicks {
		s.moortuzicks[i] = s.spawnWalker()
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
	s.survivalTime += delta
	s.weapons.Update()
	s.firing.Update(delta)
	if position, aiming := s.aimPosition(); aiming && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		kind := s.weapons.Selected()
		if s.firing.TryFire(kind, &s.ammo) {
			s.sounds.PlayShot(kind)
			s.shootAt(position, kind)
		}
	}
	s.updateRagdolls(delta)
	s.updateWallChips(delta)
	s.updateSparks(delta)
	s.blood.Update(delta, s.arena.platforms)
	for i := range s.moortuzicks {
		s.moortuzicks[i].Update(delta)
	}
	s.updateFlames(delta)
	for i := range s.moortuzicks {
		walker := &s.moortuzicks[i]
		if walker.reachesExit(Width) {
			s.takeEscapeDamage(walker.damage)
			if s.health == 0 {
				return noAction
			}
		}
		if walker.hasExited(Width) {
			s.moortuzicks[i] = s.spawnWalker()
		}
	}
	if s.spawns.Update(delta, len(s.moortuzicks)) {
		s.moortuzicks = append(s.moortuzicks, s.spawnWalker())
	}
	s.updateBruteBurnVoices()
	return noAction
}

func (s *playScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	// Render the whole game into one reusable image so that the defeat palette
	// affects the arena, walkers, health bar, and weapon icons together.
	s.scene.Clear()
	s.arena.Draw(s.scene)
	field := s.scene.SubImage(playFieldBounds()).(*ebiten.Image)
	s.blood.Draw(field)
	for i := range s.wallChips {
		s.wallChips[i].Draw(field)
	}
	for i := range s.sparks {
		s.sparks[i].Draw(field)
	}
	for i := range s.ragdolls {
		s.ragdolls[i].Draw(field)
	}
	for i := range s.moortuzicks {
		s.moortuzicks[i].Draw(s.scene)
	}
	s.drawFlames(field)
	if position, visible := s.aimPosition(); visible {
		ui.DrawCrosshair(field, position)
	}
	theme.DrawPlayHeader(s.scene, Title, float64(s.health)*100/float64(maxPlayerHealth), s.survivalTime, s.score)
	s.weapons.Draw(s.scene, theme, &s.ammo, &s.firing)
	if s.health > 0 {
		dst.DrawImage(s.scene, nil)
		return
	}
	colorm.DrawImage(dst, s.scene, defeatColors(s.defeatProgress), nil)
	theme.DrawDefeat(dst, playFieldBounds(), s.survivalTime, s.score)
}

func playFieldBounds() image.Rectangle {
	return image.Rect(0, ui.PlayHeaderHeight, Width, arenaHeight)
}

func (s *playScreen) spawnWalker() moortuzick {
	walker := s.arena.spawnMoortuzick()
	s.nextWalkerID++
	walker.id = s.nextWalkerID
	return walker
}

func (s *playScreen) walkerIndex(id uint64) int {
	for i := range s.moortuzicks {
		if s.moortuzicks[i].id == id {
			return i
		}
	}
	return -1
}

func (s *playScreen) aimPosition() (image.Point, bool) {
	x, y := ebiten.CursorPosition()
	position := image.Pt(x, y)
	visible := s.health > 0 && ebiten.IsFocused() && position.In(playFieldBounds())
	return position, visible
}

func (s *playScreen) flamethrowerFiring() bool {
	_, aiming := s.aimPosition()
	return aiming && s.weapons.Selected() == weapon.Flamethrower &&
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) &&
		(s.ammo.Remaining(weapon.Flamethrower) > 0 || s.firing.ReloadRemaining(weapon.Flamethrower) > 0)
}
