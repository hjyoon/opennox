package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const floorGridStep = 46

const (
	drawnFloorTileFlagsOffset_85B4E0 = 0x85B4E0 - 0x85B3FC // GAME.EXE 00481EA8 marks the tile drawn.
	drawnFloorEdgeFlagsOffset_83C8E0 = 0x83C8E0 - 0x5D4594 // GAME.EXE 00481966 marks the edge drawn.
)

type floorDrawIdentities struct {
	texturedTile, texturedEdge, solidTile, noEdge unsafe.Pointer
}

var (
	floorForeignTileDraw func(unsafe.Pointer, *image.Point, noxrender.ImageHandle, uint16)
	floorForeignEdgeDraw func(unsafe.Pointer, *image.Point, *tileListNativeNode411350)
	floorTileDraw        = TexturedFloorTileDrawAddress_4815E0()
	floorEdgeDraw        = TexturedFloorEdgeDrawAddress_481900()
	floorCache           floorFrameCache
)

type floorFrameCache struct {
	cells          [4]int32
	valid          bool
	complete       bool
	active         bool
	previousRaster []byte
	stamps         []floorStampSpan
	pixels         []byte
}

type floorStampSpan struct{ start, end int }
type floorPartRun struct{ first, end int }

func TexturedFloorTileDrawAddress_4815E0() unsafe.Pointer { return floorDrawIDs.texturedTile }
func TexturedFloorEdgeDrawAddress_481900() unsafe.Pointer { return floorDrawIDs.texturedEdge }
func NoFloorEdgeDrawAddress_4818F0() unsafe.Pointer       { return floorDrawIDs.noEdge }
func SolidFloorTileDrawAddress_481770() unsafe.Pointer    { return floorDrawIDs.solidTile }

func SetFloorTileDraw_5ACD3C(draw unsafe.Pointer) {
	floorCache.valid = false
	floorTileDraw = draw
}

func SetFloorEdgeDraw_5ACD40(draw unsafe.Pointer) {
	floorCache.valid = false
	floorEdgeDraw = draw
}

func drawFloorEdges(pos *image.Point, edges *tileListNativeNode411350) {
	for edge := edges; edge != nil; edge = edge.Next {
		switch fn := floorEdgeDraw; fn {
		case nil, NoFloorEdgeDrawAddress_4818F0():
			return
		case TexturedFloorEdgeDrawAddress_481900():
			drawTexturedFloorEdge(pos, edge)
		default:
			floorForeignEdgeDraw(fn, pos, edge)
		}
	}
}

func drawFloorCellPart(pos *image.Point, tileIndex uint16, variation int32, edges *tileListNativeNode411350) {
	if uint32(tileIndex) >= floorTileStorage.count {
		floorCache.complete = false
		return
	}
	tile := &floorTileStorage.definitions[tileIndex]
	index := int(variation) + int(tile.ImageIndexOffset)
	if tile.ImageReferences == nil || index < 0 {
		floorCache.complete = false
		return
	}
	handle := floorDrawImageAt(tile.ImageReferences, index)
	switch fn := floorTileDraw; fn {
	case nil:
		return
	case TexturedFloorTileDrawAddress_4815E0():
		if !drawTexturedFloorTile(pos, handle) {
			floorCache.complete = false
		}
	case SolidFloorTileDrawAddress_481770():
		drawSolidFloorTile(pos, tileIndex)
	default:
		floorForeignTileDraw(fn, pos, handle, tileIndex)
	}
	*memmap.PtrUint32(0x85B3FC, drawnFloorTileFlagsOffset_85B4E0+4*uintptr(tileIndex)) = 1
	drawFloorEdges(pos, edges)
}

func drawFloorCell(cell *worldTileCell411160, x, y int32) {
	if cell.LayerFlags&2 != 0 {
		pos := image.Pt(int(x), int(y+23))
		drawFloorCellPart(&pos, uint16(cell.LowerTileIndex), cell.LowerVariantIndex, cell.LowerEdges)
	}
	if cell.LayerFlags&1 != 0 {
		pos := image.Pt(int(x+23), int(y))
		drawFloorCellPart(&pos, uint16(cell.UpperTileIndex), cell.UpperVariantIndex, cell.UpperEdges)
	}
}

func drawFloorColumns(left, right, row int32) {
	y := floorGridStep*row - 11
	for x := left; x < right; x++ {
		drawFloorCell(mapgenFloorCellState(x, row), floorGridStep*x-11, y)
	}
}

func setFloorOrigin(left, top int32) {
	legacyWords.floorBufferCellLeft_973CC0, legacyWords.floorBufferCellTop_973CC4 = legacyUint32(left), legacyUint32(top)
	legacyWords.floorBufferWorldX_973CB8 = legacyUint32(floorGridStep*left - 11)
	legacyWords.floorBufferWorldY_973CBC = legacyUint32(floorGridStep*top - 11)
}

func floorVisibleCells(vp *noxrender.Viewport, width, height, capacity int32) (left, top, right, bottom int32) {
	last := capacity - 1
	x, y := int32(vp.World.Min.X-vp.Screen.Min.X), int32(vp.World.Min.Y-vp.Screen.Min.Y)
	left = max(0, (x-11)/floorGridStep)
	top = max(0, (y-11)/floorGridStep-1)
	right, bottom = left+width-1, top+height
	if right > last {
		left, right = last-width, last
	}
	if bottom > last {
		top, bottom = last-height, last
	}
	return
}

func floorTileNeedsTextures(tile int32) bool {
	return tile >= 0 && uint32(tile) < floorTileStorage.count && floorTileStorage.definitions[tile].TextureFlags&1 != 0
}

func VisibleFloorRequiresTextures_482570(vp *noxrender.Viewport) int {
	if vp == nil || worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return 0
	}
	left, top, right, bottom := floorVisibleCells(vp, int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4), worldTileCapacity411160())
	for y := max(0, top); y < bottom; y++ {
		for x := max(0, left); x < right; x++ {
			cell := mapgenFloorCellState(x, y)
			if (cell.LayerFlags&1 != 0 && floorTileNeedsTextures(cell.UpperTileIndex)) ||
				(cell.LayerFlags&2 != 0 && floorTileNeedsTextures(cell.LowerTileIndex)) {
				return 1
			}
		}
	}
	return 0
}

func RedrawFloorBuffer_4826A0(vp *noxrender.Viewport) {
	floorCache.valid = false
	if vp == nil || worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return
	}
	legacyWords.floorBufferWrapX_973CC8, legacyWords.floorBufferWrapY_973CCC = 0, 0
	ResetFloorStampPass_481410()
	clear(memmap.PtrT[[176]uint32](0x85B3FC, drawnFloorTileFlagsOffset_85B4E0)[:])
	clear(memmap.PtrT[[64]uint32](0x5D4594, drawnFloorEdgeFlagsOffset_83C8E0)[:])

	left, top, right, bottom := floorVisibleCells(vp, int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4), worldTileCapacity411160())
	if left < 0 || top < 0 || left >= right || top >= bottom {
		return
	}
	setFloorOrigin(left, top)
	floorCache.complete = true
	for y := top; y < bottom; y++ {
		drawFloorColumns(left, right, y)
	}
}

// Copy the painted diamonds in the overlap to their new screen-relative
// positions. Gaps keep their previous screen-relative pixels, as in a redraw.
func retainFloorOverlap(buf []byte, stride int, cells, old [4]int32, stepX, stepY int32) {
	floorCache.previousRaster = append(floorCache.previousRaster[:0], buf...)
	previous := floorCache.previousRaster
	left, top, right, bottom := cells[0], cells[1], cells[2], cells[3]
	keepLeft, keepRight := max(left, old[0]), min(right, old[2])
	keepTop, keepBottom := max(top, old[1]), min(bottom, old[3])
	x := int(keepLeft-left) * floorGridStep * 2
	dx, dy := int(stepX)*floorGridStep*2, int(stepY)*floorGridStep*stride
	halfRows := floorGridStep / 2
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	var rowStarts [floorGridStep]int
	for row := range rowStarts {
		rowStarts[row] = int(binary.LittleEndian.Uint32(tables[FloorTileRowStartXOffset_973DA0+4*row:])) * 2
	}
	var storage [worldTileCapacity]floorPartRun
	for row := top; row < bottom; row++ {
		previousRow := row - 1
		if row == top {
			previousRow = bottom - 1 // The lower diamond wraps to the first scanlines.
		}
		for half, rowB := range [2]int32{previousRow, row} {
			runs := storage[:0]
			first := -1
			for col := keepLeft; col < keepRight; col++ {
				a := row >= keepTop && row < keepBottom && mapgenFloorCellState(col, row).LayerFlags&1 != 0
				b := rowB >= keepTop && rowB < keepBottom && mapgenFloorCellState(col, rowB).LayerFlags&2 != 0
				// Each scanline alternates the two diamond parts, B then A.
				for part, painted := range [2]bool{b, a} {
					index := 2*int(col-keepLeft) + part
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
			for line := range halfRows {
				rowOffset := (int(row-top)*floorGridStep + half*halfRows + line) * stride
				oldOffset := floorBufferIndex(rowOffset+dy, len(buf)) + dx
				starts := [2]int{x + rowStarts[(1-half)*halfRows+line], x + halfRows*2 + rowStarts[half*halfRows+line]}
				for _, run := range runs {
					first := starts[run.first%2] + (run.first/2)*floorGridStep*2
					end := starts[run.end%2] + (run.end/2)*floorGridStep*2
					copy(buf[rowOffset+first:rowOffset+end], previous[oldOffset+first:oldOffset+end])
				}
			}
		}
	}
}

func scrollFloorFrame(cells [4]int32) bool {
	old := floorCache.cells
	left, top, right, bottom := cells[0], cells[1], cells[2], cells[3]
	stepX, stepY := left-old[0], top-old[1]
	if !floorCache.complete || stepX < -1 || stepX > 1 || stepY < -1 || stepY > 1 ||
		right-old[2] != stepX || bottom-old[3] != stepY || left >= right || top >= bottom ||
		(floorTileDraw != TexturedFloorTileDrawAddress_4815E0() && floorTileDraw != SolidFloorTileDrawAddress_481770()) ||
		(floorEdgeDraw != nil && floorEdgeDraw != NoFloorEdgeDrawAddress_4818F0() && floorEdgeDraw != TexturedFloorEdgeDrawAddress_481900()) {
		return false
	}
	width, height := int32(clientDisplayStorageNative.floorBufferPixelWidth_973CA4), int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC)
	stride := int(clientDisplayStorageNative.floorBufferByteStride_973CA8)
	buf := floorTileBuffer()
	if width != floorGridStep*(right-left+1) || height != floorGridStep*(bottom-top) ||
		stride != int(width)*2 || len(buf) != stride*int(height) || memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28) != 1 {
		return false
	}
	retainFloorOverlap(buf, stride, cells, old, stepX, stepY)
	setFloorOrigin(left, top)
	ResetFloorStampPass_481410()
	for row := top; row < bottom; row++ {
		if row < old[1] || row >= old[3] {
			drawFloorColumns(left, right, row)
			continue
		}
		drawFloorColumns(left, min(right, old[0]), row)
		drawFloorColumns(max(left, old[2]), right, row)
	}
	return true
}

// BeginFloorFrame reuses the covered terrain and fills newly visible cells.
func BeginFloorFrame(vp *noxrender.Viewport) {
	if vp == nil || worldOwnerStorage.floorTileRows_85B7C0 == nil || floorBufferStart_973CA0 == nil {
		SetFloorBufferDirty_6F7A78(0)
		return
	}
	left, top, right, bottom := floorVisibleCells(vp, int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4), worldTileCapacity411160())
	cells := [4]int32{left, top, right, bottom}
	reuse := floorCache.valid && FloorBufferDirty_6F7A78() == 0
	if reuse && floorCache.cells == cells {
		ResetFloorStampPass_481410()
	} else if !reuse || !scrollFloorFrame(cells) {
		RedrawFloorBuffer_4826A0(vp)
		SetFloorBufferDirty_6F7A78(0)
	}
	floorCache.cells = cells
	floorCache.valid = left >= 0 && top >= 0 && left < right && top < bottom
	floorCache.active = floorCache.valid
}

// EndFloorFrame removes the object pixels temporarily drawn into the terrain
// buffer. Reverse order restores the original pixels even where objects overlap.
func EndFloorFrame() {
	if len(floorCache.stamps) > 0 {
		buf := floorTileBuffer()
		for i := len(floorCache.stamps) - 1; i >= 0; i-- {
			span := floorCache.stamps[i]
			start := len(floorCache.pixels) - (span.end - span.start)
			copy(buf[span.start:span.end], floorCache.pixels[start:])
			floorCache.pixels = floorCache.pixels[:start]
		}
		floorCache.stamps = floorCache.stamps[:0]
	}
	floorCache.active = false
}

func Nox_xxx_tileDrawMB_481C20_A(vp *noxrender.Viewport, world int) {
	floorCache.valid = false
	if worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return
	}
	worldX := int32(world)
	left, origin := int32(legacyWords.floorBufferCellLeft_973CC0), int32(legacyWords.floorBufferWorldX_973CB8)
	top, originY := int32(legacyWords.floorBufferCellTop_973CC4), int32(legacyWords.floorBufferWorldY_973CBC)
	width, height := int32(clientDisplayStorageNative.floorBufferPixelWidth_973CA4), int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC)
	columns, rows := int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4)
	dx, dy := int32(legacyWords.floorBufferWrapX_973CC8), int32(legacyWords.floorBufferWrapY_973CCC)
	var column, screenX int32
	if worldX >= origin+23 {
		right := int32(Nox_getBackbufWidth()) + worldX
		if uint32(right) <= uint32(width+origin-floorGridStep) || columns+left-1 >= worldTileCapacity411160() {
			return
		}
		if right > width+origin {
			RedrawFloorBuffer_4826A0(vp)
			return
		}
		left++
		origin += floorGridStep
		column, screenX = columns+left-2, width+origin-2*floorGridStep
		dx += floorGridStep
		if dx >= width {
			dx -= width
			dy++
			if dy >= height {
				dy -= height
			}
		}
	} else {
		if left <= 0 {
			return
		}
		if worldX < origin-23 {
			RedrawFloorBuffer_4826A0(vp)
			return
		}
		left--
		origin -= floorGridStep
		column, screenX = left, origin
		dx -= floorGridStep
		if dx < 0 {
			dx += width
			dy--
			if dy < 0 {
				dy += height
			}
		}
	}
	legacyWords.floorBufferCellLeft_973CC0, legacyWords.floorBufferWorldX_973CB8 = legacyUint32(left), legacyUint32(origin)
	legacyWords.floorBufferWrapX_973CC8, legacyWords.floorBufferWrapY_973CCC = legacyUint32(dx), legacyUint32(dy)
	ResetFloorStampPass_481410()
	for y := top; y < top+rows; y++ {
		drawFloorCell(mapgenFloorCellState(column, y), screenX, originY+floorGridStep*(y-top))
	}
}

func Nox_xxx_tileDrawMB_481C20_B(vp *noxrender.Viewport, world int) {
	floorCache.valid = false
	if worldOwnerStorage.floorTileRows_85B7C0 == nil {
		return
	}
	worldY := int32(world)
	top, origin := int32(legacyWords.floorBufferCellTop_973CC4), int32(legacyWords.floorBufferWorldY_973CBC)
	left, originX := int32(legacyWords.floorBufferCellLeft_973CC0), int32(legacyWords.floorBufferWorldX_973CB8)
	height, dy := int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC), int32(legacyWords.floorBufferWrapY_973CCC)
	columns, rows := int32(clientDisplayStorageNative.floorBufferCellColumns_973CB0), int32(clientDisplayStorageNative.floorBufferCellRows_973CB4)
	var row, screenY int32
	if worldY >= origin+23 {
		bottom := int32(Nox_getBackbufHeight()) + worldY
		if bottom <= origin+height || top+rows >= worldTileCapacity411160() {
			return
		}
		if bottom > origin+height+floorGridStep {
			RedrawFloorBuffer_4826A0(vp)
			return
		}
		row, screenY = top+rows, origin+height
		top++
		origin += floorGridStep
		dy += floorGridStep
		if dy >= height {
			dy -= height
		}
	} else {
		if top <= 0 {
			return
		}
		if worldY < origin-23 {
			RedrawFloorBuffer_4826A0(vp)
			return
		}
		top--
		origin -= floorGridStep
		row, screenY = top, origin
		dy -= floorGridStep
		if dy < 0 {
			dy += height
		}
	}
	legacyWords.floorBufferCellTop_973CC4, legacyWords.floorBufferWorldY_973CBC = legacyUint32(top), legacyUint32(origin)
	legacyWords.floorBufferWrapY_973CCC = legacyUint32(dy)
	ResetFloorStampPass_481410()
	for x := left; x < left+columns-1; x++ {
		drawFloorCell(mapgenFloorCellState(x, row), originX+floorGridStep*(x-left), screenY)
	}
}
