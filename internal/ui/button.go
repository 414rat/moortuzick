// Package ui contains reusable menu controls and their visual style.
package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type button struct {
	label  string
	bounds image.Rectangle
}

// ButtonGroup supports pointer input and keyboard focus for a vertical menu.
type ButtonGroup struct {
	buttons       []button
	selected      int
	hovered       int
	pressed       int
	released      int
	pressCursor   image.Point
	cursor        image.Point
	cursorTracked bool
}

func NewButtonGroup(x, y, width, height, gap int, labels ...string) *ButtonGroup {
	g := &ButtonGroup{hovered: -1, pressed: -1, released: -1}
	for i, label := range labels {
		top := y + i*(height+gap)
		g.buttons = append(g.buttons, button{
			label:  label,
			bounds: image.Rect(x, top, x+width, top+height),
		})
	}
	return g
}

// Update returns the activated button index, or -1 if nothing was activated.
// A mouse click activates only when it starts and ends on the same button.
func (g *ButtonGroup) Update() int {
	return g.update(true)
}

// UpdateMouse leaves keyboard input to a form's text field and shortcuts.
func (g *ButtonGroup) UpdateMouse() int {
	activated := g.update(false)
	g.selected = -1
	return activated
}

func (g *ButtonGroup) update(keyboard bool) int {
	g.released = -1
	if len(g.buttons) == 0 {
		return -1
	}
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	g.hovered = -1
	for i, b := range g.buttons {
		if cursor.In(b.bounds) {
			g.hovered = i
			break
		}
	}
	// A stationary pointer must not steal focus from keyboard navigation.
	if (!g.cursorTracked || cursor != g.cursor) && g.hovered >= 0 {
		g.selected = g.hovered
	}
	g.cursor, g.cursorTracked = cursor, true
	if g.hovered >= 0 {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}

	if keyboard {
		shift := ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)
		tab := inpututil.IsKeyJustPressed(ebiten.KeyTab)
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) || (tab && shift) {
			g.selected = (g.selected + len(g.buttons) - 1) % len(g.buttons)
		} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) || tab {
			g.selected = (g.selected + 1) % len(g.buttons)
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.pressed = g.hovered
		g.pressCursor = cursor
		if g.hovered >= 0 {
			g.selected = g.hovered
		}
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		pressed := g.pressed
		g.released = pressed
		g.pressed = -1
		if pressed >= 0 && pressed == g.hovered {
			return pressed
		}
	}
	if keyboard && (inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)) {
		return g.selected
	}
	return -1
}

func (g *ButtonGroup) SetLabel(index int, label string) {
	g.buttons[index].label = label
}

func (g *ButtonGroup) Draw(dst *ebiten.Image, theme *Theme) {
	for i, b := range g.buttons {
		pressed := g.pressed == i && g.hovered == i && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		theme.drawButton(dst, b, i == g.selected, i == g.hovered, pressed)
	}
}
