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

// Repeated empty trigger clicks while holding the button, in active seconds.
const dryFireRepeatInterval = 0.25

// playScreen owns the arena, its moortuzicks, and the selected weapon.
type playScreen struct {
	arena                arena
	weapons              *ui.WeaponBar
	ammo                 weapon.AmmoStock
	firing               weapon.FiringState
	dryFireRemaining     float64
	recoil               recoilState
	fieldOffset          image.Point // Last rendered translation, used to aim at the visible world.
	sounds               *sound.Effects
	preferences          *preferences
	moortuzicks          []moortuzick
	ragdolls             []ragdoll
	wallChips            []wallChip
	sparks               []explosionSpark
	flames               []flame
	blood                bloodState
	spawns               spawnDirector
	supplies             []supply
	supplySpawnRemaining float64
	health               int
	survivalTime         float64
	score                uint64 // Total maximum health of enemies killed during this session.
	nextWalkerID         uint64
	defeatElapsed        float64
	defeatContinued      bool
	fieldScene           *ebiten.Image
	scene                *ebiten.Image
}

func newPlay(sounds *sound.Effects, options *preferences) *playScreen {
	s := &playScreen{
		arena:                newArena(),
		weapons:              ui.NewWeaponBar(image.Rect(0, arenaHeight, Width, Height)),
		ammo:                 weapon.NewAmmoStock(),
		sounds:               sounds,
		preferences:          options,
		moortuzicks:          make([]moortuzick, min(initialMoortuzickCount, maxMoortuzickCount), maxMoortuzickCount),
		spawns:               newSpawnDirector(),
		supplySpawnRemaining: supplySpawnInterval.Seconds(),
		health:               maxPlayerHealth,
		fieldScene:           ebiten.NewImage(Width, arenaHeight),
		scene:                ebiten.NewImage(Width, Height),
	}
	for i := range s.moortuzicks {
		s.moortuzicks[i] = s.spawnWalker()
	}
	return s
}

func (s *playScreen) Update() action {
	delta := 1 / float64(ebiten.TPS())
	if s.health == 0 {
		return s.updateDefeat(delta)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return showMenu
	}
	s.survivalTime += delta
	s.recoil.update(delta)
	s.weapons.Update()
	s.firing.Update(delta)
	s.dryFireRemaining = max(0, s.dryFireRemaining-delta)
	if position, aiming := s.aimPosition(); aiming && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		kind := s.weapons.Selected()
		if s.ammo.Remaining(kind) == 0 {
			// Fresh presses always click. Holding waits for the last real shot's
			// reload and then repeats at a comfortable rate instead of each tick.
			pressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
			if pressed || (s.dryFireRemaining == 0 && s.firing.ReloadRemaining(kind) == 0) {
				s.sounds.PlayDryFire()
				s.dryFireRemaining = dryFireRepeatInterval
			}
		} else if s.firing.TryFire(kind, &s.ammo) {
			s.sounds.PlayShot(kind)
			s.shootAt(position, kind)
			s.recoil.trigger(kind)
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
	s.updateSupplies(delta)
	s.updateBurnVoices()
	return noAction
}

func (s *playScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	// Render the world separately so recoil can move it beneath the fixed UI.
	field := s.fieldScene.SubImage(playFieldBounds()).(*ebiten.Image)
	field.Clear()
	s.arena.Draw(field)
	s.blood.Draw(field, s.preferences.RedBlood)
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
		s.moortuzicks[i].Draw(field)
	}
	for i := range s.supplies {
		s.supplies[i].Draw(field, theme)
	}
	s.drawFlames(field)

	// The completed run settles immediately, including behind the record dialog.
	s.fieldOffset = image.Point{}
	if s.health > 0 {
		s.fieldOffset = s.recoil.offset()
	}
	s.scene.Clear()
	visibleField := s.scene.SubImage(playFieldBounds()).(*ebiten.Image)
	if s.fieldOffset != (image.Point{}) {
		// Fill the narrow exposed edges with scenery rather than empty borders.
		drawArenaBackground(visibleField)
	}
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(float64(field.Bounds().Min.X+s.fieldOffset.X), float64(field.Bounds().Min.Y+s.fieldOffset.Y))
	visibleField.DrawImage(field, options)
	if position, visible := s.cursorAimPosition(); visible {
		ui.DrawCrosshair(visibleField, position)
	}
	// Apply the defeat palette to the combined world, HUD and weapon bar.
	theme.DrawPlayHeader(s.scene, Title, float64(s.health)*100/float64(maxPlayerHealth), s.survivalTime, s.score)
	s.weapons.Draw(s.scene, theme, &s.ammo, &s.firing)
	if s.health > 0 {
		dst.DrawImage(s.scene, nil)
		return
	}
	colorm.DrawImage(dst, s.scene, defeatColors(s.defeatElapsed/defeatTransitionDuration.Seconds()), nil)
	theme.DrawDefeat(dst, playFieldBounds(), s.survivalTime, s.score, s.defeatPromptVisible())
}

func playFieldBounds() image.Rectangle {
	return image.Rect(0, ui.PlayHeaderHeight, Width, arenaHeight)
}

func (s *playScreen) spawnWalker() moortuzick {
	walker := s.arena.spawnMoortuzick(s.survivalTime)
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
	position, visible := s.cursorAimPosition()
	return position.Sub(s.fieldOffset), visible
}

func (s *playScreen) cursorAimPosition() (image.Point, bool) {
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
