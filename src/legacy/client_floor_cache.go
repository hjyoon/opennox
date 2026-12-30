package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

const (
	floorGridStep        = 46
	floorHalfGridStep    = floorGridStep / 2
	floorCellOriginInset = 11
)

const (
	drawnFloorTileFlagsOffset_85B4E0 = 0x85B4E0 - 0x85B3FC // GAME.EXE 00481EA8 marks the tile drawn.
	usedFloorEdgeFlagsOffset_83C8E0  = 0x83C8E0 - 0x5D4594 // GAME.EXE 00481966 marks use before pixel lookup.
)

type floorDrawIdentities struct {
	texturedTile, texturedEdge, solidTile, noEdge unsafe.Pointer
}

var (
	floorForeignTileDraw func(unsafe.Pointer, *image.Point, noxrender.ImageHandle, uint16)
	floorForeignEdgeDraw func(unsafe.Pointer, *image.Point, *tileListNativeNode411350)
	floorTileDraw_5ACD3C = TexturedFloorTileDrawAddress_4815E0()
	floorEdgeDraw_5ACD40 = TexturedFloorEdgeDrawAddress_481900()
	floorCache           floorFrameCache
)

type floorCellBounds struct {
	left, top, right, bottom int32 // Right and bottom are exclusive.
}

func (cells floorCellBounds) hasTiles() bool {
	return cells.left >= 0 && cells.top >= 0 && cells.left < cells.right && cells.top < cells.bottom
}

type floorFrameCache struct {
	world               *server.Server
	bag                 *noxrender.RenderSprites
	cells               floorCellBounds
	valid               bool
	complete            bool // All required tile images were available.
	active              bool // Sprite stamps are recorded for this frame.
	previousRaster      []byte
	stampSpans          []floorStampSpan
	terrainBeforeStamps []byte
}

type floorRenderResources struct {
	tiles []server.TileDef
	edges floorEdgeCatalog
	bag   *noxrender.RenderSprites
}

func floorRenderResourcesForWorld(world *server.Server, bag *noxrender.RenderSprites) floorRenderResources {
	return floorRenderResources{
		tiles: floorTileDefinitionsInWorld(world).Active(),
		edges: floorEdgeCatalogInWorld(world),
		bag:   bag,
	}
}

func invalidateFloorFrameResources(world *server.Server) {
	if floorCache.world == world {
		floorCache.valid = false
	}
}

type floorStampSpan struct{ start, end int }
type floorPartRun struct{ first, end int }

func TexturedFloorTileDrawAddress_4815E0() unsafe.Pointer { return floorDrawIDs.texturedTile }
func TexturedFloorEdgeDrawAddress_481900() unsafe.Pointer { return floorDrawIDs.texturedEdge }
func SolidFloorTileDrawAddress_481770() unsafe.Pointer    { return floorDrawIDs.solidTile }

// NoFloorEdgeDrawAddress_481BE0 returns the callback selected for solid
// floors at GAME.EXE 00481452. Its PE32 file offset is 0x081BE0.
func NoFloorEdgeDrawAddress_481BE0() unsafe.Pointer { return floorDrawIDs.noEdge }

// Deprecated: use NoFloorEdgeDrawAddress_481BE0 for the stock address.
func NoFloorEdgeDrawAddress_4818F0() unsafe.Pointer { return NoFloorEdgeDrawAddress_481BE0() }

func SetFloorTileDraw_5ACD3C(draw unsafe.Pointer) {
	floorCache.valid = false
	floorTileDraw_5ACD3C = draw
}

func SetFloorEdgeDraw_5ACD40(draw unsafe.Pointer) {
	floorCache.valid = false
	floorEdgeDraw_5ACD40 = draw
}

// drawFloorTileEdges_481BF0 walks the edge list at PE32 node offset 0x10.
// GAME.EXE PE32 file offset 0x081BF0.
func drawFloorTileEdges_481BF0(resources *floorRenderResources, tilePosition *image.Point, edges *tileListNativeNode411350) {
	for edge := edges; edge != nil; edge = edge.Next {
		switch drawEdge := floorEdgeDraw_5ACD40; drawEdge {
		case nil, NoFloorEdgeDrawAddress_481BE0():
			return
		case TexturedFloorEdgeDrawAddress_481900():
			drawTexturedFloorEdge_481900(resources, tilePosition, edge)
		default:
			floorForeignEdgeDraw(drawEdge, tilePosition, edge)
		}
	}
}

// drawFloorCellLayer_482800 selects and paints one tile variant followed by
// its edges. GAME.EXE PE32 file offsets 0x082800 and 0x08286A.
func drawFloorCellLayer_482800(resources *floorRenderResources, tilePosition *image.Point, tileIndex uint16, variantIndex int32, edges *tileListNativeNode411350) {
	if int(tileIndex) >= len(resources.tiles) {
		floorCache.complete = false
		return
	}
	tile := &resources.tiles[tileIndex]
	imageIndex := int(variantIndex) + int(tile.ImageIndexOffset)
	if tile.ImageReferences == nil || imageIndex < 0 {
		floorCache.complete = false
		return
	}
	imageHandle := floorImageHandleAt(tile.ImageReferences, imageIndex)
	switch drawTile := floorTileDraw_5ACD3C; drawTile {
	case nil:
		return
	case TexturedFloorTileDrawAddress_4815E0():
		if !drawTexturedFloorTile_4815E0(tilePosition, floorImagePixels(resources.bag, imageHandle)) {
			floorCache.complete = false
		}
	case SolidFloorTileDrawAddress_481770():
		drawSolidFloorTile_481770(tilePosition, tile)
	default:
		floorForeignTileDraw(drawTile, tilePosition, imageHandle, tileIndex)
	}
	*memmap.PtrUint32(0x85B3FC, drawnFloorTileFlagsOffset_85B4E0+4*uintptr(tileIndex)) = 1
	drawFloorTileEdges_481BF0(resources, tilePosition, edges)
}

// drawFloorCell_4827EF renders the lower layer before the upper layer, using
// the 23-pixel stagger along each axis. GAME.EXE PE32 file offset 0x0827EF.
func drawFloorCell_4827EF(resources *floorRenderResources, cell *worldTileCell411160, cellWorldX, cellWorldY int32) {
	if cell.LayerFlags&2 != 0 {
		lowerPosition := image.Pt(int(cellWorldX), int(cellWorldY+floorHalfGridStep))
		drawFloorCellLayer_482800(resources, &lowerPosition, uint16(cell.Lower.TileIndex), cell.Lower.TileVariant, cell.LowerEdges)
	}
	if cell.LayerFlags&1 != 0 {
		upperPosition := image.Pt(int(cellWorldX+floorHalfGridStep), int(cellWorldY))
		drawFloorCellLayer_482800(resources, &upperPosition, uint16(cell.Upper.TileIndex), cell.Upper.TileVariant, cell.UpperEdges)
	}
}

// drawFloorTileColumns_4827DF walks the requested columns of a row.
// GAME.EXE PE32 file offset 0x0827DF.
func drawFloorTileColumns_4827DF(resources *floorRenderResources, grid floorMapGrid, firstColumn, endColumn, row int32) {
	cellWorldY := floorGridStep*row - floorCellOriginInset
	for column := firstColumn; column < endColumn; column++ {
		cellWorldX := floorGridStep*column - floorCellOriginInset
		drawFloorCell_4827EF(resources, &grid[column][row], cellWorldX, cellWorldY)
	}
}

// setFloorBufferOrigin_482772 stores the first cached column and row and
// their world coordinates. GAME.EXE PE32 file offset 0x082772.
func setFloorBufferOrigin_482772(firstColumn, firstRow int32) {
	legacyWords.floorBufferCellLeft_973CC0, legacyWords.floorBufferCellTop_973CC4 = legacyUint32(firstColumn), legacyUint32(firstRow)
	legacyWords.floorBufferWorldX_973CB8 = legacyUint32(floorGridStep*firstColumn - floorCellOriginInset)
	legacyWords.floorBufferWorldY_973CBC = legacyUint32(floorGridStep*firstRow - floorCellOriginInset)
}

// floorVisibleCellBounds_482577 derives the cache bounds from the viewport
// displacement, with one extra cell above and a reserved column on the right.
// GAME.EXE PE32 file offsets 0x082577 and 0x0826AA.
func floorVisibleCellBounds_482577(viewport *noxrender.Viewport, columns, rows, mapCapacity int32) floorCellBounds {
	lastCell := mapCapacity - 1
	worldOrigin := viewport.ToWorldPos(image.Point{})
	var cells floorCellBounds
	cells.left = max(0, (int32(worldOrigin.X)-floorCellOriginInset)/floorGridStep)
	cells.top = max(0, (int32(worldOrigin.Y)-floorCellOriginInset)/floorGridStep-1)
	cells.right, cells.bottom = cells.left+columns-1, cells.top+rows
	if cells.right > lastCell {
		cells.left, cells.right = lastCell-columns, lastCell
	}
	if cells.bottom > lastCell {
		cells.top, cells.bottom = lastCell-rows, lastCell
	}
	return cells
}

func floorTileNeedsTextures_482634(tiles []server.TileDef, tileIndex int32) bool {
	return uint(tileIndex) < uint(len(tiles)) && tiles[tileIndex].TextureFlags&1 != 0
}

func CanDrawFloorAtViewportCenter_475A67(viewport *noxrender.Viewport) int {
	return CanDrawFloorAtViewportCenterInWorld_475A67(viewport, nil)
}

// CanDrawFloorAtViewportCenterInWorld_475A67 probes the map used by the view.
// The legacy entry uses the active map when no world is supplied.
func CanDrawFloorAtViewportCenterInWorld_475A67(viewport *noxrender.Viewport, world *server.Server) int {
	if noxflags.HasEngine(noxflags.EngineNoFloorRendering) {
		return 0
	}
	center := floorProbePoint_475A7B(viewport.World.Max)
	if world == nil {
		world = activeFloorWorld()
	}
	tileIndex := tileFromPointInWorld411160(&center, world)
	return bool2int(tileIndex != 255 && tileIndex != -1)
}

// floorProbePoint_475A7B stores the signed camera coordinates using the
// original startup x87 rounding mode before calling the floor tile lookup.
func floorProbePoint_475A7B(center image.Point) types.Pointf {
	return types.Ptf(
		legacycrt.Float32TowardZero(float64(int32(center.X))),
		legacycrt.Float32TowardZero(float64(int32(center.Y))),
	)
}

// VisibleFloorRequiresTextures_482570 checks the active layers in cache order.
// GAME.EXE tests the tile definition's PE32 byte at 0x3A and enters at 0x082570.
func VisibleFloorRequiresTextures_482570(viewport *noxrender.Viewport) int {
	return VisibleFloorRequiresTexturesInWorld_482570(viewport, nil)
}

func VisibleFloorRequiresTexturesInWorld_482570(viewport *noxrender.Viewport, world *server.Server) int {
	if viewport == nil {
		return 0
	}
	grid := floorMapGridInWorld(world)
	if grid == nil {
		return 0
	}
	tiles := floorTileDefinitionsInWorld(world).Active()
	cells := floorVisibleCellBounds_482577(viewport, int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4), worldTileCapacity411160())
	for row := max(0, cells.top); row < cells.bottom; row++ {
		for column := max(0, cells.left); column < cells.right; column++ {
			cell := &grid[column][row]
			if (cell.LayerFlags&1 != 0 && floorTileNeedsTextures_482634(tiles, cell.Upper.TileIndex)) ||
				(cell.LayerFlags&2 != 0 && floorTileNeedsTextures_482634(tiles, cell.Lower.TileIndex)) {
				return 1
			}
		}
	}
	return 0
}

// RedrawFloorBuffer_4826A0 resets the ring offsets, stamp pass and draw flags
// before repainting the cache. GAME.EXE PE32 file offset 0x0826A0.
func RedrawFloorBuffer_4826A0(viewport *noxrender.Viewport) {
	floorCache.valid = false
	if viewport == nil {
		return
	}
	resources := floorRenderResourcesForWorld(nil, nil)
	redrawFloorBuffer_4826A0(viewport, liveFloorMapGrid(), &resources)
}

func redrawFloorBuffer_4826A0(viewport *noxrender.Viewport, grid floorMapGrid, resources *floorRenderResources) {
	floorCache.valid = false
	if grid == nil {
		return
	}
	legacyWords.floorBufferWrapX_973CC8, legacyWords.floorBufferWrapY_973CCC = 0, 0
	ResetFloorStampPass_481410()
	clear(memmap.PtrT[[176]uint32](0x85B3FC, drawnFloorTileFlagsOffset_85B4E0)[:])
	clear(memmap.PtrT[[64]uint32](0x5D4594, usedFloorEdgeFlagsOffset_83C8E0)[:])

	cells := floorVisibleCellBounds_482577(viewport, int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4), worldTileCapacity411160())
	if !cells.hasTiles() {
		return
	}
	setFloorBufferOrigin_482772(cells.left, cells.top)
	floorCache.complete = true
	for row := cells.top; row < cells.bottom; row++ {
		drawFloorTileColumns_4827DF(resources, grid, cells.left, cells.right, row)
	}
}

// Copy the painted diamonds in the overlap to their new screen-relative
// positions. Gaps keep their previous screen-relative pixels, as in a redraw.
func retainFloorOverlap(grid floorMapGrid, buffer []byte, stride int, cells, previousCells floorCellBounds, columnDelta, rowDelta int32) {
	floorCache.previousRaster = append(floorCache.previousRaster[:0], buffer...)
	previousPixels := floorCache.previousRaster
	keepLeft, keepRight := max(cells.left, previousCells.left), min(cells.right, previousCells.right)
	keepTop, keepBottom := max(cells.top, previousCells.top), min(cells.bottom, previousCells.bottom)
	firstColumnByteOffset := int(keepLeft-cells.left) * floorGridStep * 2
	previousColumnOffset := int(columnDelta) * floorGridStep * 2
	previousRowOffset := int(rowDelta) * floorGridStep * stride
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	var rowStarts [floorGridStep]int
	for row := range rowStarts {
		rowStarts[row] = int(binary.LittleEndian.Uint32(tables[FloorTileRowStartXOffset_973DA0+4*row:])) * 2
	}
	var storage [worldTileCapacity]floorPartRun
	for row := cells.top; row < cells.bottom; row++ {
		rowAbove := row - 1
		if row == cells.top {
			rowAbove = cells.bottom - 1 // The lower diamond wraps to the first scanlines.
		}
		for half, lowerLayerRow := range [2]int32{rowAbove, row} {
			runs := storage[:0]
			first := -1
			for column := keepLeft; column < keepRight; column++ {
				upperPainted := row >= keepTop && row < keepBottom && grid[column][row].LayerFlags&1 != 0
				lowerPainted := lowerLayerRow >= keepTop && lowerLayerRow < keepBottom && grid[column][lowerLayerRow].LayerFlags&2 != 0
				// The lower and upper diamond parts alternate across each scanline.
				for part, painted := range [2]bool{lowerPainted, upperPainted} {
					index := 2*int(column-keepLeft) + part
					if painted && first < 0 {
						first = index
					} else if !painted && first >= 0 {
						runs = append(runs, floorPartRun{first: first, end: index})
						first = -1
					}
				}
			}
			if first >= 0 {
				runs = append(runs, floorPartRun{first: first, end: 2 * int(keepRight-keepLeft)})
			}
			for line := range floorHalfGridStep {
				rowOffset := (int(row-cells.top)*floorGridStep + half*floorHalfGridStep + line) * stride
				sourceOffset := floorBufferIndex(rowOffset+previousRowOffset, len(buffer)) + previousColumnOffset
				starts := [2]int{
					firstColumnByteOffset + rowStarts[(1-half)*floorHalfGridStep+line],
					firstColumnByteOffset + floorHalfGridStep*2 + rowStarts[half*floorHalfGridStep+line],
				}
				for _, run := range runs {
					first := starts[run.first%2] + (run.first/2)*floorGridStep*2
					end := starts[run.end%2] + (run.end/2)*floorGridStep*2
					copy(buffer[rowOffset+first:rowOffset+end], previousPixels[sourceOffset+first:sourceOffset+end])
				}
			}
		}
	}
}

func scrollFloorFrame(grid floorMapGrid, cells floorCellBounds, resources *floorRenderResources) bool {
	previousCells := floorCache.cells
	columnDelta, rowDelta := cells.left-previousCells.left, cells.top-previousCells.top
	if !floorCache.complete || columnDelta < -1 || columnDelta > 1 || rowDelta < -1 || rowDelta > 1 ||
		cells.right-previousCells.right != columnDelta || cells.bottom-previousCells.bottom != rowDelta || !cells.hasTiles() ||
		(floorTileDraw_5ACD3C != TexturedFloorTileDrawAddress_4815E0() && floorTileDraw_5ACD3C != SolidFloorTileDrawAddress_481770()) ||
		(floorEdgeDraw_5ACD40 != nil && floorEdgeDraw_5ACD40 != NoFloorEdgeDrawAddress_481BE0() && floorEdgeDraw_5ACD40 != TexturedFloorEdgeDrawAddress_481900()) {
		return false
	}
	width, height := int32(clientDisplayStorageNative.floorBufferPixelWidth_973CA4), int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC)
	stride := int(clientDisplayStorageNative.floorBufferByteStride_973CA8)
	buffer := floorTileBuffer()
	if width != floorGridStep*(cells.right-cells.left+1) || height != floorGridStep*(cells.bottom-cells.top) ||
		stride != int(width)*2 || len(buffer) != stride*int(height) || memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28) != 1 {
		return false
	}
	retainFloorOverlap(grid, buffer, stride, cells, previousCells, columnDelta, rowDelta)
	setFloorBufferOrigin_482772(cells.left, cells.top)
	ResetFloorStampPass_481410()
	for row := cells.top; row < cells.bottom; row++ {
		if row < previousCells.top || row >= previousCells.bottom {
			drawFloorTileColumns_4827DF(resources, grid, cells.left, cells.right, row)
			continue
		}
		drawFloorTileColumns_4827DF(resources, grid, cells.left, min(cells.right, previousCells.left), row)
		drawFloorTileColumns_4827DF(resources, grid, max(cells.left, previousCells.right), cells.right, row)
	}
	return true
}

// BeginFloorFrame applies the dirty-cache dispatch at GAME.EXE 00481CBF
// and prepares a cache that can reuse terrain across Go-rendered frames.
func BeginFloorFrame(viewport *noxrender.Viewport) {
	BeginFloorFrameInWorld(viewport, nil, nil)
}

func BeginFloorFrameInWorld(viewport *noxrender.Viewport, world *server.Server, bag *noxrender.RenderSprites) {
	if viewport == nil || floorBufferStart_973CA0 == nil {
		SetFloorBufferDirty_6F7A78(0)
		return
	}
	grid := floorMapGridInWorld(world)
	if grid == nil {
		SetFloorBufferDirty_6F7A78(0)
		return
	}
	cells := floorVisibleCellBounds_482577(viewport, int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4), worldTileCapacity411160())
	resources := floorRenderResourcesForWorld(world, bag)
	reuse := floorCache.valid && floorCache.world == world && floorCache.bag == bag && FloorBufferDirty_6F7A78() == 0
	if reuse && floorCache.cells == cells {
		ResetFloorStampPass_481410()
	} else if !reuse || !scrollFloorFrame(grid, cells, &resources) {
		redrawFloorBuffer_4826A0(viewport, grid, &resources)
		SetFloorBufferDirty_6F7A78(0)
	}
	floorCache.world, floorCache.bag = world, bag
	floorCache.cells = cells
	floorCache.valid = cells.hasTiles()
	floorCache.active = floorCache.valid
}

// EndFloorFrame removes the object pixels temporarily drawn into the terrain
// buffer. Reverse order restores the original pixels even where objects overlap.
func EndFloorFrame() {
	if len(floorCache.stampSpans) > 0 {
		buffer := floorTileBuffer()
		for i := len(floorCache.stampSpans) - 1; i >= 0; i-- {
			span := floorCache.stampSpans[i]
			originalStart := len(floorCache.terrainBeforeStamps) - (span.end - span.start)
			copy(buffer[span.start:span.end], floorCache.terrainBeforeStamps[originalStart:])
			floorCache.terrainBeforeStamps = floorCache.terrainBeforeStamps[:originalStart]
		}
		floorCache.stampSpans = floorCache.stampSpans[:0]
	}
	floorCache.active = false
}

// Nox_xxx_tileDrawMB_481C20_A is the legacy Go entry point for the horizontal pass.
func Nox_xxx_tileDrawMB_481C20_A(viewport *noxrender.Viewport, viewportWorldX int) {
	scrollFloorColumn_481CE0(viewport, int32(viewportWorldX))
}

// scrollFloorColumn_481CE0 fills the entering column, adjusting the Y wrap
// when X crosses the ring edge. GAME.EXE PE32 file offset 0x081CE0.
func scrollFloorColumn_481CE0(viewport *noxrender.Viewport, viewportWorldX int32) {
	floorCache.valid = false
	if worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return
	}
	firstColumn, originX := int32(legacyWords.floorBufferCellLeft_973CC0), int32(legacyWords.floorBufferWorldX_973CB8)
	firstRow, originY := int32(legacyWords.floorBufferCellTop_973CC4), int32(legacyWords.floorBufferWorldY_973CBC)
	bufferWidth, bufferHeight := int32(clientDisplayStorageNative.floorBufferPixelWidth_973CA4), int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC)
	columnCount, rowCount := int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4)
	wrapX, wrapY := int32(legacyWords.floorBufferWrapX_973CC8), int32(legacyWords.floorBufferWrapY_973CCC)
	var enteringColumn, enteringWorldX int32
	if viewportWorldX >= originX+floorHalfGridStep {
		viewportRight := viewportWorldX + int32(Nox_getBackbufWidth())
		bufferRight := originX + bufferWidth
		if viewportRight <= bufferRight-floorGridStep || firstColumn+columnCount-1 >= worldTileCapacity411160() {
			return
		}
		if viewportRight > bufferRight {
			RedrawFloorBuffer_4826A0(viewport)
			return
		}
		firstColumn++
		originX += floorGridStep
		enteringColumn = firstColumn + columnCount - 2
		enteringWorldX = originX + bufferWidth - 2*floorGridStep
		wrapX += floorGridStep
		if wrapX >= bufferWidth {
			wrapX -= bufferWidth
			wrapY++
			if wrapY >= bufferHeight {
				wrapY -= bufferHeight
			}
		}
	} else {
		if firstColumn <= 0 {
			return
		}
		if viewportWorldX < originX-floorHalfGridStep {
			RedrawFloorBuffer_4826A0(viewport)
			return
		}
		firstColumn--
		originX -= floorGridStep
		enteringColumn, enteringWorldX = firstColumn, originX
		wrapX -= floorGridStep
		if wrapX < 0 {
			wrapX += bufferWidth
			wrapY--
			if wrapY < 0 {
				wrapY += bufferHeight
			}
		}
	}
	legacyWords.floorBufferCellLeft_973CC0, legacyWords.floorBufferWorldX_973CB8 = legacyUint32(firstColumn), legacyUint32(originX)
	legacyWords.floorBufferWrapX_973CC8, legacyWords.floorBufferWrapY_973CCC = legacyUint32(wrapX), legacyUint32(wrapY)
	ResetFloorStampPass_481410()
	resources := floorRenderResourcesForWorld(nil, nil)
	for row := firstRow; row < firstRow+rowCount; row++ {
		cellWorldY := originY + floorGridStep*(row-firstRow)
		drawFloorCell_4827EF(&resources, mapgenFloorCellForWorld(nil, enteringColumn, row), enteringWorldX, cellWorldY)
	}
}

// Nox_xxx_tileDrawMB_481C20_B is the legacy Go entry point for the vertical pass.
func Nox_xxx_tileDrawMB_481C20_B(viewport *noxrender.Viewport, viewportWorldY int) {
	scrollFloorRow_481F5C(viewport, int32(viewportWorldY))
}

// scrollFloorRow_481F5C fills the entering row and wraps the Y offset at the
// physical buffer height. GAME.EXE PE32 file offset 0x081F5C.
func scrollFloorRow_481F5C(viewport *noxrender.Viewport, viewportWorldY int32) {
	floorCache.valid = false
	if worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return
	}
	firstRow, originY := int32(legacyWords.floorBufferCellTop_973CC4), int32(legacyWords.floorBufferWorldY_973CBC)
	firstColumn, originX := int32(legacyWords.floorBufferCellLeft_973CC0), int32(legacyWords.floorBufferWorldX_973CB8)
	bufferHeight, wrapY := int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC), int32(legacyWords.floorBufferWrapY_973CCC)
	columnCount, rowCount := int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4)
	var enteringRow, enteringWorldY int32
	if viewportWorldY >= originY+floorHalfGridStep {
		viewportBottom := viewportWorldY + int32(Nox_getBackbufHeight())
		bufferBottom := originY + bufferHeight
		if viewportBottom <= bufferBottom || firstRow+rowCount >= worldTileCapacity411160() {
			return
		}
		if viewportBottom > bufferBottom+floorGridStep {
			RedrawFloorBuffer_4826A0(viewport)
			return
		}
		enteringRow, enteringWorldY = firstRow+rowCount, bufferBottom
		firstRow++
		originY += floorGridStep
		wrapY += floorGridStep
		if wrapY >= bufferHeight {
			wrapY -= bufferHeight
		}
	} else {
		if firstRow <= 0 {
			return
		}
		if viewportWorldY < originY-floorHalfGridStep {
			RedrawFloorBuffer_4826A0(viewport)
			return
		}
		firstRow--
		originY -= floorGridStep
		enteringRow, enteringWorldY = firstRow, originY
		wrapY -= floorGridStep
		if wrapY < 0 {
			wrapY += bufferHeight
		}
	}
	legacyWords.floorBufferCellTop_973CC4, legacyWords.floorBufferWorldY_973CBC = legacyUint32(firstRow), legacyUint32(originY)
	legacyWords.floorBufferWrapY_973CCC = legacyUint32(wrapY)
	ResetFloorStampPass_481410()
	resources := floorRenderResourcesForWorld(nil, nil)
	for column := firstColumn; column < firstColumn+columnCount-1; column++ {
		cellWorldX := originX + floorGridStep*(column-firstColumn)
		drawFloorCell_4827EF(&resources, mapgenFloorCellForWorld(nil, column, enteringRow), cellWorldX, enteringWorldY)
	}
}
