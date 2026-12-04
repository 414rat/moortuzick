package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"moortuzick/internal/ui"
)

type settingsScreen struct {
	buttons     *ui.ButtonGroup
	preferences *preferences
	saveFailed  bool
}

func newSettings(options *preferences) *settingsScreen {
	return &settingsScreen{
		buttons:     ui.NewButtonGroup((Width-600)/2, 198, 600, 36, 8, "", "", "", "", "", "Назад"),
		preferences: options,
	}
}

func (s *settingsScreen) Update() action {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return showMenu
	}
	activated := s.buttons.Update()
	effectsVolume := s.buttons.VolumeValue(2, s.preferences.EffectsVolume)
	musicVolume := s.buttons.VolumeValue(3, s.preferences.MusicVolume)
	if effectsVolume != s.preferences.EffectsVolume || musicVolume != s.preferences.MusicVolume {
		s.preferences.EffectsVolume = effectsVolume
		s.preferences.MusicVolume = musicVolume
		return audioVolumesChanged
	}
	switch activated {
	case 0:
		return toggleFullscreen
	case 1:
		return toggleSound
	case 4:
		return toggleRedBlood
	case 5:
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
	soundMode := "выкл."
	if s.preferences.SoundEnabled {
		soundMode = "вкл."
	}
	s.buttons.SetLabel(1, "Звук: "+soundMode)
	bloodMode := "нет"
	if s.preferences.RedBlood {
		bloodMode = "да"
	}
	s.buttons.SetLabel(4, "Красная кровь: "+bloodMode)
	theme.DrawSettingsHeader(dst)
	s.buttons.Draw(dst, theme)
	s.buttons.DrawVolume(dst, theme, 2, "Громкость эффектов", s.preferences.EffectsVolume)
	s.buttons.DrawVolume(dst, theme, 3, "Громкость музыки", s.preferences.MusicVolume)
	hint := "← / → — громкость   •   Home — выкл.   •   End — 100%   •   Esc — назад"
	if s.saveFailed {
		hint = "Не удалось сохранить настройки. Изменения действуют до выхода."
	}
	theme.DrawHint(dst, hint)
}
