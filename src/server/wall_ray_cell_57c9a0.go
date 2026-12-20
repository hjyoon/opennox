package server

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// traceWallCell_57C9A0 writes up to two contacts in the order returned by
// GAME.EXE 0057C9A0. The caller supplies storage for the two diagonals.
func (s *Server) traceWallCell_57C9A0(cell image.Point, start, end types.Pointf, out *[2]types.Pointf, flags MapTraceFlags) int {
	if cell.X < 0 || cell.X >= WallGridSize || cell.Y < 0 || cell.Y >= WallGridSize {
		return 0
	}
	if flags.Has(MapTraceIgnoreNearbyWindows) {
		const nearbyWindowDistanceSquared_5840F8 = 3600
		cellCenter := types.Ptf(
			float32(cell.X)*common.GridStep+common.GridStep/2.0,
			float32(cell.Y)*common.GridStep+common.GridStep/2.0,
		)
		// FCOMP at 0057CA13 compares the retained squared distance against
		// the binary32 threshold at PE32 file offset 0x1840F8.
		if !(pointDistanceSquared53(cellCenter, start) >= nearbyWindowDistanceSquared_5840F8) {
			flags |= MapTraceIgnoreWindows
		}
	}

	// The trace's ignore-windows bit is inverted for the 0057B500 direction query.
	directionFlags := byte(^flags&MapTraceIgnoreWindows) << 4
	includeDoors := flags.Has(MapTraceIncludeDoors)
	if includeDoors {
		directionFlags |= wallDirectionIncludeDoors
	}
	direction := s.WallDirectionAt_57B500(cell, directionFlags)
	if direction == -1 {
		return 0
	}
	var tile *Wall
	if includeDoors {
		tile = s.Walls.GetWallAtGridIncludingDoors_4105E0(cell)
	} else {
		tile = s.Walls.GetWallAtGrid(cell)
	}
	if tile == nil {
		return 0
	}
	if secret := tile.Secret(); flags.Has(MapTraceIgnoreTouchActivatedSecrets) && secret != nil && secret.Flags&SecretWallFlagOpensOnTouch != 0 {
		return 0
	}
	definitionFlags := s.Walls.DefinitionSlot_410D40(int(tile.TileIndex)).Flags
	if definitionFlags&wallDefSkipRayTrace != 0 || flags.Has(MapTraceSightBlockingWallsOnly) && definitionFlags&WallDefBlocksSight == 0 {
		return 0
	}

	return intersectWallCellDiagonals_57CB1D(cell, start, end, int(direction), out)
}

func intersectWallCellDiagonals_57CB1D(cell image.Point, start, end types.Pointf, direction int, out *[2]types.Pointf) int {
	minX, maxX := start.X, end.X
	if start.X >= end.X {
		minX, maxX = maxX, minX
	}
	minY, maxY := start.Y, end.Y
	if start.Y >= end.Y {
		minY, maxY = maxY, minY
	}
	origin := types.Ptf(float32(common.GridStep*cell.X), float32(common.GridStep*cell.Y))

	count := 0
	for i, xPerY := range [...]float64{1, -1} {
		segment := wallRaySegments_5D37B8[2*direction+i]
		if segment.Present == 0 {
			continue
		}
		anchor := types.Ptf(origin.X+float32(i)*common.GridStep, origin.Y)
		contact := intersectWallDiagonal_57CD30(start, end, anchor, xPerY)
		if origin.X+segment.MinXOffset <= contact.X && contact.X <= origin.X+segment.MaxXOffset &&
			minX <= contact.X && contact.X <= maxX && minY <= contact.Y && contact.Y <= maxY {
			out[count] = contact
			count++
		}
	}
	if count == 2 {
		// 0057CCF1 compares right with left. Ties keep the first diagonal.
		leftDistance := pointDistanceSquared53(start, out[0])
		rightDistance := pointDistanceSquared53(start, out[1])
		if !(rightDistance >= leftDistance) {
			out[0], out[1] = out[1], out[0]
		}
	}
	return count
}

// GAME.EXE 0057CD30 and 0057CD70 share this calculation. Only the
// descending diagonal negates dy in the denominator and subtracts the
// offset from the anchor's X. Both store just the final coordinates.
func intersectWallDiagonal_57CD30(start, end, anchor types.Pointf, xPerY float64) types.Pointf {
	add := legacycrt.Add53TowardZero
	mul := legacycrt.Mul53TowardZero
	dx := add(float64(end.X), -float64(start.X))
	dy := add(float64(end.Y), -float64(start.Y))
	anchorX := add(float64(anchor.X), -float64(start.X))
	anchorY := add(float64(anchor.Y), -float64(start.Y))
	numerator := add(mul(anchorY, dx), -mul(anchorX, dy))
	denominator := add(xPerY*dy, -dx)
	offset := legacycrt.Div53TowardZero(numerator, denominator)
	return types.Ptf(
		legacycrt.Float32TowardZero(add(float64(anchor.X), xPerY*offset)),
		legacycrt.Float32TowardZero(add(float64(anchor.Y), offset)),
	)
}

// The original table at 005D37B8 has two 12-byte diagonal ranges per wall direction.
var wallRaySegments_5D37B8 = []struct {
	Present    byte
	MinXOffset float32
	MaxXOffset float32
}{
	{Present: 0, MinXOffset: 0, MaxXOffset: 0},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 0, MinXOffset: 0, MaxXOffset: 0},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
}
