package ui

import (
	"image"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"moortuzick/internal/weapon"
)

// WeaponBar keeps the equipped weapon separate from pointer hover.
type WeaponBar struct {
	bounds   image.Rectangle
	slots    [weapon.Count]image.Rectangle
	icons    [weapon.Count][2]*ebiten.Image
	selected weapon.Kind
	hovered  int
	pressed  int
}

func NewWeaponBar(bounds image.Rectangle) *WeaponBar {
	const size, gap = 100, 12
	totalWidth := int(weapon.Count)*size + (int(weapon.Count)-1)*gap
	left := bounds.Min.X + (bounds.Dx()-totalWidth)/2
	top := bounds.Min.Y + (bounds.Dy()-size)/2
	bar := &WeaponBar{bounds: bounds, hovered: -1, pressed: -1}
	for i := range bar.slots {
		x := left + i*(size+gap)
		bar.slots[i] = image.Rect(x, top, x+size, top+size)
		// The vector silhouettes are rendered once and reused every frame.
		bar.icons[i][0] = newWeaponIcon(weapon.Kind(i), foreground, accent)
		bar.icons[i][1] = newWeaponIcon(weapon.Kind(i), background, color.NRGBA{R: 106, G: 79, B: 39, A: 255})
	}
	return bar
}

func (bar *WeaponBar) Selected() weapon.Kind {
	return bar.selected
}

func (bar *WeaponBar) Update() {
	keys := [...][2]ebiten.Key{
		{ebiten.KeyDigit1, ebiten.KeyNumpad1},
		{ebiten.KeyDigit2, ebiten.KeyNumpad2},
		{ebiten.KeyDigit3, ebiten.KeyNumpad3},
		{ebiten.KeyDigit4, ebiten.KeyNumpad4},
	}
	for i, pair := range keys {
		if inpututil.IsKeyJustPressed(pair[0]) || inpututil.IsKeyJustPressed(pair[1]) {
			bar.selected = weapon.Kind(i)
		}
	}
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	bar.hovered = -1
	for i, bounds := range bar.slots {
		if cursor.In(bounds) {
			bar.hovered = i
			break
		}
	}
	if bar.hovered >= 0 {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		bar.pressed = bar.hovered
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		if bar.pressed >= 0 && bar.pressed == bar.hovered {
			bar.selected = weapon.Kind(bar.pressed)
		}
		bar.pressed = -1
	}
}

func (bar *WeaponBar) Draw(dst *ebiten.Image, theme *Theme, ammo *weapon.AmmoStock, firing *weapon.FiringState) {
	b := bar.bounds
	vector.FillRect(dst, float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()), background, false)
	vector.FillRect(dst, float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), 2, accent, false)
	vector.FillRect(dst, float32(b.Min.X), float32(b.Min.Y+2), float32(b.Dx()), 5, color.NRGBA{A: 65}, false)

	drawText(dst, "ОРУЖИЕ", theme.hotkey, float64(b.Min.X+24), float64(b.Min.Y+32), muted)
	drawText(dst, bar.Selected().String(), theme.button, float64(b.Min.X+24), float64(b.Min.Y+56), foreground)
	drawText(dst, "Боезапас: "+strconv.Itoa(ammo.Remaining(bar.Selected()))+" / "+strconv.Itoa(bar.Selected().MaxAmmo()), theme.small, float64(b.Min.X+24), float64(b.Min.Y+96), accent)
	drawText(dst, "1–4", theme.hud, float64(b.Max.X-216), float64(b.Min.Y+32), foreground)
	drawText(dst, "сменить оружие", theme.small, float64(b.Max.X-216), float64(b.Min.Y+61), muted)
	drawText(dst, "или щёлкните мышью", theme.small, float64(b.Max.X-216), float64(b.Min.Y+83), muted)
	drawText(dst, "ЛКМ — стрелять", theme.small, float64(b.Max.X-216), float64(b.Min.Y+111), accent)

	for i, bounds := range bar.slots {
		kind := weapon.Kind(i)
		bar.drawSlot(dst, theme, i, bounds, ammo.Remaining(kind), firing.ReloadRemaining(kind), firing.ReloadProgress(kind))
	}
}

func (bar *WeaponBar) drawSlot(dst *ebiten.Image, theme *Theme, index int, bounds image.Rectangle, ammo int, reloadRemaining, reloadProgress float64) {
	kind := weapon.Kind(index)
	animateReload := kind.Settings().AnimateReload
	selected := kind == bar.selected
	fill, outline, label := panel, border, foreground
	iconVariant := 0
	if index == bar.hovered {
		outline = accent
	}
	if selected {
		fill, outline, label = accent, accent, background
		iconVariant = 1
	}
	if bar.pressed == index && bar.hovered == index && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		fill = border
		if selected {
			fill = accentDown
		}
	}
	x, y, size := float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Dx())
	vector.FillRect(dst, x, y+4, size, size, color.NRGBA{A: 80}, false)
	vector.FillRect(dst, x, y, size, size, outline, false)
	vector.FillRect(dst, x+2, y+2, size-4, size-4, fill, false)
	vector.FillRect(dst, x+8, y+8, 19, 19, background, false)
	centerText(dst, strconv.Itoa(index+1), theme.hotkey, float64(x+17.5), float64(y+17.5), accent)
	count := "×" + strconv.Itoa(ammo) + "/" + strconv.Itoa(kind.MaxAmmo())
	countWidth, _ := text.Measure(count, theme.hotkey, 0)
	drawText(dst, count, theme.hotkey, float64(bounds.Max.X-8)-countWidth, float64(bounds.Min.Y+10), label)
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(float64(bounds.Min.X+10), float64(bounds.Min.Y+29))
	if ammo == 0 {
		options.ColorScale.ScaleAlpha(0.25)
	} else if animateReload && reloadRemaining > 0 {
		options.ColorScale.ScaleAlpha(float32(0.25 + 0.75*reloadProgress))
	}
	dst.DrawImage(bar.icons[index][iconVariant], options)
	centerText(dst, kind.String(), theme.slot, float64(bounds.Min.X+50), float64(bounds.Min.Y+83), label)
	drawWeaponReadiness(dst, theme, bounds, ammo, reloadRemaining, reloadProgress, animateReload)
}

func drawWeaponReadiness(dst *ebiten.Image, theme *Theme, bounds image.Rectangle, ammo int, remaining, progress float64, animateReload bool) {
	ink := color.NRGBA{R: 76, G: 210, B: 102, A: 255}
	if ammo == 0 {
		ink = color.NRGBA{R: 232, G: 65, B: 56, A: 255}
		progress = 0
	} else if animateReload && remaining > 0 {
		ink = accent
	}
	x, y := float32(bounds.Min.X), float32(bounds.Min.Y)
	if animateReload {
		const inset, trackHeight = float32(8), float32(3)
		trackWidth := float32(bounds.Dx()) - 2*inset
		vector.FillRect(dst, x+inset, y+93, trackWidth, trackHeight, background, false)
		if progress > 0 {
			vector.FillRect(dst, x+inset, y+93, trackWidth*float32(progress), trackHeight, ink, false)
		}
	}
	if ammo == 0 {
		vector.FillRect(dst, x+19, y+39, 62, 20, background, false)
		centerText(dst, "ПУСТО", theme.hotkey, float64(x+50), float64(y+49), ink)
	}
}
