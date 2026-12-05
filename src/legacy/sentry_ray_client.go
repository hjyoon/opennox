//go:build !server

package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func DrawSentryRays_4C5060(vp *noxrender.Viewport) { drawSentryRays4C5060(vp) }

func AddSentryRay4C5020(rayStart, rayEnd image.Point) {
	enqueueSentryRay_4C5020(sentryRayFromWorldPoints(rayStart, rayEnd))
}

func SentryRayCount4C5020() int { return sentryRayCount4C5020() }

func SentryRayAt4C5020(index int) (image.Point, image.Point, bool) {
	index = int(int32(index))
	if index < 0 || index >= sentryRayCount4C5020() {
		return image.Point{}, image.Point{}, false
	}
	ray := sentryRaySlot_4C5020(index)
	return image.Pt(int(ray.startWorldX), int(ray.startWorldY)), image.Pt(int(ray.endWorldX), int(ray.endWorldY)), true
}

// ClearSentryRays4C5050 clears the per-frame queue. GAME.EXE PE32 file offset 0x0C5050.
func ClearSentryRays4C5050() { legacyAddressableWords.sentryRayCount_7170DC = 0 }

func clientSentryRayScreenPosition4C5060(vp *noxrender.Viewport, rayStart, rayEnd image.Point) (image.Point, image.Point) {
	return sentryRayScreenPosition4C5060(vp, sentryRayFromWorldPoints(rayStart, rayEnd))
}
