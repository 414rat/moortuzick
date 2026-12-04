// Package game manages the game loop and screen transitions.
package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"murtazik/internal/assets"
	"murtazik/internal/sound"
	"murtazik/internal/ui"
)

// The logical resolution stays fixed; Ebitengine scales it to fit the window.
const (
	Title  = "Moortuzick resurrected"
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
	toggleFullscreen
	quitGame
)

type screen interface {
	Update() action
	Draw(*ebiten.Image, *ui.Theme)
}

// Game implements ebiten.Game and owns the currently active screen.
type Game struct {
	screen screen
	play   *playScreen
	theme  *ui.Theme
	sounds *sound.Effects
}

var _ ebiten.Game = (*Game)(nil)

func New() (*Game, error) {
	fonts, err := assets.LoadFonts()
	if err != nil {
		return nil, err
	}
	return &Game{screen: newMenu(false), theme: ui.NewTheme(fonts), sounds: sound.NewEffects()}, nil
}

func (g *Game) canResume() bool {
	return g.play != nil && g.play.health > 0
}

func (g *Game) Update() error {
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	switch g.screen.Update() {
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
	case toggleFullscreen:
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	case quitGame:
		return ebiten.Termination
	}
	g.updateCursor()
	return nil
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
