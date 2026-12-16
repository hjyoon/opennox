package server

import (
	"image"
	"math"
	"math/big"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

func RoundDir(v int) Dir16 { // nox_xxx_math_roundDir, nox_xxx_math_roundDirI16
	return Dir16(uint8(v))
}

// RoundCoord rounds float coordinate in range [0, N) to be used as a map key.
func RoundCoord(v float32) int {
	return mapIndexCoord5175E0(v)
}

func fabs(v float32) float32 {
	vi := math.Float32bits(v)
	vi &= 0x7FFFFFFF
	return math.Float32frombits(vi)
}

// RoundPos is similar to RoundCoord, but accepts a point.
func RoundPos(p types.Pointf) image.Point {
	return image.Pt(RoundCoord(p.X), RoundCoord(p.Y))
}

// X87TruncateSignedDWORD419A70 applies the signed-DWORD FISTP conversion
// under the original game's startup control word.
func X87TruncateSignedDWORD419A70(value float32) int32 {
	return legacycrt.TruncateSignedDWORD(value)
}

const (
	directionHalfBits509ED0  = uint32(0x3f000000)
	directionScaleBits509ED0 = uint32(0x4222f983)
	directionTauBits509ED0   = uint32(0x40c90fdb)
)

// DirFromVec converts a vector to a direction from 0 through 255.
func DirFromVec(p types.Pointf) Dir16 {
	return Dir16(directionFromVector509ED0(p.X, p.Y))
}

// ScriptSpellAimDirection_514F67 spills each coordinate difference as
// binary32 before the direction lookup. GAME.EXE PE32 file offset 0x114F67.
func ScriptSpellAimDirection_514F67(origin, destination types.Pointf) Dir16 {
	dx := legacycrt.Add53TowardZero(float64(destination.X), -float64(origin.X))
	dy := legacycrt.Add53TowardZero(float64(destination.Y), -float64(origin.Y))
	return DirFromVec(types.Ptf(legacycrt.Float32TowardZero(dx), legacycrt.Float32TowardZero(dy)))
}

// directionFromVector509ED0 applies the gameplay rounding mode to the angle
// scale, binary32 spill and signed DWORD conversion in GAME.EXE 00509ED0.
func directionFromVector509ED0(x, y float32) int32 {
	tau := float64(math.Float32frombits(directionTauBits509ED0))
	scale := float64(math.Float32frombits(directionScaleBits509ED0))
	half := float64(math.Float32frombits(directionHalfBits509ED0))
	angle := math.Atan2(float64(y), float64(x))
	angle = legacycrt.Add53TowardZero(angle, tau)
	angle = legacycrt.Mul53TowardZero(angle, scale)
	angle = legacycrt.Add53TowardZero(angle, half)

	boundary := math.Round(angle)
	if math.Abs(angle-boundary) <= 0x1p-40 {
		// Atan2's binary64 result can cross a sector boundary before the
		// original FPATAN result would. Recover the first binary64 sum
		// whose directed product reaches the boundary, then compare angles.
		threshold := (boundary - half) / scale
		if math.FMA(threshold, scale, half-boundary) < 0 {
			threshold = math.Nextafter(threshold, math.Inf(1))
		}
		if directionBoundarySide509ED0(x, y, threshold-tau) < 0 {
			boundary--
		}
		return int32(uint8(int32(boundary)))
	}
	return int32(uint8(X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(angle))))
}

// directionBoundarySide509ED0 compares the vector with the sector boundary
// using the sign of their cross product. Extra precision keeps the comparison
// accurate when the angle is too close for binary64 Atan2 to decide the side.
func directionBoundarySide509ED0(x, y float32, boundary float64) int {
	precise := func() *big.Float { return new(big.Float).SetPrec(128) }
	theta := precise().SetFloat64(boundary)
	negativeSquare := precise().Mul(theta, theta)
	negativeSquare.Neg(negativeSquare)
	sineTerm := precise().Set(theta)
	cosineTerm := precise().SetInt64(1)
	sine, cosine := precise().Set(sineTerm), precise().Set(cosineTerm)
	divisor := precise()
	// The sector angles lie between -pi and pi. Thirty-two terms give
	// both series a remainder smaller than the working precision.
	for i := int64(1); i <= 32; i++ {
		even := 2 * i
		sineTerm.Mul(sineTerm, negativeSquare)
		sineTerm.Quo(sineTerm, divisor.SetInt64(even*(even+1)))
		sine.Add(sine, sineTerm)
		cosineTerm.Mul(cosineTerm, negativeSquare)
		cosineTerm.Quo(cosineTerm, divisor.SetInt64(even*(even-1)))
		cosine.Add(cosine, cosineTerm)
	}
	vertical := precise().Mul(cosine, precise().SetFloat64(float64(y)))
	horizontal := precise().Mul(sine, precise().SetFloat64(float64(x)))
	return vertical.Cmp(horizontal)
}

func SinCosDir(d byte) (cos, sin float32) { // 194136, 194140
	v := sincosDirTable[d]
	return v[0], v[1]
}

// directionVectorComponent_5B6658 reads one binary32 component at the
// original scaled DWORD address. GAME.EXE PE32 file offset 0x1B6658.
func directionVectorComponent_5B6658(index int32) float32 {
	if index >= 0 && index < int32(2*len(sincosDirTable)) {
		return sincosDirTable[index/2][index&1]
	}
	// Saved direction -1 reads the two DWORDs immediately before the table.
	if index == -2 {
		return math.Float32frombits(0x00000010)
	}
	if index == -1 {
		return 0
	}
	address := uint32(0x005B6658) + uint32(index)*4
	blob, offset := memmap.RelativeAddr(uintptr(address))
	return memmap.Float32(blob, offset)
}

func pointDistanceSquared53(a, b types.Pointf) float64 {
	add, mul := pointOnLineAddChop53_57C8A0, pointOnLineMulChop53_57C8A0
	dx := add(float64(a.X), -float64(b.X))
	dy := add(float64(a.Y), -float64(b.Y))
	return add(mul(dy, dy), mul(dx, dx))
}

func PointOnTheLine(start, end, point types.Pointf) (projection types.Pointf, inside bool) {
	segment := types.Rectf{Min: start, Max: end}
	inside = PointOnTheLineInto(&segment, point, &projection)
	return projection, inside
}

var sincosDirTable = [][2]float32{
	{1, 0},
	{0.9996988, 0.02454123},
	{0.99879545, 0.04906767},
	{0.99729043, 0.07356456},
	{0.9951847, 0.09801714},
	{0.9924795, 0.12241068},
	{0.9891765, 0.14673047},
	{0.98527765, 0.17096189},
	{0.98078525, 0.19509032},
	{0.9757021, 0.21910124},
	{0.97003126, 0.24298018},
	{0.96377605, 0.26671275},
	{0.95694035, 0.2902847},
	{0.94952816, 0.31368175},
	{0.94154406, 0.33688986},
	{0.9329928, 0.35989505},
	{0.9238795, 0.38268343},
	{0.9142098, 0.4052413},
	{0.9039893, 0.42755508},
	{0.8932243, 0.44961134},
	{0.88192123, 0.47139674},
	{0.87008697, 0.4928982},
	{0.8577286, 0.51410276},
	{0.8448536, 0.53499764},
	{0.8314696, 0.55557024},
	{0.8175848, 0.57580817},
	{0.8032075, 0.5956993},
	{0.7883464, 0.6152316},
	{0.77301043, 0.6343933},
	{0.7572088, 0.65317285},
	{0.7409511, 0.671559},
	{0.7242471, 0.68954057},
	{0.70710677, 0.70710677},
	{0.68954057, 0.7242471},
	{0.671559, 0.7409511},
	{0.65317285, 0.7572088},
	{0.6343933, 0.77301043},
	{0.6152316, 0.7883464},
	{0.5956993, 0.8032075},
	{0.57580817, 0.8175848},
	{0.55557024, 0.8314696},
	{0.53499764, 0.8448536},
	{0.51410276, 0.8577286},
	{0.4928982, 0.87008697},
	{0.47139674, 0.88192123},
	{0.44961134, 0.8932243},
	{0.42755508, 0.9039893},
	{0.4052413, 0.9142098},
	{0.38268343, 0.9238795},
	{0.35989505, 0.9329928},
	{0.33688986, 0.94154406},
	{0.31368175, 0.94952816},
	{0.2902847, 0.95694035},
	{0.26671275, 0.96377605},
	{0.24298018, 0.97003126},
	{0.21910124, 0.9757021},
	{0.19509032, 0.98078525},
	{0.17096189, 0.98527765},
	{0.14673047, 0.9891765},
	{0.12241068, 0.9924795},
	{0.09801714, 0.9951847},
	{0.07356456, 0.99729043},
	{0.04906767, 0.99879545},
	{0.02454123, 0.9996988},
	{0, 1},
	{-0.02454123, 0.9996988},
	{-0.04906767, 0.99879545},
	{-0.07356456, 0.99729043},
	{-0.09801714, 0.9951847},
	{-0.12241068, 0.9924795},
	{-0.14673047, 0.9891765},
	{-0.17096189, 0.98527765},
	{-0.19509032, 0.98078525},
	{-0.21910124, 0.9757021},
	{-0.24298018, 0.97003126},
	{-0.26671275, 0.96377605},
	{-0.2902847, 0.95694035},
	{-0.31368175, 0.94952816},
	{-0.33688986, 0.94154406},
	{-0.35989505, 0.9329928},
	{-0.38268343, 0.9238795},
	{-0.4052413, 0.9142098},
	{-0.42755508, 0.9039893},
	{-0.44961134, 0.8932243},
	{-0.47139674, 0.88192123},
	{-0.4928982, 0.87008697},
	{-0.51410276, 0.8577286},
	{-0.53499764, 0.8448536},
	{-0.55557024, 0.8314696},
	{-0.57580817, 0.8175848},
	{-0.5956993, 0.8032075},
	{-0.6152316, 0.7883464},
	{-0.6343933, 0.77301043},
	{-0.65317285, 0.7572088},
	{-0.671559, 0.7409511},
	{-0.68954057, 0.7242471},
	{-0.70710677, 0.70710677},
	{-0.7242471, 0.68954057},
	{-0.7409511, 0.671559},
	{-0.7572088, 0.65317285},
	{-0.77301043, 0.6343933},
	{-0.7883464, 0.6152316},
	{-0.8032075, 0.5956993},
	{-0.8175848, 0.57580817},
	{-0.8314696, 0.55557024},
	{-0.8448536, 0.53499764},
	{-0.8577286, 0.51410276},
	{-0.87008697, 0.4928982},
	{-0.88192123, 0.47139674},
	{-0.8932243, 0.44961134},
	{-0.9039893, 0.42755508},
	{-0.9142098, 0.4052413},
	{-0.9238795, 0.38268343},
	{-0.9329928, 0.35989505},
	{-0.94154406, 0.33688986},
	{-0.94952816, 0.31368175},
	{-0.95694035, 0.2902847},
	{-0.96377605, 0.26671275},
	{-0.97003126, 0.24298018},
	{-0.9757021, 0.21910124},
	{-0.98078525, 0.19509032},
	{-0.98527765, 0.17096189},
	{-0.9891765, 0.14673047},
	{-0.9924795, 0.12241068},
	{-0.9951847, 0.09801714},
	{-0.99729043, 0.07356456},
	{-0.99879545, 0.04906767},
	{-0.9996988, 0.02454123},
	{-1, 0},
	{-0.9996988, -0.02454123},
	{-0.99879545, -0.04906767},
	{-0.99729043, -0.07356456},
	{-0.9951847, -0.09801714},
	{-0.9924795, -0.12241068},
	{-0.9891765, -0.14673047},
	{-0.98527765, -0.17096189},
	{-0.98078525, -0.19509032},
	{-0.9757021, -0.21910124},
	{-0.97003126, -0.24298018},
	{-0.96377605, -0.26671275},
	{-0.95694035, -0.2902847},
	{-0.94952816, -0.31368175},
	{-0.94154406, -0.33688986},
	{-0.9329928, -0.35989505},
	{-0.9238795, -0.38268343},
	{-0.9142098, -0.4052413},
	{-0.9039893, -0.42755508},
	{-0.8932243, -0.44961134},
	{-0.88192123, -0.47139674},
	{-0.87008697, -0.4928982},
	{-0.8577286, -0.51410276},
	{-0.8448536, -0.53499764},
	{-0.8314696, -0.55557024},
	{-0.8175848, -0.57580817},
	{-0.8032075, -0.5956993},
	{-0.7883464, -0.6152316},
	{-0.77301043, -0.6343933},
	{-0.7572088, -0.65317285},
	{-0.7409511, -0.671559},
	{-0.7242471, -0.68954057},
	{-0.70710677, -0.70710677},
	{-0.68954057, -0.7242471},
	{-0.671559, -0.7409511},
	{-0.65317285, -0.7572088},
	{-0.6343933, -0.77301043},
	{-0.6152316, -0.7883464},
	{-0.5956993, -0.8032075},
	{-0.57580817, -0.8175848},
	{-0.55557024, -0.8314696},
	{-0.53499764, -0.8448536},
	{-0.51410276, -0.8577286},
	{-0.4928982, -0.87008697},
	{-0.47139674, -0.88192123},
	{-0.44961134, -0.8932243},
	{-0.42755508, -0.9039893},
	{-0.4052413, -0.9142098},
	{-0.38268343, -0.9238795},
	{-0.35989505, -0.9329928},
	{-0.33688986, -0.94154406},
	{-0.31368175, -0.94952816},
	{-0.2902847, -0.95694035},
	{-0.26671275, -0.96377605},
	{-0.24298018, -0.97003126},
	{-0.21910124, -0.9757021},
	{-0.19509032, -0.98078525},
	{-0.17096189, -0.98527765},
	{-0.14673047, -0.9891765},
	{-0.12241068, -0.9924795},
	{-0.09801714, -0.9951847},
	{-0.07356456, -0.99729043},
	{-0.04906767, -0.99879545},
	{-0.02454123, -0.9996988},
	{0, -1},
	{0.02454123, -0.9996988},
	{0.04906767, -0.99879545},
	{0.07356456, -0.99729043},
	{0.09801714, -0.9951847},
	{0.12241068, -0.9924795},
	{0.14673047, -0.9891765},
	{0.17096189, -0.98527765},
	{0.19509032, -0.98078525},
	{0.21910124, -0.9757021},
	{0.24298018, -0.97003126},
	{0.26671275, -0.96377605},
	{0.2902847, -0.95694035},
	{0.31368175, -0.94952816},
	{0.33688986, -0.94154406},
	{0.35989505, -0.9329928},
	{0.38268343, -0.9238795},
	{0.4052413, -0.9142098},
	{0.42755508, -0.9039893},
	{0.44961134, -0.8932243},
	{0.47139674, -0.88192123},
	{0.4928982, -0.87008697},
	{0.51410276, -0.8577286},
	{0.53499764, -0.8448536},
	{0.55557024, -0.8314696},
	{0.57580817, -0.8175848},
	{0.5956993, -0.8032075},
	{0.6152316, -0.7883464},
	{0.6343933, -0.77301043},
	{0.65317285, -0.7572088},
	{0.671559, -0.7409511},
	{0.68954057, -0.7242471},
	{0.70710677, -0.70710677},
	{0.7242471, -0.68954057},
	{0.7409511, -0.671559},
	{0.7572088, -0.65317285},
	{0.77301043, -0.6343933},
	{0.7883464, -0.6152316},
	{0.8032075, -0.5956993},
	{0.8175848, -0.57580817},
	{0.8314696, -0.55557024},
	{0.8448536, -0.53499764},
	{0.8577286, -0.51410276},
	{0.87008697, -0.4928982},
	{0.88192123, -0.47139674},
	{0.8932243, -0.44961134},
	{0.9039893, -0.42755508},
	{0.9142098, -0.4052413},
	{0.9238795, -0.38268343},
	{0.9329928, -0.35989505},
	{0.94154406, -0.33688986},
	{0.94952816, -0.31368175},
	{0.95694035, -0.2902847},
	{0.96377605, -0.26671275},
	{0.97003126, -0.24298018},
	{0.9757021, -0.21910124},
	{0.98078525, -0.19509032},
	{0.98527765, -0.17096189},
	{0.9891765, -0.14673047},
	{0.9924795, -0.12241068},
	{0.9951847, -0.09801714},
	{0.99729043, -0.07356456},
	{0.99879545, -0.04906767},
	{0.9996988, -0.02454123},
}
