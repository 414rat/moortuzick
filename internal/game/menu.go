package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"moortuzick/internal/platform"
	"moortuzick/internal/ui"
	"moortuzick/internal/version"
)

type menuItem struct {
	label  string
	action action
}

type menuScreen struct {
	buttons *ui.ButtonGroup
	items   []menuItem
}

func newMenu(canResume bool) *menuScreen {
	items := []menuItem{
		{label: "Новая игра", action: startGame},
		{label: "Рекорды", action: showRecords},
		{label: "Настройки", action: showSettings},
	}
	if !platform.Browser {
		items = append(items, menuItem{label: "Выход", action: quitGame})
	}
	y, height, gap := 250, 44, 8
	if canResume {
		items = append([]menuItem{{label: "Продолжить", action: resumeGame}}, items...)
		// Five items fit between the header and footer without overlapping them.
		y, height, gap = 244, 38, 7
	}
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.label
	}
	return &menuScreen{
		buttons: ui.NewButtonGroup((Width-320)/2, y, 320, height, gap, labels...),
		items:   items,
	}
}

func (s *menuScreen) Update() action {
	index := s.buttons.Update()
	if index < 0 {
		return noAction
	}
	return s.items[index].action
}

func (s *menuScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	theme.DrawHeader(dst, Title, "ГЛАВНОЕ МЕНЮ")
	s.buttons.Draw(dst, theme)
	theme.DrawHint(dst, "Мышь или ↑ / ↓ — выбор   •   Enter — открыть")
	theme.DrawAppVersion(dst, version.Label())
}
