package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const floorGridStep = 46

type floorDrawIdentities struct {
	texturedTile, texturedEdge, solidTile, noEdge unsafe.Pointer
}

var (
	floorForeignTileDraw func(unsafe.Pointer, *image.Point, noxrender.ImageHandle, uint16)
	floorForeignEdgeDraw func(unsafe.Pointer, *image.Point, *tileListNativeNode411350)
	floorTileDraw        = Get_nox_xxx_tileDraw_4815E0()
	floorEdgeDraw        = Get_nox_xxx_drawTexEdgesProbably_481900()
	floorCache           floorFrameCache
)

type floorFrameCache struct {
	cells  [4]int32
	valid  bool
	active bool
	stamps []floorStampSpan
	pixels []byte
}

type floorStampSpan struct{ start, end int }

func Get_nox_xxx_tileDraw_4815E0() unsafe.Pointer             { return floorDrawIDs.texturedTile }
func Get_nox_xxx_drawTexEdgesProbably_481900() unsafe.Pointer { return floorDrawIDs.texturedEdge }
func Get_nox_xxx_drawNoEdges_4818F0() unsafe.Pointer          { return floorDrawIDs.noEdge }
func Get_sub_481770() unsafe.Pointer                          { return floorDrawIDs.solidTile }

func Set_func_587000_154940(draw unsafe.Pointer) {
	floorCache.valid = false
	floorTileDraw = draw
}

func Set_func_587000_154944(draw unsafe.Pointer) {
	floorCache.valid = false
	floorEdgeDraw = draw
}

func drawFloorEdges(pos *image.Point, edges *tileListNativeNode411350) {
	for edge := edges; edge != nil; edge = edge.Next {
		switch fn := floorEdgeDraw; fn {
		case nil, Get_nox_xxx_drawNoEdges_4818F0():
			return
		case Get_nox_xxx_drawTexEdgesProbably_481900():
			drawTexturedFloorEdge(pos, edge)
		default:
			floorForeignEdgeDraw(fn, pos, edge)
		}
	}
}

func drawFloorCellPart(pos *image.Point, tileIndex uint16, variation int32, edges *tileListNativeNode411350) {
	if uint32(tileIndex) >= floorTileStorage.count {
		return
	}
	tile := &floorTileStorage.definitions[tileIndex]
	index := int(variation) + int(tile.Field46)
	if tile.Data32 == nil || index < 0 {
		return
	}
	handle := floorDrawImageAt(tile.Data32, index)
	switch fn := floorTileDraw; fn {
	case nil:
		return
	case Get_nox_xxx_tileDraw_4815E0():
		drawTexturedFloorTile(pos, handle)
	case Get_sub_481770():
		drawSolidFloorTile(pos, tileIndex)
	default:
		floorForeignTileDraw(fn, pos, handle, tileIndex)
	}
	*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(tileIndex)) = 1
	drawFloorEdges(pos, edges)
}

func drawFloorCell(cell *worldTileCell411160, x, y int32) {
	if cell.Flag&2 != 0 {
		pos := image.Pt(int(x), int(y+23))
		drawFloorCellPart(&pos, uint16(cell.Value6), cell.Field7, cell.List10)
	}
	if cell.Flag&1 != 0 {
		pos := image.Pt(int(x+23), int(y))
		drawFloorCellPart(&pos, uint16(cell.Value1), cell.Field2, cell.List5)
	}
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
	return tile >= 0 && uint32(tile) < floorTileStorage.count && floorTileStorage.definitions[tile].Field58&1 != 0
}

func Nox_xxx_tileCheckRedrawMB_482570(vp *noxrender.Viewport) int {
	if vp == nil || worldOwnerStorage.tile_coordinates == nil {
		return 0
	}
	left, top, right, bottom := floorVisibleCells(vp, int32(clientDisplayStorageNative.tileColumns), int32(clientDisplayStorageNative.tileRows), worldTileCapacity411160())
	for y := max(0, top); y < bottom; y++ {
		for x := max(0, left); x < right; x++ {
			cell := mapgenFloorCellState(x, y)
			if (cell.Flag&1 != 0 && floorTileNeedsTextures(cell.Value1)) ||
				(cell.Flag&2 != 0 && floorTileNeedsTextures(cell.Value6)) {
				return 1
			}
		}
	}
	return 0
}

func Nox_xxx_tileDrawImpl_4826A0(vp *noxrender.Viewport) {
	floorCache.valid = false
	if vp == nil || worldOwnerStorage.tile_coordinates == nil {
		return
	}
	legacyWords.dword_5d4594_3798836, legacyWords.dword_5d4594_3798840 = 0, 0
	Sub_481410()
	clear(memmap.PtrT[[176]uint32](0x85B3FC, 228)[:])
	clear(memmap.PtrT[[64]uint32](0x5D4594, 2523980)[:])

	left, top, right, bottom := floorVisibleCells(vp, int32(clientDisplayStorageNative.tileColumns), int32(clientDisplayStorageNative.tileRows), worldTileCapacity411160())
	if left < 0 || top < 0 || left >= right || top >= bottom {
		return
	}
	legacyWords.dword_5d4594_3798828, legacyWords.dword_5d4594_3798832 = legacyUint32(left), legacyUint32(top)
	legacyWords.dword_5d4594_3798820 = legacyUint32(floorGridStep*left - 11)
	legacyWords.dword_5d4594_3798824 = legacyUint32(floorGridStep*top - 11)
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			drawFloorCell(mapgenFloorCellState(x, y), floorGridStep*x-11, floorGridStep*y-11)
		}
	}
	return
}

// BeginFloorFrame fills the terrain cache when the covered cells or floor
// resources change. The existing draw origin remains valid within those cells.
func BeginFloorFrame(vp *noxrender.Viewport) {
	if vp == nil || worldOwnerStorage.tile_coordinates == nil || floorTileBufferStart == nil {
		Set_dword_5d4594_1193188(0)
		return
	}
	left, top, right, bottom := floorVisibleCells(vp, int32(clientDisplayStorageNative.tileColumns), int32(clientDisplayStorageNative.tileRows), worldTileCapacity411160())
	cells := [4]int32{left, top, right, bottom}
	if floorCache.valid && floorCache.cells == cells && Get_dword_5d4594_1193188() == 0 {
		Sub_481410()
	} else {
		Nox_xxx_tileDrawImpl_4826A0(vp)
		Set_dword_5d4594_1193188(0)
		floorCache.cells = cells
		floorCache.valid = left >= 0 && top >= 0 && left < right && top < bottom
	}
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
	if worldOwnerStorage.tile_coordinates == nil {
		return
	}
	worldX := int32(world)
	left, origin := int32(legacyWords.dword_5d4594_3798828), int32(legacyWords.dword_5d4594_3798820)
	top, originY := int32(legacyWords.dword_5d4594_3798832), int32(legacyWords.dword_5d4594_3798824)
	width, height := int32(clientDisplayStorageNative.tileWidth), int32(clientDisplayStorageNative.tileHeight)
	columns, rows := int32(clientDisplayStorageNative.tileColumns), int32(clientDisplayStorageNative.tileRows)
	dx, dy := int32(legacyWords.dword_5d4594_3798836), int32(legacyWords.dword_5d4594_3798840)
	var column, screenX int32
	if worldX >= origin+23 {
		right := int32(Nox_getBackbufWidth()) + worldX
		if uint32(right) <= uint32(width+origin-floorGridStep) || columns+left-1 >= worldTileCapacity411160() {
			return
		}
		if right > width+origin {
			Nox_xxx_tileDrawImpl_4826A0(vp)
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
			Nox_xxx_tileDrawImpl_4826A0(vp)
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
	legacyWords.dword_5d4594_3798828, legacyWords.dword_5d4594_3798820 = legacyUint32(left), legacyUint32(origin)
	legacyWords.dword_5d4594_3798836, legacyWords.dword_5d4594_3798840 = legacyUint32(dx), legacyUint32(dy)
	Sub_481410()
	for y := top; y < top+rows; y++ {
		drawFloorCell(mapgenFloorCellState(column, y), screenX, originY+floorGridStep*(y-top))
	}
}

func Nox_xxx_tileDrawMB_481C20_B(vp *noxrender.Viewport, world int) {
	floorCache.valid = false
	if worldOwnerStorage.tile_coordinates == nil {
		return
	}
	worldY := int32(world)
	top, origin := int32(legacyWords.dword_5d4594_3798832), int32(legacyWords.dword_5d4594_3798824)
	left, originX := int32(legacyWords.dword_5d4594_3798828), int32(legacyWords.dword_5d4594_3798820)
	height, dy := int32(clientDisplayStorageNative.tileHeight), int32(legacyWords.dword_5d4594_3798840)
	columns, rows := int32(clientDisplayStorageNative.tileColumns), int32(clientDisplayStorageNative.tileRows)
	var row, screenY int32
	if worldY >= origin+23 {
		bottom := int32(Nox_getBackbufHeight()) + worldY
		if bottom <= origin+height || top+rows >= worldTileCapacity411160() {
			return
		}
		if bottom > origin+height+floorGridStep {
			Nox_xxx_tileDrawImpl_4826A0(vp)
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
			Nox_xxx_tileDrawImpl_4826A0(vp)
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
	legacyWords.dword_5d4594_3798832, legacyWords.dword_5d4594_3798824 = legacyUint32(top), legacyUint32(origin)
	legacyWords.dword_5d4594_3798840 = legacyUint32(dy)
	Sub_481410()
	for x := left; x < left+columns-1; x++ {
		drawFloorCell(mapgenFloorCellState(x, row), originX+floorGridStep*(x-left), screenY)
	}
}
