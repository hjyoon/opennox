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

const (
	mapWallMinXOffset_689584           = 741360
	mapWallMinYOffset_68958C           = 741368
	mapMagicWallTileIndexOffset_689590 = 741372
)

type mapWallFrame struct {
	x, y          int32
	width, height int32
}

func writeMapWallFrame(region *ntype.MapRegionCorners) mapWallFrame {
	minX, minY := memmap.PtrUint32(0x5D4594, mapWallMinXOffset_689584), memmap.PtrUint32(0x5D4594, mapWallMinYOffset_68958C)
	maxX := &legacyAddressableWords.mapWallMaxX_689580
	maxY := &legacyAddressableWords.mapWallMaxY_689588
	if region != nil {
		bounds := MapRegionBoundsForCorners_428170(region)
		*minX, *minY = uint32(bounds.Min.X/wall.GridStep), uint32(bounds.Min.Y/wall.GridStep)
		*maxX, *maxY = uint32(bounds.Max.X/wall.GridStep), uint32(bounds.Max.Y/wall.GridStep)
	} else {
		*minX, *minY = server.WallGridSize, server.WallGridSize
		*maxX, *maxY = 0, 0
		GetServer().S().Walls.EachMapWall_410640(func(wallTile *server.Wall) bool {
			includeWallInMapBounds_42A0F0(wallTile, minX, maxX, minY, maxY)
			return true
		})
	}
	return mapWallFrame{int32(*minX), int32(*minY), int32(*maxX - *minX + 1), int32(*maxY - *minY + 1)}
}

func mapWallFrameIO(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) (frame mapWallFrame, offsetX, offsetY int32, err error) {
	if !cf.ReadOnly() {
		frame = writeMapWallFrame(region)
	}
	for _, field := range [...]*int32{&frame.x, &frame.y, &frame.width, &frame.height} {
		raw, err := cf.ReadWriteU32(uint32(*field))
		if err != nil {
			return frame, 0, 0, err
		}
		*field = int32(raw)
	}
	if cf.ReadOnly() {
		if region != nil {
			bounds := MapRegionBoundsForCorners_428170(region)
			x, y := bounds.Min.X/wall.GridStep, bounds.Min.Y/wall.GridStep
			offsetX, offsetY = x-frame.x, y-frame.y
			frame.x, frame.y = x, y
		}
		*memmap.PtrInt32(0x5D4594, mapWallMinXOffset_689584) = frame.x
		*memmap.PtrInt32(0x5D4594, mapWallMinYOffset_68958C) = frame.y
	}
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
	if GetServer().S().Walls.DefByInd(int(wallTile.TileIndex)).Sprite(int(wallTile.Direction), int(wallTile.Variation), variant) == nil {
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
	if version < 2 {
		wallTile.TileIndex = 0
		wallTile.Health = GetServer().S().Walls.DefByInd(0).Health
		wallTile.AudioZoneWord = wallTile.AudioZoneWord&0xff00 | uint16(zone)
		return nil
	}
	if wallTile.TileIndex, err = cf.ReadU8(); err != nil {
		return err
	}
	if version >= 3 {
		if wallTile.Variation, err = cf.ReadU8(); err != nil {
			return err
		}
	} else {
		applyLegacyWallVariation_42A650(wallTile)
	}
	if mergeDirections && wallTile.Variation >= GetServer().S().Walls.DefByInd(int(wallTile.TileIndex)).Variations(int(wallTile.Direction), 0) {
		wallTile.Variation = 0
	}
	wallTile.Health = GetServer().S().Walls.DefByInd(int(wallTile.TileIndex)).Health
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

func writeMapWall(cf *cryptfile.CryptFile, wallTile *server.Wall, sparse bool) error {
	explored, fallbackZone := byte(wallTile.Explored), byte(1)
	if sparse {
		if err := cf.WriteU8(wallTile.GridX); err != nil {
			return err
		}
		if err := cf.WriteU8(wallTile.GridY); err != nil {
			return err
		}
		fallbackZone = 100
		if noxflags.HasGame(noxflags.GameMapEditor) {
			explored = 0
		}
	}
	// Each legacy byte is transferred separately because the map CRC follows
	// the original transfer boundaries. The direction is stored as a byte.
	for _, value := range [...]byte{wallTile.Direction, wallTile.TileIndex, wallTile.Variation} {
		if err := cf.WriteU8(value); err != nil {
			return err
		}
	}
	if err := cf.WriteU8(mapWallZone(wallTile, fallbackZone)); err != nil {
		return err
	}
	return cf.WriteU8(explored)
}

func mapWallGridIO(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, version int16, sparse bool) error {
	frame, offsetX, offsetY, err := mapWallFrameIO(cf, region)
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
	magicWallTileIndex := memmap.Uint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
	for y := frame.y; y <= frame.y+frame.height; y++ {
		for x := frame.x; x <= frame.x+frame.width; x++ {
			wallTile := grid.GetWallAtGrid(image.Pt(int(x), int(y)))
			if wallTile != nil && region != nil && !mapWallRegionContains_427F30(wall.GridStep*x, wall.GridStep*y, region) {
				wallTile = nil
			}
			if sparse {
				if wallTile == nil || wallTile.TileIndex == magicWallTileIndex {
					continue
				}
			} else if wallTile == nil || wallTile.Direction == 0xff {
				if err := cf.WriteU8(0xff); err != nil {
					return err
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
