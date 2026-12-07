// Package game manages the game loop and screen transitions.
package game

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"moortuzick/internal/assets"
	"moortuzick/internal/platform"
	"moortuzick/internal/records"
	"moortuzick/internal/sound"
	"moortuzick/internal/ui"
)

// The logical resolution stays fixed; Ebitengine scales it to fit the window.
const (
	Title  = "Moortuzick: Resurrection"
	Width  = 960
	Height = 540
)

type action uint8

const (
	noAction action = iota
	showMenu
	startGame
	resumeGame
	showSettings
	showRecords
	continueAfterDefeat
	recordSaved
	toggleFullscreen
	toggleSound
	toggleRedBlood
	audioVolumesChanged
	quitGame
)

type screen interface {
	Update() action
	Draw(*ebiten.Image, *ui.Theme)
}

// Game implements ebiten.Game and owns the currently active screen.
type Game struct {
	screen           screen
	play             *playScreen
	theme            *ui.Theme
	sounds           *sound.Effects
	records          *records.Store
	preferences      preferences
	preferencesDirty bool
}

var _ ebiten.Game = (*Game)(nil)

func New() (*Game, error) {
	fonts, err := assets.LoadFonts()
	if err != nil {
		return nil, err
	}
	store := records.Open()
	if err := store.Problem(); err != nil {
		log.Printf("load records: %v", err)
	}
	options, err := loadPreferences()
	if err != nil {
		log.Printf("load preferences: %v", err)
	}
	sounds := sound.NewEffects()
	sounds.SetVolumes(float64(options.EffectsVolume)/100, float64(options.MusicVolume)/100)
	sounds.SetEnabled(options.SoundEnabled)
	return &Game{
		screen: newMenu(false), theme: ui.NewTheme(fonts), sounds: sounds,
		records: store, preferences: options,
	}, nil
}

func (g *Game) canResume() bool {
	return g.play != nil && g.play.health > 0
}

func (g *Game) Update() error {
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	if !platform.Browser && inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	switch g.screen.Update() {
	case showMenu:
		g.screen = newMenu(g.canResume())
	case startGame:
		g.play = newPlay(g.sounds, &g.preferences)
		g.screen = g.play
	case resumeGame:
		if g.canResume() {
			g.screen = g.play
		}
	case showSettings:
		g.screen = newSettings(&g.preferences)
	case showRecords:
		g.screen = newRecords(g.records, 0)
	case continueAfterDefeat:
		if play, ok := g.screen.(*playScreen); ok {
			entry := records.Entry{Score: play.score, SurvivalSeconds: uint64(max(0, play.survivalTime) + 1e-6), PlayedAt: time.Now().UTC()}
			rank := 0
			if err := g.records.Reload(); err == nil {
				rank = g.records.Rank(entry)
			}
			if rank <= records.Limit {
				g.screen = newRecordEntry(play, g.records, entry, rank)
			} else {
				g.screen = newMenu(false)
			}
		}
	case recordSaved:
		if entry, ok := g.screen.(*recordEntryScreen); ok {
			g.screen = newRecords(g.records, entry.savedRank)
		}
	case toggleFullscreen:
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	case toggleSound:
		g.preferences.SoundEnabled = !g.preferences.SoundEnabled
		g.sounds.SetEnabled(g.preferences.SoundEnabled)
		g.savePreferences()
	case toggleRedBlood:
		g.preferences.RedBlood = !g.preferences.RedBlood
		g.savePreferences()
	case audioVolumesChanged:
		g.sounds.SetVolumes(float64(g.preferences.EffectsVolume)/100, float64(g.preferences.MusicVolume)/100)
		g.preferencesDirty = true
	case quitGame:
		if g.preferencesDirty {
			g.savePreferences()
		}
		g.sounds.SetEnabled(false)
		return ebiten.Termination
	}
	// Preview dragging immediately; write once on release or when leaving settings.
	if _, settingsOpen := g.screen.(*settingsScreen); g.preferencesDirty &&
		(!settingsOpen || !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)) {
		g.savePreferences()
	}
	g.sounds.UpdateMusic(ebiten.IsFocused(), 1/float64(ebiten.TPS()))
	g.updateFireSounds()
	g.updateCursor()
	return nil
}

func (g *Game) savePreferences() {
	err := g.preferences.save()
	g.preferencesDirty = false
	if err != nil {
		log.Printf("save preferences: %v", err)
	}
	if settings, ok := g.screen.(*settingsScreen); ok {
		settings.saveFailed = err != nil
	}
}

func (g *Game) updateFireSounds() {
	play, active := g.screen.(*playScreen)
	if !active || play.health == 0 || !ebiten.IsFocused() {
		g.sounds.PauseFireSounds()
		return
	}
	g.sounds.UpdateFireSounds(play.flamethrowerFiring(), len(play.flames) > 0, 1/float64(ebiten.TPS()))
}

func (g *Game) updateCursor() {
	mode := ebiten.CursorModeVisible
	if play, ok := g.screen.(*playScreen); ok {
		if _, aiming := play.aimPosition(); aiming {
			mode = ebiten.CursorModeHidden
		}
	}
	if ebiten.CursorMode() != mode {
		ebiten.SetCursorMode(mode)
	}
}

func (g *Game) Draw(dst *ebiten.Image) {
	g.theme.DrawBackground(dst)
	g.screen.Draw(dst, g.theme)
	platform.FrameReady()
}

func (g *Game) Layout(_, _ int) (int, int) {
	return Width, Height
}
