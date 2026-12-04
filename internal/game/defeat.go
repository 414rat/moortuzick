package game

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2/colorm"
)

const (
	maxPlayerHealth          = 1000
	defeatTransitionDuration = 2 * time.Second
	defeatResultHoldDuration = time.Second
)

func (s *playScreen) takeEscapeDamage(damage int) {
	s.health = max(0, s.health-damage)
}

func (s *playScreen) updateDefeat(delta float64) {
	presentationDuration := max(0, defeatTransitionDuration.Seconds()) + max(0, defeatResultHoldDuration.Seconds())
	s.defeatElapsed = min(presentationDuration, s.defeatElapsed+max(0, delta))
	if defeatTransitionDuration <= 0 {
		s.defeatProgress = 1
		return
	}
	s.defeatProgress = min(1, s.defeatElapsed/defeatTransitionDuration.Seconds())
}

// Let the defeat animation and final result be seen before any record dialog.
func (s *playScreen) defeatPresentationFinished() bool {
	duration := max(0, defeatTransitionDuration.Seconds()) + max(0, defeatResultHoldDuration.Seconds())
	return s.defeatProgress >= 1 && s.defeatElapsed+1e-9 >= duration
}

// Blend the original palette into red-only luminance. At the end, every
// object's green and blue channels are zero, while its shading stays visible.
func defeatColors(progress float64) colorm.ColorM {
	progress = max(0, min(progress, 1))
	blend := progress * progress * (3 - 2*progress)
	redLuminance := [...]float64{0.2126 * 1.6, 0.7152 * 1.6, 0.0722 * 1.6}
	var matrix colorm.ColorM
	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			original, target := 0.0, 0.0
			if row == column {
				original = 1
			}
			if row == 0 {
				target = redLuminance[column]
			}
			matrix.SetElement(row, column, original+(target-original)*blend)
		}
	}
	return matrix
}
