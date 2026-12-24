package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenPreservedWallFlags                  = 0x8c
	mapgenWallMaskDirectionTableOffset_5C544C = 0x5C544C - 0x587000
)

type mapgenWallRebuildAccess struct {
	floorLayers     func(x, y int32) (upper, lower int32)
	direction       func(mask int) uint32
	style           func() uint32
	lookup          func(image.Point) *server.Wall
	create          func(image.Point) *server.Wall
	remove          func(image.Point)
	release         func(unsafe.Pointer)
	variationPeriod func(tile byte) byte
}

func mapgenWallRebuildOrigin(grid int32) int32 {
	grid--
	if grid <= 0 {
		return 0
	}
	return grid & 0xfffe
}

func rebuildMapgenWallRegion_527450(x, y int32, access mapgenWallRebuildAccess) int32 {
	startX, startY := mapgenWallRebuildOrigin(x), mapgenWallRebuildOrigin(y)
	for gy := startY; gy <= startY+4; gy++ {
		for gx := startX; gx <= startX+4; gx++ {
			wall := access.lookup(image.Pt(int(gx), int(gy)))
			if wall == nil || wall.WallFlags&mapgenPreservedWallFlags != 0 {
				continue
			}
			if wall.ServerAttachment != nil {
				access.release(wall.ServerAttachment)
				wall.SetData(nil)
			}
			access.remove(wall.GridPos())
		}
	}
	for gy := startY; gy <= startY+4; gy += 2 {
		for gx := startX; gx <= startX+4; gx += 2 {
			x, y := gx/2, gy/2
			if x >= 128 || y >= 128 {
				continue
			}
			mask := mapgenEvenWallMask(x, y, access.floorLayers)
			access.rebuildWall(image.Pt(int(gx), int(gy)), mask)
			mask = mapgenOddWallMask(x, y, access.floorLayers)
			access.rebuildWall(image.Pt(int(gx)-1, int(gy)-1), mask)
		}
	}
	return startX + 6
}

func mapgenEvenWallMask(x, y int32, layers func(int32, int32) (int32, int32)) int {
	upper, lower := layers(x, y)
	_, aboveLower := layers(x, y-1)
	leftUpper, _ := layers(x-1, y)
	mask := 0
	if leftUpper != emptyFloorPaintIndex {
		mask |= 1
	}
	if upper != emptyFloorPaintIndex {
		mask |= 2
	}
	if aboveLower != emptyFloorPaintIndex {
		mask |= 4
	}
	if lower != emptyFloorPaintIndex {
		mask |= 8
	}
	return mask
}

func mapgenOddWallMask(x, y int32, layers func(int32, int32) (int32, int32)) int {
	_, aboveLower := layers(x, y-1)
	leftUpper, _ := layers(x-1, y)
	diagonalUpper, diagonalLower := layers(x-1, y-1)
	mask := 0
	if diagonalLower != emptyFloorPaintIndex {
		mask |= 1
	}
	if aboveLower != emptyFloorPaintIndex {
		mask |= 2
	}
	if diagonalUpper != emptyFloorPaintIndex {
		mask |= 4
	}
	if leftUpper != emptyFloorPaintIndex {
		mask |= 8
	}
	return mask
}

func (access mapgenWallRebuildAccess) rebuildWall(grid image.Point, mask int) {
	if access.direction(mask) == mapgenNoWallTile {
		return
	}
	wall := access.lookup(grid)
	created := wall == nil
	if created {
		wall = access.create(grid)
		if wall == nil {
			return
		}
	} else if wall.WallFlags&mapgenPreservedWallFlags != 0 ||
		access.direction(mask) == uint32(wall.Direction) || access.style() == uint32(wall.TileIndex) {
		return
	}
	// GAME.EXE reads the selected entry again after lookup or allocation.
	direction := byte(access.direction(mask))
	wall.Variation = 0
	wall.Direction = direction
	if created {
		wall.TileIndex = byte(access.style())
	}
	if direction <= 1 {
		if period := access.variationPeriod(wall.TileIndex); period != 0 {
			wall.Variation = wall.GridX % period
		}
	}
}

func mapgenUpdateWallsAroundPoint(x, y float32, rebuild func(x, y int32)) {
	sx := x87TruncQwordLow(mulX87Float32Memory(loadX87Float32(x), mapgenWallCoordinateScale))
	sy := x87TruncQwordLow(mulX87Float32Memory(loadX87Float32(y), mapgenWallCoordinateScale))
	for _, point := range [3][2]int32{{sx, sy}, {sx - 1, sy}, {sx, sy - 1}} {
		if px, py := point[0], point[1]; px > 0 && px < 255 && py > 0 && py < 255 {
			rebuild(px, py)
		}
	}
}

func mapgenFloorWallLayers(world *server.Server, x, y int32) (int32, int32) {
	if x < 0 || y < 0 {
		return emptyFloorPaintIndex, emptyFloorPaintIndex
	}
	if world != nil {
		grid := floorMapGrid(world.Floor.Columns())
		if cell := grid.cell(x, y); cell != nil {
			return cell.Upper.TileIndex, cell.Lower.TileIndex
		}
		return emptyFloorPaintIndex, emptyFloorPaintIndex
	}
	head := worldOwnerStorage.floorTileRows_85B7C0
	if head == nil {
		return emptyFloorPaintIndex, emptyFloorPaintIndex
	}
	row := worldTileRow411160(head, x)
	if row == nil {
		return emptyFloorPaintIndex, emptyFloorPaintIndex
	}
	cells := unsafe.Slice((*worldTileCell411160)(row), worldTileCapacity411160())
	return cells[y].Upper.TileIndex, cells[y].Lower.TileIndex
}

func mapgenWallRebuildProductionAccess(world *server.Server, wallTile *uint32) mapgenWallRebuildAccess {
	walls := &mapWallSectionWorld(world).Walls
	release := func(data unsafe.Pointer) { secretWallRemoveNative4107A0(data) }
	if world != nil {
		release = func(data unsafe.Pointer) { walls.RemoveSecret_4107A0((*server.SecretWall)(data)) }
	}
	return mapgenWallRebuildAccess{
		floorLayers: func(x, y int32) (int32, int32) { return mapgenFloorWallLayers(world, x, y) },
		direction: func(mask int) uint32 {
			return memmap.Uint32(0x587000, mapgenWallMaskDirectionTableOffset_5C544C+4*uintptr(mask))
		},
		style:   func() uint32 { return *wallTile },
		lookup:  walls.GetWallAtGrid,
		create:  walls.CreateAtGrid,
		remove:  walls.DeleteAtGrid,
		release: release,
		variationPeriod: func(tile byte) byte {
			if def := walls.DefinitionSlot_410D40(int(tile)); def != nil {
				return def.VariationPeriod
			}
			return 0
		},
	}
}

func rebuildMapgenWallsAt_527380(point *mapgenWorldPoint, world *server.Server, wallTile *uint32) bool {
	if point == nil {
		return false
	}
	access := mapgenWallRebuildProductionAccess(world, wallTile)
	mapgenUpdateWallsAroundPoint(point.x, point.y, func(x, y int32) {
		rebuildMapgenWallRegion_527450(x, y, access)
	})
	return true
}
