package legacy

import (
	"bytes"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestFloorSpansPreserveOffsetsAcrossBufferWrap(t *testing.T) {
	buf := make([]byte, 5)
	copyFloorSpan(buf, -2, []byte{1, 2, 3, 4, 5, 6, 7, 8})
	if want := []byte{8, 4, 5, 6, 7}; !bytes.Equal(buf, want) {
		t.Fatalf("wrapped copy = %v, want %v", buf, want)
	}
	fillFloorSpan(buf, 9, 0x44332211, 7)
	if want := []byte{0x33, 0x33, 0x44, 0x11, 0x22}; !bytes.Equal(buf, want) {
		t.Fatalf("wrapped fill = %v, want %v", buf, want)
	}
}

func TestFloorFrameRestoresWrappedAndOverlappingObjectPixels(t *testing.T) {
	previous, start, end := floorCache, floorTileBufferStart, floorTileBufferEnd
	t.Cleanup(func() {
		floorCache, floorTileBufferStart, floorTileBufferEnd = previous, start, end
	})
	want := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	buffer, free := alloc.MakeHigh(want, len(want))
	t.Cleanup(free)
	copy(buffer, want)
	p := unsafe.Pointer(&buffer[0])
	Set_nox_video_tileBuf_ptr_3798796(p)
	Set_nox_video_tileBuf_end_3798844(unsafe.Add(p, len(buffer)))
	floorCache.active, floorCache.valid = true, true

	copyFloorStamp(buffer, 6, []byte{11, 12, 13, 14})
	copyFloorStamp(buffer, 1, []byte{21, 22, 23})
	if drawn := []byte{13, 21, 22, 23, 5, 6, 11, 12}; !bytes.Equal(buffer, drawn) {
		t.Fatalf("object pixels = %v, want %v", buffer, drawn)
	}
	EndFloorFrame()
	if !floorCache.valid || floorCache.active || len(floorCache.stamps) != 0 || len(floorCache.pixels) != 0 || !bytes.Equal(buffer, want) {
		t.Fatalf("terrain after restoring the frame = %v, want %v", buffer, want)
	}

	Set_nox_video_tileBuf_ptr_3798796(nil)
	Set_nox_video_tileBuf_end_3798844(nil)
	if floorCache.valid || floorTileBuffer() != nil {
		t.Fatal("releasing the floor buffer should invalidate the cache")
	}
}

func TestFloorBufferUsesNativeRangeUntilRelease(t *testing.T) {
	buffer, free := alloc.MakeHigh([]byte{1, 2, 3, 4}, 4)
	defer free()
	start, end := floorTileBufferStart, floorTileBufferEnd
	defer func() {
		Set_nox_video_tileBuf_ptr_3798796(start)
		Set_nox_video_tileBuf_end_3798844(end)
	}()

	p := unsafe.Pointer(&buffer[0])
	Set_nox_video_tileBuf_ptr_3798796(p)
	Set_nox_video_tileBuf_end_3798844(unsafe.Add(p, len(buffer)))
	if got := floorTileBuffer(); !bytes.Equal(got, buffer) || &got[0] != &buffer[0] {
		t.Fatalf("floor buffer view = %v, want a view of %v", got, buffer)
	}
	Set_nox_video_tileBuf_ptr_3798796(nil)
	Set_nox_video_tileBuf_end_3798844(nil)
	if got := floorTileBuffer(); got != nil {
		t.Fatalf("released floor buffer view = %v", got)
	}
}

func TestFloorScrollingMatchesFullRedrawWithGaps(t *testing.T) {
	const columns, rows = 6, 5
	const stride, height = columns * floorGridStep * 2, rows * floorGridStep
	bank, freeBank := alloc.NewHigh([16][16]worldTileCell411160{})
	pointers, freePointers := alloc.NewHigh([16]*worldTileCell411160{})
	handle, freeHandle := alloc.NewHigh(noxrender.ImageHandle(nil))
	buffer, freeBuffer := alloc.MakeHigh([]byte(nil), stride*height)
	t.Cleanup(freeBank)
	t.Cleanup(freePointers)
	t.Cleanup(freeHandle)
	t.Cleanup(freeBuffer)
	for x := range bank {
		pointers[x] = &bank[x][0]
		for y := range bank[x] {
			bank[x][y] = worldTileCell411160{
				Flag: byte((x + 3*y) % 4), Value1: int32((x + y) % 3), Value6: int32((x*2 + y) % 3),
			}
		}
	}
	for i := range buffer {
		buffer[i] = byte(i % 251)
	}

	beforeCache, beforeStart, beforeEnd := floorCache, floorTileBufferStart, floorTileBufferEnd
	beforeWorld, beforeDisplay, beforeTiles := worldOwnerStorage.tile_coordinates, *clientDisplayStorageNative, *floorTileStorage
	beforeWords := legacyWords
	beforeCounter := legacyAddressableWords.nox_xxx_waypointCounterMB_587000_154948
	beforeTileDraw, beforeEdgeDraw := floorTileDraw, floorEdgeDraw
	beforeTexturedFloors := Get_nox_client_texturedFloors_154956
	Get_nox_client_texturedFloors_154956 = func() bool { return false }
	shift := memmap.PtrUint8(0x973F18, 7696)
	beforeShift := *shift
	table := memmap.Slice(0x973CE0, 0)
	tileUsage := memmap.PtrT[[176]uint32](0x85B3FC, 228)
	edgeUsage := memmap.PtrT[[64]uint32](0x5D4594, 2523980)
	beforeTable, beforeTileUsage, beforeEdgeUsage := bytes.Clone(table), *tileUsage, *edgeUsage
	t.Cleanup(func() {
		floorCache, floorTileBufferStart, floorTileBufferEnd = beforeCache, beforeStart, beforeEnd
		worldOwnerStorage.tile_coordinates, *clientDisplayStorageNative, *floorTileStorage = beforeWorld, beforeDisplay, beforeTiles
		legacyWords, legacyAddressableWords.nox_xxx_waypointCounterMB_587000_154948 = beforeWords, beforeCounter
		floorTileDraw, floorEdgeDraw, *shift = beforeTileDraw, beforeEdgeDraw, beforeShift
		Get_nox_client_texturedFloors_154956 = beforeTexturedFloors
		copy(table, beforeTable)
		*tileUsage, *edgeUsage = beforeTileUsage, beforeEdgeUsage
	})

	worldOwnerStorage.tile_coordinates = unsafe.Pointer(pointers)
	start := unsafe.Pointer(&buffer[0])
	Set_nox_video_tileBuf_ptr_3798796(start)
	Set_nox_video_tileBuf_end_3798844(unsafe.Add(start, len(buffer)))
	*clientDisplayStorageNative = clientDisplayState{
		tileWidth: stride / 2, tileHeight: height, tileStride: stride, tileColumns: columns, tileRows: rows,
	}
	floorTileStorage.count = 3
	for i, color := range []uint32{0x11111111, 0x58585858, 0xaaaaaaaa} {
		tile := &floorTileStorage.definitions[i]
		tile.Data32, tile.Field46, tile.Color48, tile.Field58 = unsafe.Pointer(handle), 0, color, 0
	}
	floorTileDraw, floorEdgeDraw, *shift = Get_sub_481770(), Get_nox_xxx_drawNoEdges_4818F0(), 1
	for row := range floorGridStep {
		width := 1 + 2*min(row, floorGridStep-1-row)
		x := floorGridStep/2 - min(row, floorGridStep-1-row)
		*memmap.PtrUint32(0x973CE0, floorTileRowTableBytes+4*uintptr(row)) = uint32(x)
		*memmap.PtrUint32(0x973CE0, 2*floorTileRowTableBytes+4*uintptr(row)) = uint32(width)
	}

	view := func(x, y int) *noxrender.Viewport {
		origin := image.Pt(x*floorGridStep+11, (y+1)*floorGridStep+11)
		return &noxrender.Viewport{World: image.Rectangle{Min: origin}}
	}
	BeginFloorFrame(view(4, 4))
	EndFloorFrame()
	for _, step := range []struct {
		delta   image.Point
		dirty   bool
		rebuild bool
	}{
		{delta: image.Pt(1, 0)}, {delta: image.Pt(-1, 0)},
		{delta: image.Pt(0, 1)}, {delta: image.Pt(0, -1)},
		{delta: image.Pt(1, 1)}, {delta: image.Pt(-1, -1)},
		{delta: image.Pt(-1, 1)}, {delta: image.Pt(1, -1)},
		{delta: image.Pt(3, 0), rebuild: true},
		{delta: image.Pt(-1, 0), dirty: true, rebuild: true},
	} {
		d := step.delta
		left, top := int(floorCache.cells[0]), int(floorCache.cells[1])
		vp := view(left+d.X, top+d.Y)
		saved := floorCache
		saved.previousRaster = nil
		initial := bytes.Clone(buffer)
		Nox_xxx_tileDrawImpl_4826A0(vp)
		want := bytes.Clone(buffer)
		copy(buffer, initial)
		floorCache = saved

		Set_dword_5d4594_1193188(bool2int(step.dirty))
		BeginFloorFrame(vp)
		EndFloorFrame()
		wantReuse := !step.rebuild
		if reused := len(floorCache.previousRaster) > 0; reused != wantReuse || !bytes.Equal(buffer, want) {
			t.Fatalf("origin (%d, %d), step %v: reused=%t want %t, pixels match=%t", left, top, d, reused, wantReuse, bytes.Equal(buffer, want))
		}
	}
}
