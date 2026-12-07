//go:build js && wasm

package platform

import (
	"sync"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
)

const Browser = true

var firstFrame sync.Once

// FrameReady lets the loader wait for graphics, fonts and sounds to initialize.
func FrameReady() {
	firstFrame.Do(func() {
		// Render once before pausing an unfocused iframe, so the loader can
		// become ready without waiting for the user to focus the game.
		ebiten.SetRunnableOnUnfocused(false)
		if ready := js.Global().Get("moortuzickReady"); ready.Type() == js.TypeFunction {
			ready.Invoke()
		}
	})
}
