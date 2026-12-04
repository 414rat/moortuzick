// Package game manages the game loop and screen transitions.
package game

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"moortuzick/internal/assets"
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
	recordSaved
	toggleFullscreen
	quitGame
)

type screen interface {
	Update() action
	Draw(*ebiten.Image, *ui.Theme)
}

// Game implements ebiten.Game and owns the currently active screen.
type Game struct {
	screen  screen
	play    *playScreen
	theme   *ui.Theme
	sounds  *sound.Effects
	records *records.Store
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
	return &Game{screen: newMenu(false), theme: ui.NewTheme(fonts), sounds: sound.NewEffects(), records: store}, nil
}

func (g *Game) canResume() bool {
	return g.play != nil && g.play.health > 0
}

func (g *Game) Update() error {
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	requested := g.screen.Update()
	if play, ok := g.screen.(*playScreen); ok && play.health == 0 && !play.recordHandled {
		play.recordHandled = true
		entry := records.Entry{Score: play.score, SurvivalSeconds: uint64(max(0, play.survivalTime) + 1e-6), PlayedAt: time.Now().UTC()}
		g.records.Reload()
		rank := g.records.Rank(entry)
		if g.records.Problem() != nil {
			rank = 0
		}
		if rank <= records.Limit {
			g.screen = newRecordEntry(play, g.records, entry, rank)
			requested = noAction
		}
	}
	switch requested {
	case showMenu:
		g.screen = newMenu(g.canResume())
	case startGame:
		g.play = newPlay(g.sounds)
		g.screen = g.play
	case resumeGame:
		if g.canResume() {
			g.screen = g.play
		}
	case showSettings:
		g.screen = newSettings()
	case showRecords:
		g.screen = newRecords(g.records, 0)
	case recordSaved:
		if entry, ok := g.screen.(*recordEntryScreen); ok {
			g.screen = newRecords(g.records, entry.savedRank)
		}
	case toggleFullscreen:
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	case quitGame:
		g.sounds.PauseFireSounds()
		return ebiten.Termination
	}
	g.updateFireSounds()
	g.updateCursor()
	return nil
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
}

func (g *Game) Layout(_, _ int) (int, int) {
	return Width, Height
}
