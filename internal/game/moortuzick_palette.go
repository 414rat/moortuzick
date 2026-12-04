package game

import (
	"image/color"
	"math"
	"math/rand/v2"
)

const (
	brutePinkTintMinRGB    = 0xF2BDB6
	brutePinkTintMaxRGB    = 0xF8CBC5
	runnerBlueTintRGB      = 0x4C8DDD
	runnerBlueGreenTintRGB = 0x45A5C7

	specialJointLighten = 0.30
	specialFaceShade    = 0.20
)

// Skin is sampled once per spawn. Special types vary continuously between
// their palette endpoints; ordinary moortuzicks retain their original colors.
func randomMoortuzickTint(kind moortuzickKind) color.NRGBA {
	switch kind {
	case bruteMoortuzick:
		return blendMoortuzickColor(tintFromRGB(brutePinkTintMinRGB), tintFromRGB(brutePinkTintMaxRGB), rand.Float64())
	case runnerMoortuzick:
		return blendMoortuzickColor(tintFromRGB(runnerBlueTintRGB), tintFromRGB(runnerBlueGreenTintRGB), rand.Float64())
	}
	palette := [...]color.NRGBA{
		{R: 174, G: 194, B: 139, A: 255},
		{R: 151, G: 181, B: 137, A: 255},
		{R: 190, G: 191, B: 145, A: 255},
	}
	return palette[rand.IntN(len(palette))]
}

func (m *moortuzick) detailColors() (joints, face color.NRGBA) {
	if m.kind == ordinaryMoortuzick {
		return color.NRGBA{R: 219, G: 222, B: 172, A: 255}, color.NRGBA{R: 34, G: 43, B: 35, A: 255}
	}
	return blendMoortuzickColor(m.tint, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, specialJointLighten),
		shadeMoortuzick(m.tint, specialFaceShade)
}

func tintFromRGB(rgb uint32) color.NRGBA {
	return color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
}

func blendMoortuzickColor(from, to color.NRGBA, factor float64) color.NRGBA {
	factor = max(0, min(factor, 1))
	blend := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*factor))
	}
	return color.NRGBA{R: blend(from.R, to.R), G: blend(from.G, to.G), B: blend(from.B, to.B), A: 255}
}
