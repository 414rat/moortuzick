package game

import (
	"image"
	"math"
	"math/rand/v2"
)

// Four samples per logical pixel keep thin limbs and partial edges responsive.
const splashSamplesPerAxis = 2

type splashSample struct {
	point  bodyPoint
	weight float64
	hit    bool
}

type shotSplash struct {
	center      bodyPoint
	radius      float64
	samples     []splashSample
	totalWeight float64
	hitWeight   float64
}

func newShotSplash(position image.Point, radius float64) shotSplash {
	splash := shotSplash{
		center: bodyPoint{x: float64(position.X), y: float64(position.Y)},
		radius: radius,
	}
	if radius <= 0 {
		return splash
	}
	minX, maxX := int(math.Floor(splash.center.x-radius)), int(math.Ceil(splash.center.x+radius))
	minY, maxY := int(math.Floor(splash.center.y-radius)), int(math.Ceil(splash.center.y+radius))
	splash.samples = make([]splashSample, 0, (maxX-minX)*(maxY-minY)*splashSamplesPerAxis*splashSamplesPerAxis)
	radiusSquared := radius * radius
	field := playFieldBounds()
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			for sy := 0; sy < splashSamplesPerAxis; sy++ {
				for sx := 0; sx < splashSamplesPerAxis; sx++ {
					point := bodyPoint{
						x: float64(x) + (float64(sx)+0.5)/splashSamplesPerAxis,
						y: float64(y) + (float64(sy)+0.5)/splashSamplesPerAxis,
					}
					dx, dy := point.x-splash.center.x, point.y-splash.center.y
					weight := 1 - (dx*dx+dy*dy)/radiusSquared
					if weight <= 0 {
						continue
					}
					// Normalize against the whole circle, even at a clipped field edge.
					splash.totalWeight += weight
					if image.Pt(x, y).In(field) {
						splash.samples = append(splash.samples, splashSample{point: point, weight: weight})
					}
				}
			}
		}
	}
	return splash
}

func (splash *shotSplash) damageTo(walker *moortuzick, maximum int) damageHit {
	if walker.health <= 0 || maximum <= 0 || splash.totalWeight <= 0 {
		return damageHit{}
	}
	// Transform the current pose once and discard parts outside the splash.
	var regions []hitRegion
	walker.visitBody(walker.pose(), func(part bodyPart) {
		region := walker.bodyPartRegion(part)
		reach := region.radius + splash.radius
		if region.distanceSquared(splash.center) <= reach*reach {
			regions = append(regions, region)
		}
	})
	if len(regions) == 0 {
		return damageHit{}
	}
	coveredWeight := 0.0
	var sectionWeights [bodySectionCount]float64
	var sectionPoints [bodySectionCount]bodyPoint
	for i := range splash.samples {
		sample := &splash.samples[i]
		for j := len(regions) - 1; j >= 0; j-- {
			region := regions[j]
			if region.contains(sample.point) {
				// Overlapping parts of one figure cannot count the same sample twice.
				coveredWeight += sample.weight
				sectionWeights[region.section] += sample.weight
				sectionPoints[region.section].x += sample.point.x * sample.weight
				sectionPoints[region.section].y += sample.point.y * sample.weight
				// The particle split uses the union of hits across all figures.
				if !sample.hit {
					sample.hit = true
					splash.hitWeight += sample.weight
				}
				break
			}
		}
	}
	if coveredWeight <= 0 {
		return damageHit{}
	}
	section := bodyTorso
	for i, weight := range sectionWeights {
		if weight > sectionWeights[section] {
			section = bodySection(i)
		}
	}
	point := sectionPoints[section]
	point.x /= sectionWeights[section]
	point.y /= sectionWeights[section]
	damage := int(math.Round(float64(maximum) * coveredWeight / splash.totalWeight))
	return damageHit{damage: min(maximum, max(1, damage)), position: point, section: section}
}

func (splash *shotSplash) hitFraction() float64 {
	if splash.totalWeight <= 0 {
		return 0
	}
	return max(0, min(splash.hitWeight/splash.totalWeight, 1))
}

// Pick an actual hit or miss location, with the same weights as shot damage.
func (splash *shotSplash) particleOrigin(blood bool) bodyPoint {
	weight := 0.0
	for _, sample := range splash.samples {
		if sample.hit == blood {
			weight += sample.weight
		}
	}
	if weight <= 0 {
		return splash.center
	}
	remaining := rand.Float64() * weight
	last := splash.center
	for _, sample := range splash.samples {
		if sample.hit == blood {
			last = sample.point
			remaining -= sample.weight
			if remaining <= 0 {
				return sample.point
			}
		}
	}
	return last
}
