package game

import (
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	maxPlayerHealth            = 1000
	defeatTransitionDuration   = 2 * time.Second
	defeatResultHoldDuration   = time.Second
	defeatPresentationDuration = defeatTransitionDuration + defeatResultHoldDuration
	defeatPromptBlinkInterval  = 600 * time.Millisecond
)

func (s *playScreen) takeEscapeDamage(damage int) {
	s.health = max(0, s.health-damage)
}

func (s *playScreen) updateDefeat(delta float64) action {
	// Accept a fresh press once the result has reached the continue prompt.
	if s.waitingForDefeatInput() && ebiten.IsFocused() && defeatContinuePressed() {
		s.defeatContinued = true
		return continueAfterDefeat
	}
	s.defeatElapsed += max(0, delta)
	return noAction
}

func (s *playScreen) waitingForDefeatInput() bool {
	return !s.defeatContinued && s.defeatElapsed+1e-9 >= defeatPresentationDuration.Seconds()
}

func (s *playScreen) defeatPromptVisible() bool {
	if !s.waitingForDefeatInput() {
		return false
	}
	waiting := max(0, s.defeatElapsed-defeatPresentationDuration.Seconds())
	interval := defeatPromptBlinkInterval.Seconds()
	return math.Mod(waiting, 2*interval) < interval
}

func defeatContinuePressed() bool {
	if len(inpututil.AppendJustPressedKeys(nil)) > 0 {
		return true
	}
	for button := ebiten.MouseButton0; button <= ebiten.MouseButton4; button++ {
		if inpututil.IsMouseButtonJustPressed(button) {
			return true
		}
	}
	return false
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
