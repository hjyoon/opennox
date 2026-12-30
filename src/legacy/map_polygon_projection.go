package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00427CBD and 00427CBF order the endpoints by signed differences.
func mapSegmentAxisOverlaps(firstStart, firstEnd, secondStart, secondEnd int32) bool {
	if firstEnd-firstStart < 0 {
		firstStart, firstEnd = firstEnd, firstStart
	}
	if secondStart-secondEnd > 0 {
		secondStart, secondEnd = secondEnd, secondStart
	}
	return firstEnd >= secondStart && secondEnd >= firstStart
}

func mapSegmentsIntersect(a, b *[4]int32) bool {
	if !mapSegmentAxisOverlaps(a[0], a[2], b[0], b[2]) ||
		!mapSegmentAxisOverlaps(a[1], a[3], b[1], b[3]) {
		return false
	}

	ax, ay := a[2]-a[0], a[3]-a[1]
	bx, by := b[0]-b[2], b[1]-b[3]
	dx, dy := a[0]-b[0], a[1]-b[1]
	det := bx*ay - ax*by
	first, second := by*dx-bx*dy, ax*dy-ay*dx
	lo, hi := min(0, det), max(0, det)
	return first >= lo && first <= hi && second >= lo && second <= hi
}

func divFloat64TowardZero(a, b float64) float64 {
	value := float64(a / b)
	residual := math.FMA(-value, b, a)
	if residual != 0 && !math.IsNaN(residual) {
		oppositeSign := math.Signbit(residual) != math.Signbit(b)
		if value > 0 && oppositeSign || value < 0 && !oppositeSign {
			return math.Nextafter(value, 0)
		}
	}
	return value
}

func sqrtFloat64TowardZero(a float64) float64 {
	root := math.Sqrt(a)
	if math.FMA(root, root, -a) > 0 {
		return math.Nextafter(root, 0)
	}
	return root
}

func projectMapPointOntoSegment_427DF0(point *[2]int32, segment *[4]int32, radius float32) bool {
	spill := func(a float64) float64 { return float64(storeFloat32TowardZero(a)) }

	x0, y0 := spill(float64(segment[0])), spill(float64(segment[1]))
	dx := spill(addFloat64TowardZero(float64(segment[2]), -x0))
	dyLive := addFloat64TowardZero(float64(segment[3]), -y0)
	dy := spill(dyLive)
	square := addFloat64TowardZero(mulFloat64TowardZero(dyLive, dy), mulFloat64TowardZero(dx, dx))
	length := spill(sqrtFloat64TowardZero(square))
	nx := spill(divFloat64TowardZero(dx, length))
	nyLive := divFloat64TowardZero(dy, length)
	ny := spill(nyLive)

	px := spill(addFloat64TowardZero(float64(point[0]), -x0))
	py := spill(addFloat64TowardZero(float64(point[1]), -y0))
	perp := addFloat64TowardZero(mulFloat64TowardZero(px, -nyLive), mulFloat64TowardZero(py, nx))
	if spill(math.Abs(perp)) > float64(radius) {
		return false
	}
	projection := addFloat64TowardZero(mulFloat64TowardZero(py, ny), mulFloat64TowardZero(px, nx))
	stored := spill(projection)
	if projection > length || !(stored >= 0) {
		return false
	}
	x := storeFloat32TowardZero(addFloat64TowardZero(mulFloat64TowardZero(stored, nx), x0))
	y := storeFloat32TowardZero(addFloat64TowardZero(mulFloat64TowardZero(stored, ny), y0))
	point[0], point[1] = server.X87TruncateSignedDWORD419A70(x), server.X87TruncateSignedDWORD419A70(y)
	return true
}
