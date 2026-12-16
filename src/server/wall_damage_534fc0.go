package server

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const wallDamageGridInverse_583A00 = float32(1.0 / common.GridStep)

// wallDamageGridProduct_583A00 retains the exact product of two binary32
// operands until the gameplay FSTP before the 00419A70 conversion.
func wallDamageGridProduct_583A00(position float32) float32 {
	return legacycrt.Float32TowardZero(float64(position) * float64(wallDamageGridInverse_583A00))
}

// WallDamageTargetLimit_5351A8 is the original 32-cell stack buffer limit.
const WallDamageTargetLimit_5351A8 = 32

func wallDamageAxisCenter_5350A7(gridCoordinate float64) float64 {
	return gridCoordinate*common.GridStep + common.GridStep/2.0
}

// WallDamageCellCenter_534C83 converts both signed grid coordinates and spills
// toward zero at GAME.EXE 00534C9E/00534CB2 and 00534E0E/00534E25.
func WallDamageCellCenter_534C83(cell image.Point) types.Pointf {
	return types.Ptf(
		experienceSpill32TowardZero(wallDamageAxisCenter_5350A7(float64(int32(cell.X)))),
		experienceSpill32TowardZero(wallDamageAxisCenter_5350A7(float64(int32(cell.Y)))),
	)
}

// RollWallDebrisPosition_534EE1 draws and stores the Y offset before X.
// GAME.EXE 00534EE1 and 00534F04, PE32 offsets 0x133EE1 and 0x133F04.
func (s *Server) RollWallDebrisPosition_534EE1(center types.Pointf) types.Pointf {
	y := experienceSpill32TowardZero(objectForceAdd53_52DF80(s.RandomFloat416030(-2, 2), float64(center.Y)))
	x := experienceSpill32TowardZero(objectForceAdd53_52DF80(s.RandomFloat416030(-2, 2), float64(center.X)))
	return types.Ptf(x, y)
}

// RollWallDebrisForce_534D15 stores the original logic draw as binary32 before
// passing it to the radial force routine at 00534D27 or 00534F41.
func (s *Server) RollWallDebrisForce_534D15(minimum, maximum float32) float32 {
	return experienceSpill32TowardZero(s.RandomFloat416030(minimum, maximum))
}

func wallDamageFacingUnit_535001(source *Object) *Object {
	if source == nil {
		return nil
	}
	if source.Class().HasAny(object.MaskUnits) {
		return source
	}
	if source.Class().HasAny(object.ClassWand | object.ClassWeapon) {
		return source.InvHolder
	}
	return nil
}

// SelectWallDamageTargets_534FC0 visits inclusive bounds in row order and
// keeps tracing after the 32nd target. GAME.EXE PE32 offset 0x134FC0.
func (s *Server) SelectWallDamageTargets_534FC0(bounds image.Rectangle, origin types.Pointf, radius float32, source *Object, targets *[WallDamageTargetLimit_5351A8]image.Point) int {
	center := origin
	facingUnit := wallDamageFacingUnit_535001(source)
	var cosine, sine float32
	if facingUnit != nil {
		center = source.WorldPosition
		// Valid Direction16 angles index the table at GAME.EXE 005B6658.
		cosine, sine = SinCosDir(byte(facingUnit.FacingDirection))
	}
	radius53 := objectForceMemory32_52DF80(radius)
	radiusSquared := experienceSpill32TowardZero(objectForceMul53_52DF80(radius53, radius53))
	minX, maxX := int64(int32(bounds.Min.X)), int64(int32(bounds.Max.X))
	minY, maxY := int64(int32(bounds.Min.Y)), int64(int32(bounds.Max.Y))
	count := 0
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			cell := image.Pt(int(x), int(y))
			if s.Walls.GetWallAtGrid(cell) == nil {
				continue
			}
			if !wallWithinDamageRange_53509F(cell, center, radiusSquared, facingUnit != nil, cosine, sine) {
				continue
			}

			// 00535140 reloads the grid coordinates from their binary32 spills.
			traceX := experienceSpill32TowardZero(float64(x))
			traceY := experienceSpill32TowardZero(float64(y))
			end := types.Ptf(
				experienceSpill32TowardZero(wallDamageAxisCenter_5350A7(float64(traceX))),
				experienceSpill32TowardZero(wallDamageAxisCenter_5350A7(float64(traceY))),
			)
			var blockingCell image.Point
			clear := s.MapTraceRayAt(origin, end, nil, &blockingCell, MapTraceIncludeDoors)
			if (clear || blockingCell == cell) && count < len(targets) {
				targets[count] = cell
				count++
			}
		}
	}
	return count
}

func wallWithinDamageRange_53509F(cell image.Point, center types.Pointf, radiusSquared float32, directional bool, cosine, sine float32) bool {
	dx := objectForceSub53_52DF80(wallDamageAxisCenter_5350A7(float64(cell.X)), objectForceMemory32_52DF80(center.X))
	dy := objectForceSub53_52DF80(wallDamageAxisCenter_5350A7(float64(cell.Y)), objectForceMemory32_52DF80(center.Y))
	dx32 := float64(experienceSpill32TowardZero(dx))
	dy32 := float64(experienceSpill32TowardZero(dy))

	// FST at 005350D0 leaves the unrounded Y on the x87 stack.
	square := objectForceAdd53_52DF80(objectForceMul53_52DF80(dy, dy32), objectForceMul53_52DF80(dx32, dx32))
	// The original radius comparison admits strictly smaller and unordered values.
	if square >= float64(radiusSquared) {
		return false
	}
	square32 := experienceSpill32TowardZero(square)
	if directional && square32 > 0 {
		length := objectForceAdd53_52DF80(monsterMoveForceSqrtChop53_50D50C(float64(square32)), 0.5)
		facingX := experienceSpill32TowardZero(objectForceDiv53_52DF80(dx32, length))
		facingY := objectForceDiv53_52DF80(dy32, length)
		dot := objectForceAdd53_52DF80(
			objectForceMul53_52DF80(facingY, float64(sine)),
			objectForceMul53_52DF80(float64(facingX), float64(cosine)),
		)
		return dot > 0.5
	}
	return true
}
