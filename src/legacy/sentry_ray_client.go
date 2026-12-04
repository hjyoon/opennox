//go:build !server

package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func DrawSentryRays_4C5060(vp *noxrender.Viewport) { drawSentryRays4C5060(vp) }

func AddSentryRay4C5020(from, to image.Point) {
	addSentryRayNative4C5020([4]uint16{uint16(from.X), uint16(from.Y), uint16(to.X), uint16(to.Y)})
}

func SentryRayCount4C5020() int { return sentryRayCount4C5020() }

func SentryRayAt4C5020(index int) (image.Point, image.Point, bool) {
	index = int(int32(index))
	if index < 0 || index >= sentryRayCount4C5020() {
		return image.Point{}, image.Point{}, false
	}
	ray := sentryRaySlot4C5020(index)
	return image.Pt(int(ray[0]), int(ray[1])), image.Pt(int(ray[2]), int(ray[3])), true
}

func ClearSentryRays4C5050() { legacyAddressableWords.sentryRayCount_7170DC = 0 }

func clientSentryRayScreenPosition4C5060(vp *noxrender.Viewport, from, to image.Point) (image.Point, image.Point) {
	return sentryRayScreenPosition4C5060(vp, [4]uint16{uint16(from.X), uint16(from.Y), uint16(to.X), uint16(to.Y)})
}
