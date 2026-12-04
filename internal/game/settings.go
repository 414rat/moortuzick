package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"moortuzick/internal/ui"
)

type settingsScreen struct {
	buttons *ui.ButtonGroup
}

func newSettings() *settingsScreen {
	return &settingsScreen{
		buttons: ui.NewButtonGroup((Width-360)/2, 268, 360, 62, 16, "", "Назад"),
	}
}

func (s *settingsScreen) Update() action {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return showMenu
	}
	switch s.buttons.Update() {
	case 0:
		return toggleFullscreen
	case 1:
		return showMenu
	default:
		return noAction
	}
}

func (s *settingsScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	mode := "выкл."
	if ebiten.IsFullscreen() {
		mode = "вкл."
	}
	s.buttons.SetLabel(0, "Полный экран: "+mode)
	theme.DrawHeader(dst, "Настройки", "ЭКРАН")
	s.buttons.Draw(dst, theme)
	theme.DrawHint(dst, "F11 — полный экран   •   Esc — главное меню")
}
