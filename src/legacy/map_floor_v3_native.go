package legacy

import (
	"fmt"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const floorMapDenseVersion = 3

func readDenseFloorMap_42313F(cf *cryptfile.CryptFile, grid floorMapGrid, region *ntype.MapRegionCorners, world *server.Server) error {
	header, err := readFloorMapHeader(cf)
	if err != nil {
		return err
	}
	firstColumn, firstRow := header.firstColumn, header.firstRow
	if region == nil {
		grid.clearLayerFlags_4227B6()
	} else {
		bounds := MapRegionBoundsForCorners_428170(region)
		firstColumn, firstRow = bounds.Min.X/wall.GridStep, bounds.Min.Y/wall.GridStep
	}
	for row := firstRow; row < firstRow+header.rowCount; row++ {
		for column := firstColumn; column < firstColumn+header.columnCount; column++ {
			layerFlags, err := cf.ReadU8()
			if err != nil {
				return err
			}
			if region != nil {
				if layerFlags != 0 {
					if err := readFloorRegionLayer(cf, grid, column, row, true, world); err != nil {
						return err
					}
				}
				continue
			}
			tile := grid.cell(column, row)
			if tile == nil {
				return fmt.Errorf("floor tile (%d, %d) is outside the grid", column, row)
			}
			tile.LayerFlags = layerFlags
			for _, layer := range [...]byte{floorMapUpperLayer, floorMapLowerLayer} {
				if layerFlags&layer != 0 {
					if err := floorGridLayerIO(cf, tile, layer, true, world); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func writeDenseFloorMap_422C36(cf *cryptfile.CryptFile, grid floorMapGrid, region *ntype.MapRegionCorners) error {
	firstColumn, firstRow, lastColumn, lastRow := grid.writeBounds(region)
	if region == nil && (lastColumn < 0 || lastRow < 0) {
		return nil
	}
	if err := writeFloorMapHeader_422447(cf, firstColumn, firstRow, lastColumn, lastRow); err != nil {
		return err
	}
	for row := firstRow; row <= lastRow; row++ {
		for column := firstColumn; column <= lastColumn; column++ {
			if region != nil {
				tile, layer := floorRegionTileForWrite(grid, region, column, row)
				if err := cf.WriteU8(byte(bool2int(tile != nil))); err != nil {
					return err
				}
				if tile != nil {
					if err := floorGridLayerIO(cf, tile, layer, true, nil); err != nil {
						return err
					}
				}
				continue
			}
			tile := grid.cell(column, row)
			if err := cf.WriteU8(tile.LayerFlags); err != nil {
				return err
			}
			for _, layer := range [...]byte{floorMapUpperLayer, floorMapLowerLayer} {
				if tile.LayerFlags&layer != 0 {
					if err := floorGridLayerIO(cf, tile, layer, true, nil); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// transferDenseFloorMap_422C10 is the version-3 delegate. GAME.EXE PE32 file offset 0x22C10.
func transferDenseFloorMap_422C10(cf *cryptfile.CryptFile, grid floorMapGrid, region *ntype.MapRegionCorners, world *server.Server) error {
	if cf.ReadOnly() {
		return readDenseFloorMap_42313F(cf, grid, region, world)
	}
	return writeDenseFloorMap_422C36(cf, grid, region)
}
