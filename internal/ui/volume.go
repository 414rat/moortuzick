package ui

import (
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func volumeTrack(row image.Rectangle) image.Rectangle {
	y := (row.Min.Y + row.Max.Y) / 2
	return image.Rect(row.Min.X+240, y-2, row.Max.X-96, y+2)
}

// VolumeValue adds slider input to a button row after ButtonGroup.Update.
// A drag must start on the track; focusing the label leaves its value alone.
func (g *ButtonGroup) VolumeValue(index, current int) int {
	current = max(0, min(100, current))
	row := g.buttons[index].bounds
	track := volumeTrack(row)
	hit := image.Rect(track.Min.X-8, row.Min.Y, track.Max.X+8, row.Max.Y)
	dragging := g.pressed == index && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if (dragging || g.released == index) && g.pressCursor.In(hit) {
		g.selected = index
		value := math.Round(100 * float64(g.cursor.X-track.Min.X) / float64(track.Dx()))
		return max(0, min(100, int(value)))
	}
	if g.selected != index || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return current
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		return 0
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		return 100
	case volumeKeyRepeated(ebiten.KeyArrowLeft):
		return max(0, current-5)
	case volumeKeyRepeated(ebiten.KeyArrowRight):
		return min(100, current+5)
	default:
		return current
	}
}

func volumeKeyRepeated(key ebiten.Key) bool {
	duration := inpututil.KeyPressDuration(key)
	delay, repeat := max(1, ebiten.TPS()*3/10), max(1, ebiten.TPS()/15)
	return duration == 1 || (duration >= delay && (duration-delay)%repeat == 0)
}

// DrawVolume fills the contents of a button row whose label is empty.
func (g *ButtonGroup) DrawVolume(dst *ebiten.Image, theme *Theme, index int, label string, percent int) {
	row := g.buttons[index].bounds
	track := volumeTrack(row)
	ink, fill, empty := foreground, accent, border
	if g.selected == index || (g.pressed == index && g.hovered == index) {
		ink, fill, empty = background, background, accentDown
	}
	y := float32(row.Min.Y+row.Max.Y) / 2
	x := float32(track.Min.X)
	width := float32(track.Dx())
	value := float32(max(0, min(100, percent))) / 100
	centerText(dst, label, theme.caption, float64(row.Min.X+track.Min.X)/2, float64(y), ink)
	vector.FillRect(dst, x, y-2, width, 4, empty, true)
	if value > 0 {
		vector.FillRect(dst, x, y-2, width*value, 4, fill, true)
	}
	vector.FillCircle(dst, x+width*value, y, 7, ink, true)
	valueLabel := strconv.Itoa(percent) + "%"
	if percent == 0 {
		valueLabel = "выкл."
	}
	centerText(dst, valueLabel, theme.hud, float64(row.Max.X-44), float64(y), ink)
}

func (t *Theme) DrawSettingsHeader(dst *ebiten.Image) {
	x := float64(dst.Bounds().Dx()) / 2
	centerText(dst, "Настройки", t.title, x, 88, foreground)
	centerText(dst, "ИЗОБРАЖЕНИЕ И ЗВУК", t.caption, x, 137, muted)
	vector.FillRect(dst, float32(x)-24, 169, 48, 3, accent, false)
}
