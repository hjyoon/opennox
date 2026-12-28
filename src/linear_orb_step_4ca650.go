package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
)

// linearOrbStep4CA650 retains the original DWORD arithmetic, approximate
// integer-distance lookup, byte speed, signed division and wrapped dot test.
func linearOrbStep4CA650(dr *client.Drawable) (image.Point, bool) {
	effect := dr.UnionGlowOrb()
	destX, destY := int32(uint16(effect.DestinationXY)), int32(uint16(effect.DestinationXY>>16))
	x, y := int32(dr.WorldPosition.X), int32(dr.WorldPosition.Y)
	dx, dy := destX-x, destY-y
	divisor := int32(blobdata.ApproxDistance32_48C6B0(dx, dy)) + 1
	speed := int32(byte(effect.TravelSpeedWord >> 24))
	nextX, nextY := x+dx*speed/divisor, y+dy*speed/divisor
	dot := (x-destX)*(nextX-destX) + (y-destY)*(nextY-destY)
	return image.Pt(int(nextX), int(nextY)), divisor <= 10 || dot < 0
}
