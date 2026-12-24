package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	floorMapSparseVersion = 4
	floorMapUpperLayer    = 1
	floorMapLowerLayer    = 2
	floorMapUpperPosition = 0x8000
	floorMapLowerPosition = 0x0080
	floorMapEndPosition   = 0xffff
)

type floorMapHeader struct {
	firstColumn int32 // Serialized +0x00.
	firstRow    int32 // Serialized +0x04.
	columnCount int32 // Serialized +0x08.
	rowCount    int32 // Serialized +0x0C.
}

type floorMapGrid [][]worldTileCell411160

func liveFloorMapGrid() floorMapGrid {
	if worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return nil
	}
	grid := make(floorMapGrid, worldTileCapacity)
	for column, cells := range unsafe.Slice((**worldTileCell411160)(worldOwnerStorage.floorTileRows_85B7C0), worldTileCapacity) {
		if cells != nil {
			grid[column] = unsafe.Slice(cells, worldTileCapacity)
		}
	}
	return grid
}

func floorMapGridInWorld(world *server.Server) floorMapGrid {
	if world != nil {
		return floorMapGrid(world.Floor.Columns())
	}
	return liveFloorMapGrid()
}

func (grid floorMapGrid) cell(x, y int32) *worldTileCell411160 {
	if x < 0 || y < 0 || int(x) >= len(grid) || int(y) >= len(grid[x]) {
		return nil
	}
	return &grid[x][y]
}

// occupiedBounds_422297 scans the complete layer flag byte in each cell.
func (grid floorMapGrid) occupiedBounds_422297() (firstColumn, firstRow, lastColumn, lastRow int32) {
	firstColumn, firstRow, lastColumn, lastRow = int32(len(grid)), int32(len(grid)), -1, -1
	for column, cells := range grid {
		for row, tile := range cells[:len(grid)] {
			if tile.LayerFlags != 0 {
				firstColumn = min(firstColumn, int32(column))
				lastColumn = max(lastColumn, int32(column))
				firstRow = min(firstRow, int32(row))
				lastRow = max(lastRow, int32(row))
			}
		}
	}
	return
}

// clearLayerFlags_4227B6 leaves the neighboring PE32 cell fields intact.
func (grid floorMapGrid) clearLayerFlags_4227B6() {
	for _, cells := range grid {
		column := cells[:len(grid)]
		for y := range column {
			column[y].LayerFlags = 0
		}
	}
}

func (grid floorMapGrid) writeBounds(region *ntype.MapRegionCorners) (firstColumn, firstRow, lastColumn, lastRow int32) {
	if region == nil {
		return grid.occupiedBounds_422297()
	}
	bounds := MapRegionBoundsForCorners_428170(region)
	return bounds.Min.X / wall.GridStep, bounds.Min.Y / wall.GridStep, bounds.Max.X / wall.GridStep, bounds.Max.Y / wall.GridStep
}

func floorGridLayerIO(cf *cryptfile.CryptFile, tile *worldTileCell411160, layer byte, dense bool, world *server.Server) error {
	if cf.ReadOnly() {
		tile.LayerFlags |= layer
	}
	if layer == floorMapUpperLayer {
		return transferFloorLayer_422A40(cf, &tile.Upper, &tile.UpperEdges, dense, world)
	}
	return transferFloorLayer_422A40(cf, &tile.Lower, &tile.LowerEdges, dense, world)
}

func floorCellFromRegionPosition_4228E1(regionColumn, regionRow int32) (column, row int32, layer byte) {
	if regionRow&1 != 0 {
		return (wall.GridStep*regionColumn - wall.GridStep) / (2 * wall.GridStep),
			(wall.GridStep*regionRow + wall.GridStep) / (2 * wall.GridStep), floorMapUpperLayer
	}
	return wall.GridStep * regionColumn / (2 * wall.GridStep), wall.GridStep * regionRow / (2 * wall.GridStep), floorMapLowerLayer
}

func readFloorRegionLayer(cf *cryptfile.CryptFile, grid floorMapGrid, regionColumn, regionRow int32, dense bool, world *server.Server) error {
	column, row, layer := floorCellFromRegionPosition_4228E1(regionColumn, regionRow)
	if noxflags.HasGame(noxflags.GameMapGeneration) {
		entry := mapStageFloorTile5040A0(column, row, layer)
		if entry == nil || entry.layer == nil {
			return fmt.Errorf("allocate floor layer %d at (%d, %d)", layer, column, row)
		}
		// The archive staging list returns its nodes through FreeMapgenTileList503F40.
		return transferFloorLayer_422A40(cf, &entry.layer.fields, &entry.layer.subtiles, dense, nil)
	}
	tile := grid.cell(column, row)
	if tile == nil {
		return fmt.Errorf("floor region tile (%d, %d) is outside the grid", column, row)
	}
	return floorGridLayerIO(cf, tile, layer, dense, world)
}

// The version-4 and version-3 readers share the four DWORD transfers
// beginning at GAME.EXE 004226FE and 0042313F.
func readFloorMapHeader(cf *cryptfile.CryptFile) (floorMapHeader, error) {
	var header floorMapHeader
	for _, field := range [...]*int32{&header.firstColumn, &header.firstRow, &header.columnCount, &header.rowCount} {
		raw, err := cf.ReadU32()
		if err != nil {
			return header, err
		}
		*field = int32(raw)
	}
	return header, nil
}

func writeFloorMapHeader_422447(cf *cryptfile.CryptFile, firstColumn, firstRow, lastColumn, lastRow int32) error {
	for _, value := range [...]int32{firstColumn, firstRow, lastColumn - firstColumn + 1, lastRow - firstRow + 1} {
		if err := cf.WriteU32(uint32(value)); err != nil {
			return err
		}
	}
	return nil
}

func readSparseFloorMap_4226FE(cf *cryptfile.CryptFile, grid floorMapGrid, region *ntype.MapRegionCorners, world *server.Server) error {
	header, err := readFloorMapHeader(cf)
	if err != nil {
		return err
	}
	var columnDelta, rowDelta int32
	if region != nil {
		bounds := MapRegionBoundsForCorners_428170(region)
		columnDelta = bounds.Min.X/wall.GridStep - header.firstColumn
		rowDelta = bounds.Min.Y/wall.GridStep - header.firstRow
	} else {
		grid.clearLayerFlags_4227B6()
	}

	for {
		position, err := cf.ReadU16()
		if err != nil || position == floorMapEndPosition {
			return err
		}
		if region != nil {
			column, row := columnDelta+int32(position>>8), rowDelta+int32(byte(position))
			if err := readFloorRegionLayer(cf, grid, column, row, false, world); err != nil {
				return err
			}
			continue
		}
		upper, lower := position&floorMapUpperPosition != 0, position&floorMapLowerPosition != 0
		if !upper && !lower {
			continue
		}
		column, row := int32(position>>8&0x7f), int32(position&0x7f)
		tile := grid.cell(column, row)
		if tile == nil {
			return fmt.Errorf("floor tile (%d, %d) is outside the grid", column, row)
		}
		if upper {
			if err := floorGridLayerIO(cf, tile, floorMapUpperLayer, false, world); err != nil {
				return err
			}
		}
		if lower {
			if err := floorGridLayerIO(cf, tile, floorMapLowerLayer, false, world); err != nil {
				return err
			}
		}
	}
}

func floorRegionTileForWrite(grid floorMapGrid, region *ntype.MapRegionCorners, regionColumn, regionRow int32) (*worldTileCell411160, byte) {
	if (regionColumn+regionRow)&1 != 0 {
		return nil, 0
	}
	column, row, layer := floorCellFromRegionPosition_4228E1(regionColumn, regionRow)
	tile := grid.cell(column, row)
	if tile == nil || byte(tile.LayerFlags)&layer == 0 ||
		!mapWallRegionContains_427F30(wall.GridStep*regionColumn+11, wall.GridStep*regionRow+34, region) {
		return nil, 0
	}
	return tile, layer
}

func writeSparseFloorRegionCell_4225AE(cf *cryptfile.CryptFile, grid floorMapGrid, region *ntype.MapRegionCorners, column, row int32) error {
	tile, layer := floorRegionTileForWrite(grid, region, column, row)
	if tile == nil {
		return nil
	}
	if err := cf.WriteU16(uint16(byte(column))<<8 | uint16(row)); err != nil {
		return err
	}
	return floorGridLayerIO(cf, tile, layer, false, nil)
}

func writeSparseFloorCell_4224B2(cf *cryptfile.CryptFile, grid floorMapGrid, column, row int32) error {
	tile := grid.cell(column, row)
	if tile == nil || tile.LayerFlags&(floorMapUpperLayer|floorMapLowerLayer) == 0 {
		return nil
	}
	layerFlags := tile.LayerFlags
	position := uint16(column)<<8 | uint16(byte(row))
	if layerFlags&floorMapUpperLayer != 0 {
		position |= floorMapUpperPosition
	}
	if layerFlags&floorMapLowerLayer != 0 {
		position |= floorMapLowerPosition
	}
	if err := cf.WriteU16(position); err != nil {
		return err
	}
	if layerFlags&floorMapUpperLayer != 0 {
		if err := floorGridLayerIO(cf, tile, floorMapUpperLayer, false, nil); err != nil {
			return err
		}
	}
	if layerFlags&floorMapLowerLayer != 0 {
		return floorGridLayerIO(cf, tile, floorMapLowerLayer, false, nil)
	}
	return nil
}

func writeSparseFloorMap_42228B(cf *cryptfile.CryptFile, grid floorMapGrid, region *ntype.MapRegionCorners) error {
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
				if err := writeSparseFloorRegionCell_4225AE(cf, grid, region, column, row); err != nil {
					return err
				}
			} else if err := writeSparseFloorCell_4224B2(cf, grid, column, row); err != nil {
				return err
			}
		}
	}
	return cf.WriteU16(floorMapEndPosition)
}

func transferMapFloor_422230(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, versionOnly bool, world *server.Server) error {
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("floor map requires an open crypt file")
		}
	}
	version, err := cf.ReadWriteU16(floorMapSparseVersion)
	if err != nil {
		return err
	}
	if version < floorMapDenseVersion || version > floorMapSparseVersion {
		return fmt.Errorf("unsupported floor map version %d", version)
	}
	grid := floorMapGridInWorld(world)
	if cf.ReadOnly() {
		floorCache.valid = false
		if versionOnly {
			grid.clearLayerFlags_4227B6()
			return nil
		}
	}
	if version == floorMapDenseVersion {
		return transferDenseFloorMap_422C10(cf, grid, region, world)
	}
	if cf.ReadOnly() {
		return readSparseFloorMap_4226FE(cf, grid, region, world)
	}
	return writeSparseFloorMap_42228B(cf, grid, region)
}

// ReadWriteMapFloor_422230 transfers the complete map or a selected region.
// GAME.EXE PE32 file offset 0x22230.
func ReadWriteMapFloor_422230(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapFloorInWorld_422230(cf, region, nil)
}

func ReadWriteMapFloorInWorld_422230(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	return transferMapFloor_422230(cf, region, false, world)
}

// ReadEmptyFloorMap_422230 handles the two-byte whole-map output of the
// original empty-grid writer without reading into the next section.
func ReadEmptyFloorMap_422230(cf *cryptfile.CryptFile, world *server.Server) error {
	return transferMapFloor_422230(cf, nil, true, world)
}

// Deprecated: Use ReadWriteMapFloor_422230.
func Nox_server_mapRWFloorMap_422230(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapFloor_422230(cf, region)
}
