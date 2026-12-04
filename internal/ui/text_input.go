package ui

import (
	"image"
	"image/color"
	"math"
	"slices"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TextInput edits Unicode names, with selection and horizontal caret scrolling.
type TextInput struct {
	bounds         image.Rectangle
	value, scratch []rune
	cursor, anchor int
	maximum        int
	blink          float64
}

func NewTextInput(bounds image.Rectangle, initial string, maximum int) *TextInput {
	value := []rune(initial)
	value = value[:min(len(value), maximum)]
	return &TextInput{bounds: bounds, value: value, cursor: len(value), maximum: maximum}
}

func (input *TextInput) Value() string { return string(input.value) }

func (input *TextInput) Update() {
	input.blink += 1 / float64(ebiten.TPS())
	x, y := ebiten.CursorPosition()
	if image.Pt(x, y).In(input.bounds) {
		ebiten.SetCursorShape(ebiten.CursorShapeText)
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			input.move(len(input.value), false)
		}
	}
	control := ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight) ||
		ebiten.IsKeyPressed(ebiten.KeyMetaLeft) || ebiten.IsKeyPressed(ebiten.KeyMetaRight)
	shift := ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)
	if control && inpututil.IsKeyJustPressed(ebiten.KeyA) {
		input.anchor, input.cursor, input.blink = 0, len(input.value), 0
		return
	}
	start, end := min(input.cursor, input.anchor), max(input.cursor, input.anchor)
	switch {
	case textEditPressed(ebiten.KeyArrowLeft):
		position := max(0, input.cursor-1)
		if start != end && !shift {
			position = start
		}
		input.move(position, shift)
	case textEditPressed(ebiten.KeyArrowRight):
		position := min(len(input.value), input.cursor+1)
		if start != end && !shift {
			position = end
		}
		input.move(position, shift)
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		input.move(0, shift)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		input.move(len(input.value), shift)
	case textEditPressed(ebiten.KeyBackspace):
		if !input.deleteSelection() && input.cursor > 0 {
			input.value = slices.Delete(input.value, input.cursor-1, input.cursor)
			input.move(input.cursor-1, false)
		}
	case textEditPressed(ebiten.KeyDelete):
		if !input.deleteSelection() && input.cursor < len(input.value) {
			input.value = slices.Delete(input.value, input.cursor, input.cursor+1)
			input.move(input.cursor, false)
		}
	}
	input.scratch = ebiten.AppendInputChars(input.scratch[:0])
	var typed []rune
	for _, char := range input.scratch {
		if unicode.IsPrint(char) {
			typed = append(typed, char)
		}
	}
	if len(typed) == 0 {
		return
	}
	start, end = min(input.cursor, input.anchor), max(input.cursor, input.anchor)
	available := input.maximum - (len(input.value) - (end - start))
	typed = typed[:min(len(typed), available)]
	if len(typed) > 0 {
		input.deleteSelection()
		input.value = slices.Insert(input.value, input.cursor, typed...)
		input.move(input.cursor+len(typed), false)
	}
}

func (input *TextInput) move(position int, extend bool) {
	input.cursor = position
	if !extend {
		input.anchor = position
	}
	input.blink = 0
}

func (input *TextInput) deleteSelection() bool {
	start, end := min(input.cursor, input.anchor), max(input.cursor, input.anchor)
	if start == end {
		return false
	}
	input.value = slices.Delete(input.value, start, end)
	input.move(start, false)
	return true
}

func (input *TextInput) Draw(dst *ebiten.Image, theme *Theme) {
	r := input.bounds
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), accent, false)
	vector.FillRect(dst, float32(r.Min.X+1), float32(r.Min.Y+1), float32(r.Dx()-2), float32(r.Dy()-2), background, false)
	inner := r.Inset(10)
	field := dst.SubImage(inner).(*ebiten.Image)
	prefix, height := text.Measure(string(input.value[:input.cursor]), theme.button, 0)
	_, lineHeight := text.Measure("Имя", theme.button, 0)
	height = max(height, lineHeight)
	shift := max(0, prefix-float64(inner.Dx())+2)
	x, y := float64(inner.Min.X)-shift, float64(inner.Min.Y)+(float64(inner.Dy())-height)/2
	start, end := min(input.cursor, input.anchor), max(input.cursor, input.anchor)
	if start != end {
		left, _ := text.Measure(string(input.value[:start]), theme.button, 0)
		right, _ := text.Measure(string(input.value[:end]), theme.button, 0)
		vector.FillRect(field, float32(x+left), float32(inner.Min.Y), float32(right-left), float32(inner.Dy()), color.NRGBA{R: 239, G: 186, B: 98, A: 70}, false)
	}
	if len(input.value) == 0 {
		drawText(field, "Ваше имя", theme.button, x, y, muted)
	} else {
		drawText(field, string(input.value), theme.button, x, y, foreground)
	}
	if math.Mod(input.blink, 1) < 0.55 {
		vector.StrokeLine(field, float32(x+prefix), float32(inner.Min.Y+2), float32(x+prefix), float32(inner.Max.Y-2), 1.5, foreground, false)
	}
}

func textEditPressed(key ebiten.Key) bool {
	duration := inpututil.KeyPressDuration(key)
	return duration == 1 || duration >= 24 && (duration-24)%3 == 0
}
