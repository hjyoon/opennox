package legacy

import (
	"fmt"
	"image"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const mapMagicWallTileIndexOffset_689590 = 741372

type mapWallFrame struct {
	x, y          int32
	width, height int32
}

func writeMapWallFrame(region *ntype.MapRegionCorners) mapWallFrame {
	bounds := mapWallBounds_689580()
	if region != nil {
		regionBounds := MapRegionBoundsForCorners_428170(region)
		bounds.minColumn = regionBounds.Min.X / wall.GridStep
		bounds.maxColumn = regionBounds.Max.X / wall.GridStep
		bounds.minRow = regionBounds.Min.Y / wall.GridStep
		bounds.maxRow = regionBounds.Max.Y / wall.GridStep
	} else {
		bounds.minRow, bounds.minColumn = server.WallGridSize, server.WallGridSize
		bounds.maxRow, bounds.maxColumn = 0, 0
		GetServer().S().Walls.EachMapWall_410640(func(wallTile *server.Wall) bool {
			includeWallInMapBounds_42A0F0(wallTile, bounds)
			return true
		})
	}
	return mapWallFrame{
		x:      bounds.minColumn,
		y:      bounds.minRow,
		width:  bounds.maxColumn - bounds.minColumn + 1,
		height: bounds.maxRow - bounds.minRow + 1,
	}
}

type mapWallFrameStream interface {
	ReadOnly() bool
	ReadWriteU32(uint32) (uint32, error)
}

func mapWallFrameIO(cf mapWallFrameStream, region *ntype.MapRegionCorners, sparse bool) (frame mapWallFrame, offsetX, offsetY int32, err error) {
	reading := cf.ReadOnly()
	bounds := mapWallBounds_689580()
	previousColumn, previousRow := bounds.minColumn, bounds.minRow
	if !reading {
		frame = writeMapWallFrame(region)
	}
	// GAME.EXE 00429C92 and 0042A256 transfer the live column and row
	// before transferring the two local dimensions.
	for _, field := range [...]*int32{&bounds.minColumn, &bounds.minRow, &frame.width, &frame.height} {
		raw, err := cf.ReadWriteU32(uint32(*field))
		if err != nil {
			if reading {
				bounds.minColumn, bounds.minRow = previousColumn, previousRow
			}
			return frame, 0, 0, err
		}
		if reading {
			*field = int32(raw)
		}
	}
	if cf.ReadOnly() && region != nil {
		regionBounds := MapRegionBoundsForCorners_428170(region)
		column, row := regionBounds.Min.X/wall.GridStep, regionBounds.Min.Y/wall.GridStep
		if sparse {
			offsetX, offsetY = column-bounds.minColumn, row-bounds.minRow
		}
		bounds.minColumn, bounds.minRow = column, row
	}
	frame.x, frame.y = bounds.minColumn, bounds.minRow
	return frame, offsetX, offsetY, nil
}

func mapWallForRead(x, y int32, direction byte, mergeDirections, staged bool) *server.Wall {
	var wallTile *server.Wall
	if staged {
		if node := mapStageWall504290(int8(x), int8(y)); node != nil {
			wallTile = node.wall
		}
	} else {
		pos := image.Pt(int(x), int(y))
		grid := &GetServer().S().Walls
		wallTile = grid.GetWallAtGrid(pos)
		if wallTile == nil {
			wallTile = grid.CreateAtGrid(pos)
		} else if mergeDirections {
			direction = WallMergeDirections(wallTile.Direction, direction)
		}
	}
	if wallTile != nil {
		wallTile.Direction = direction
	}
	return wallTile
}

func applyLegacyWallVariation_42A650(wallTile *server.Wall) bool {
	wallTile.Variation = 0
	if wallTile.Direction < 2 {
		wallTile.Variation = wallTile.GridX % 3
	}
	variant := (int(wallTile.WallFlags) >> 2) & 2
	definition := GetServer().S().Walls.DefinitionSlot_410D40(int(wallTile.TileIndex))
	if definition == nil || definition.Sprite(int(wallTile.Direction), int(wallTile.Variation), variant) == nil {
		wallTile.Variation = 0
		return false
	}
	return true
}

func readMapWall(cf *cryptfile.CryptFile, x, y int32, packedDirection byte, version int16, mergeDirections, staged, sparse bool) (err error) {
	wallTile := mapWallForRead(x, y, packedDirection&0x7f, mergeDirections, staged)
	if wallTile == nil {
		return fmt.Errorf("create map wall at (%d, %d)", x, y)
	}
	if packedDirection&0x80 != 0 {
		wallTile.WallFlags |= wall.Flag8
	}
	zone := byte(1)
	omitLoadedZone := sparse && version == 6
	wallDefinitions := &GetServer().S().Walls
	if version < 2 {
		wallTile.TileIndex = 0
		wallTile.Health = wallDefinitions.DefinitionSlot_410D40(0).Health
		wallTile.AudioZoneWord = wallTile.AudioZoneWord&0xff00 | uint16(zone)
		return nil
	}
	tileIndex, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if wallDefinitions.DefinitionSlot_410D40(int(tileIndex)) == nil {
		return fmt.Errorf("map wall tile %d at (%d, %d) is outside the definition table", tileIndex, x, y)
	}
	wallTile.TileIndex = tileIndex
	if version >= 3 {
		if wallTile.Variation, err = cf.ReadU8(); err != nil {
			return err
		}
	} else {
		applyLegacyWallVariation_42A650(wallTile)
	}
	definition := wallDefinitions.DefinitionSlot_410D40(int(wallTile.TileIndex))
	if mergeDirections && wallTile.Variation >= definition.Variations(int(wallTile.Direction), 0) {
		wallTile.Variation = 0
	}
	wallTile.Health = definition.Health
	if version >= 4 {
		loadedZone, err := cf.ReadU8()
		if err != nil {
			return err
		}
		if !omitLoadedZone {
			zone = loadedZone
		}
	}
	wallTile.AudioZoneWord = wallTile.AudioZoneWord&0xff00 | uint16(zone)
	var explored byte
	if version >= 5 && !omitLoadedZone {
		if explored, err = cf.ReadU8(); err != nil {
			return err
		}
	}
	wallTile.Explored = uint32(explored)
	return nil
}

func mapWallZone(wallTile *server.Wall, fallbackZone byte) byte {
	point := [2]int32{wall.GridStep*int32(wallTile.GridX) + 11, wall.GridStep*int32(wallTile.GridY) + 11}
	polygon := findMapPolygonAt(&point, 0, false)
	if polygon == nil {
		polygon = findMapPolygonNearPoint(&point, 10, 0)
	}
	if polygon == nil {
		return fallbackZone
	}
	return polygon.AudioZone
}

type mapWallByteWriter interface {
	WriteU8(byte) error
}

func writeMapWall(cf mapWallByteWriter, wallTile *server.Wall, sparse bool) error {
	fallbackZone := byte(1)
	if sparse {
		if err := cf.WriteU8(wallTile.GridX); err != nil {
			return err
		}
		if err := cf.WriteU8(wallTile.GridY); err != nil {
			return err
		}
		fallbackZone = 100
	}
	// GAME.EXE 00429D8D and 0042A31E pack the wall flag into the direction.
	direction := wallTile.Direction
	if wallTile.WallFlags.Has(wall.Flag8) {
		direction |= 0x80
	}
	if err := cf.WriteU8(direction); err != nil {
		return err
	}
	if !sparse && direction == 0xff {
		return nil
	}
	if err := cf.WriteU8(wallTile.TileIndex); err != nil {
		return err
	}
	if err := cf.WriteU8(wallTile.Variation); err != nil {
		return err
	}
	if err := cf.WriteU8(mapWallZone(wallTile, fallbackZone)); err != nil {
		return err
	}
	var explored byte
	if !sparse || !noxflags.HasGame(noxflags.GameMapEditor) {
		explored = byte(wallTile.Explored)
	}
	return cf.WriteU8(explored)
}

func mapWallGridIO(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, version int16, sparse bool) error {
	frame, offsetX, offsetY, err := mapWallFrameIO(cf, region, sparse)
	if err != nil {
		return err
	}
	if cf.ReadOnly() {
		mergeDirections := memmap.Uint32(0x5D4594, mapTransferFlagsOffset_68902C)&1 != 0
		staged := noxflags.HasGame(noxflags.GameMapGeneration)
		if sparse {
			for {
				x, err := cf.ReadU8()
				if err != nil || x == 0xff {
					return err
				}
				y, err := cf.ReadU8()
				if err != nil {
					return err
				}
				packedDirection, err := cf.ReadU8()
				if err != nil {
					return err
				}
				x, y = byte(int32(x)+offsetX), byte(int32(y)+offsetY)
				if err := readMapWall(cf, int32(x), int32(y), packedDirection, version, mergeDirections, staged, sparse); err != nil {
					return err
				}
			}
		}
		if frame.width > server.WallGridSize || frame.height > server.WallGridSize {
			return fmt.Errorf("wall grid dimensions %d by %d exceed the map", frame.width, frame.height)
		}
		for y := int32(0); y <= frame.height; y++ {
			for x := int32(0); x <= frame.width; x++ {
				packedDirection, err := cf.ReadU8()
				if err != nil {
					return err
				}
				if packedDirection != 0xff {
					if err := readMapWall(cf, frame.x+x, frame.y+y, packedDirection, version, mergeDirections, staged, sparse); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}

	grid := &GetServer().S().Walls
	magicWallTileIndex := memmap.PtrUint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
	for y := frame.y; y <= frame.y+frame.height; y++ {
		for x := frame.x; x <= frame.x+frame.width; x++ {
			wallTile := grid.GetWallAtGrid(image.Pt(int(x), int(y)))
			if sparse && (wallTile == nil || wallTile.TileIndex == *magicWallTileIndex) {
				continue
			}
			if wallTile != nil && region != nil && !mapWallRegionContains_427F30(wall.GridStep*int32(wallTile.GridX), wall.GridStep*int32(wallTile.GridY), region) {
				wallTile = nil
			}
			if wallTile == nil {
				if !sparse {
					if err := cf.WriteU8(0xff); err != nil {
						return err
					}
				}
				continue
			}
			if err := writeMapWall(cf, wallTile, sparse); err != nil {
				return err
			}
		}
	}
	if sparse {
		return cf.WriteU8(0xff)
	}
	return nil
}

func mapRWWallGrid(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("wall map requires an open crypt file")
		}
	}
	magicWallTileIndex := memmap.PtrUint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
	if *magicWallTileIndex == 0 {
		*magicWallTileIndex = byte(GetServer().S().Walls.DefIndByName("MagicWallSystemUseOnly"))
	}
	*memmap.PtrUint32(0x5D4594, mapSecretWallNextIDOffset_68957C) = 0
	*memmap.PtrUint32(0x5D4594, mapBreakableWallNextIDOffset_689574) = 0
	version, err := cf.ReadWriteU16(7)
	if err != nil {
		return err
	}
	if int16(version) > 7 {
		return fmt.Errorf("unsupported wall map version %d", version)
	}
	return mapWallGridIO(cf, region, int16(version), int16(version) >= 6)
}

func ReadWriteMapWallGrid_429B20(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return mapRWWallGrid(cf, region)
}
