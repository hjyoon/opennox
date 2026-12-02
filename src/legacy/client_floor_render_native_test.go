package legacy

import (
	"bytes"
	"testing"
	"unsafe"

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
