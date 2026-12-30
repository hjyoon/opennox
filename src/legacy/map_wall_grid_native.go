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

func mapWallSectionWorld(world *server.Server) *server.Server {
	if world == nil {
		return GetServer().S()
	}
	return world
}

func mapMagicWallTileIndex_689590(world *server.Server) *byte {
	if world != nil {
		return &world.Walls.MapMagicTileIndex_689590
	}
	return memmap.PtrUint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
}

type mapWallFrame struct {
	x, y          int32
	width, height int32
}

func writeMapWallFrame(region *ntype.MapRegionCorners, world *server.Server) mapWallFrame {
	bounds := mapWallBoundsInWorld_689580(world)
	if region != nil {
		regionBounds := MapRegionBoundsForCorners_428170(region)
		bounds.MinColumn = regionBounds.Min.X / wall.GridStep
		bounds.MaxColumn = regionBounds.Max.X / wall.GridStep
		bounds.MinRow = regionBounds.Min.Y / wall.GridStep
		bounds.MaxRow = regionBounds.Max.Y / wall.GridStep
	} else {
		bounds.MinRow, bounds.MinColumn = server.WallGridSize, server.WallGridSize
		bounds.MaxRow, bounds.MaxColumn = 0, 0
		mapWallSectionWorld(world).Walls.VisitMapWalls_410640(func(wallTile *server.Wall) {
			includeWallInMapBounds_42A0F0(wallTile, bounds)
		})
	}
	return mapWallFrame{
		x:      bounds.MinColumn,
		y:      bounds.MinRow,
		width:  bounds.MaxColumn - bounds.MinColumn + 1,
		height: bounds.MaxRow - bounds.MinRow + 1,
	}
}

type mapWallFrameStream interface {
	ReadOnly() bool
	ReadWriteU32(uint32) (uint32, error)
}

type mapWallGridStream interface {
	mapWallFrameStream
	mapWallByteWriter
	ReadWriteU16(uint16) (uint16, error)
	ReadU8() (byte, error)
}

func mapWallFrameIO(cf mapWallFrameStream, region *ntype.MapRegionCorners, sparse bool, world *server.Server) (frame mapWallFrame, offsetX, offsetY int32, err error) {
	reading := cf.ReadOnly()
	bounds := mapWallBoundsInWorld_689580(world)
	previousColumn, previousRow := bounds.MinColumn, bounds.MinRow
	if !reading {
		frame = writeMapWallFrame(region, world)
	}
	// GAME.EXE 00429C92 and 0042A256 transfer the live column and row
	// before transferring the two local dimensions.
	for _, field := range [...]*int32{&bounds.MinColumn, &bounds.MinRow, &frame.width, &frame.height} {
		raw, err := cf.ReadWriteU32(uint32(*field))
		if err != nil {
			if reading {
				bounds.MinColumn, bounds.MinRow = previousColumn, previousRow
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
			offsetX, offsetY = column-bounds.MinColumn, row-bounds.MinRow
		}
		bounds.MinColumn, bounds.MinRow = column, row
	}
	frame.x, frame.y = bounds.MinColumn, bounds.MinRow
	return frame, offsetX, offsetY, nil
}

func mapWallReadPosition(x, y int32, sparse bool, bounds *mapWallBoundsPE32) image.Point {
	if !sparse {
		x += bounds.MinColumn
		y += bounds.MinRow
	}
	return image.Pt(int(x), int(y))
}

func mapWallForRead(x, y int32, direction byte, mergeDirections, sparse bool, world *server.Server, bounds *mapWallBoundsPE32) *server.Wall {
	// GAME.EXE 00429F82 and 0042A4AC select the destination for each wall.
	staged := noxflags.HasGame(noxflags.GameMapGeneration)
	pos := mapWallReadPosition(x, y, sparse, bounds)
	var wallTile *server.Wall
	if staged {
		if node := mapStageWallInWorld_504290(int8(pos.X), int8(pos.Y), world); node != nil {
			wallTile = node.Wall
		}
	} else {
		grid := &mapWallSectionWorld(world).Walls
		wallTile = grid.GetWallAtGrid(pos)
		if wallTile == nil {
			// The dense reader reloads the origin before creating a missing wall.
			wallTile = grid.CreateAtGrid(mapWallReadPosition(x, y, sparse, bounds))
		} else if mergeDirections {
			direction = WallMergeDirections(wallTile.Direction, direction)
		}
	}
	if wallTile != nil {
		wallTile.Direction = direction
	}
	return wallTile
}

func applyLegacyWallVariation_42A650(wallTile *server.Wall, world *server.Server) bool {
	wallTile.Variation = 0
	if wallTile.Direction < 2 {
		wallTile.Variation = wallTile.GridX % 3
	}
	variant := (int(wallTile.WallFlags) >> 2) & 2
	definition := mapWallSectionWorld(world).Walls.DefinitionSlot_410D40(int(wallTile.TileIndex))
	if definition == nil || definition.Sprite(int(wallTile.Direction), int(wallTile.Variation), variant) == nil {
		wallTile.Variation = 0
		return false
	}
	return true
}

func readMapWall(cf mapWallGridStream, x, y int32, packedDirection byte, version int16, mergeDirections, sparse bool, world *server.Server, bounds *mapWallBoundsPE32) (err error) {
	wallTile := mapWallForRead(x, y, packedDirection&0x7f, mergeDirections, sparse, world, bounds)
	if wallTile == nil {
		pos := mapWallReadPosition(x, y, sparse, bounds)
		return fmt.Errorf("create map wall at (%d, %d)", pos.X, pos.Y)
	}
	if packedDirection&0x80 != 0 {
		wallTile.WallFlags |= wall.Flag8
	}
	zone := byte(1)
	omitLoadedZone := sparse && version == 6
	wallDefinitions := &mapWallSectionWorld(world).Walls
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
		return fmt.Errorf("map wall tile %d at (%d, %d) is outside the definition table", tileIndex, wallTile.GridX, wallTile.GridY)
	}
	wallTile.TileIndex = tileIndex
	if version >= 3 {
		if wallTile.Variation, err = cf.ReadU8(); err != nil {
			return err
		}
	} else {
		applyLegacyWallVariation_42A650(wallTile, world)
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

func mapWallZone(wallTile *server.Wall, fallbackZone byte, polygons mapPolygonTable) byte {
	point := [2]int32{wall.GridStep*int32(wallTile.GridX) + 11, wall.GridStep*int32(wallTile.GridY) + 11}
	polygon := polygons.findAt(&point, 0, false)
	if polygon == nil {
		polygon = polygons.findNear(&point, 10, 0)
	}
	if polygon == nil {
		return fallbackZone
	}
	return polygon.AudioZone
}

type mapWallByteWriter interface {
	WriteU8(byte) error
}

func writeMapWall(cf mapWallByteWriter, wallTile *server.Wall, sparse bool, polygons mapPolygonTable) error {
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
	if err := cf.WriteU8(mapWallZone(wallTile, fallbackZone, polygons)); err != nil {
		return err
	}
	var explored byte
	if !sparse || !noxflags.HasGame(noxflags.GameMapEditor) {
		explored = byte(wallTile.Explored)
	}
	return cf.WriteU8(explored)
}

func mapWallGridIO(cf mapWallGridStream, region *ntype.MapRegionCorners, version int16, sparse, mergeDirections bool, world *server.Server) error {
	frame, offsetX, offsetY, err := mapWallFrameIO(cf, region, sparse, world)
	if err != nil {
		return err
	}
	bounds := mapWallBoundsInWorld_689580(world)
	if cf.ReadOnly() {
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
				if err := readMapWall(cf, int32(x), int32(y), packedDirection, version, mergeDirections, true, world, bounds); err != nil {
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
					if err := readMapWall(cf, x, y, packedDirection, version, mergeDirections, false, world, bounds); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}

	grid := &mapWallSectionWorld(world).Walls
	magicWallTileIndex := mapMagicWallTileIndex_689590(world)
	polygons := mapPolygonsInWorld(world)
	// GAME.EXE 00429E61 and 0042A3E4 add the fixed dimensions to the
	// current origin when checking the next cell and when starting each row.
	for y := bounds.MinRow; y <= bounds.MinRow+frame.height; y++ {
		for x := bounds.MinColumn; x <= bounds.MinColumn+frame.width; x++ {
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
			if err := writeMapWall(cf, wallTile, sparse, polygons); err != nil {
				return err
			}
		}
	}
	if sparse {
		return cf.WriteU8(0xff)
	}
	return nil
}

// ReadWriteMapWallGrid_429B20 transfers the wall grid and uses the selected
// world's wall definitions. GAME.EXE PE32 file offset 0x029B20.
func ReadWriteMapWallGrid_429B20(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("wall map requires an open crypt file")
		}
	}
	return transferMapWallGrid(cf, region, world)
}

func transferMapWallGrid(cf mapWallGridStream, region *ntype.MapRegionCorners, world *server.Server) error {
	// The sparse reader snapshots the transfer flags before the version word.
	mergeDirections := mapTransferMergesWalls()
	magicWallTileIndex := mapMagicWallTileIndex_689590(world)
	if *magicWallTileIndex == 0 {
		*magicWallTileIndex = byte(mapWallSectionWorld(world).Walls.DefIndByName("MagicWallSystemUseOnly"))
	}
	tagged := mapTaggedWallCountersInWorld_68956C(world)
	tagged.NextSecretID = 0
	tagged.NextBreakableID = 0
	version, err := cf.ReadWriteU16(7)
	if err != nil {
		return err
	}
	if int16(version) > 7 {
		return fmt.Errorf("unsupported wall map version %d", version)
	}
	if int16(version) < 6 {
		return transferDenseMapWallGrid_42A150(cf, region, int16(version), world)
	}
	return mapWallGridIO(cf, region, int16(version), true, mergeDirections, world)
}

func transferDenseMapWallGrid_42A150(cf mapWallGridStream, region *ntype.MapRegionCorners, version int16, world *server.Server) error {
	// Legacy dense transfer snapshots the flags after reading the version word.
	return mapWallGridIO(cf, region, version, false, mapTransferMergesWalls(), world)
}

func mapTransferMergesWalls() bool {
	return memmap.Uint32(0x5D4594, mapTransferFlagsOffset_68902C)&1 != 0
}
