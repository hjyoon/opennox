package legacy

import (
	"encoding/binary"
	"github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// GAME.EXE 00481944 and 0048194B read the PE32 edge definition at index * 60.
const (
	floorEdgeDefinitionSizePE32          = 60
	floorEdgeImageRefsOffset_862400      = 0x862400 - 0x85B3FC // Record offset 0x20.
	floorEdgeImageBaseIndexOffset_86240E = 0x86240E - 0x85B3FC // Record offset 0x2E.
)

func thingEdgeCountCell411850() *uint32 {
	return &clientDisplayStorageNative.edgeCount
}
func thingEdgeImageCell411850(edgeIndex uint32) *unsafe.Pointer {
	return &clientDisplayStorageNative.edgeImages[edgeIndex]
}
func thingEdgeBytes411850(edgeIndex uint32, fieldOffset uintptr, byteCount int) []byte {
	return unsafe.Slice((*byte)(memmap.PtrOff(0x85B3FC, fieldOffset+floorEdgeDefinitionSizePE32*uintptr(edgeIndex))), byteCount)
}
func thingEdgeStore32411850(edgeIndex uint32, fieldOffset uintptr, value uint32) {
	binary.LittleEndian.PutUint32(thingEdgeBytes411850(edgeIndex, fieldOffset, 4), value)
}
func thingEdgeStore16411850(edgeIndex uint32, fieldOffset uintptr, value uint16) {
	binary.LittleEndian.PutUint16(thingEdgeBytes411850(edgeIndex, fieldOffset, 2), value)
}
func thingFloorScratchByte411540() byte { return *memmap.PtrUint8(0x5D4594, 251576) }
func thingEdgeScratchByte411850() byte  { return *memmap.PtrUint8(0x5D4594, 251580) }
func thingParserColor411540(r, g, b byte) uint32 {
	return noxcolor.RGB5551Color(r, g, b).Color32()
}

type thingParserServices411540 struct {
	Facade func(*server.TileDef) int32
	Audio  func(*binfile.MemFile, unsafe.Pointer) int32
}

var thingParserServicesCurrent411540 *thingParserServices411540

func pushThingParserServices411540(o *thingParserServices411540) func() {
	previous := thingParserServicesCurrent411540
	thingParserServicesCurrent411540 = o
	return func() {
		if thingParserServicesCurrent411540 != o {
			panic("thing parser observer pop order")
		}
		thingParserServicesCurrent411540 = previous
	}
}
func thingParserFacade411540(p *server.TileDef) int32 {
	if o := thingParserServicesCurrent411540; o != nil && o.Facade != nil {
		return o.Facade(p)
	}
	return thingTileFacade4117E0(p)
}
func thingParserAudio415660(f *binfile.MemFile, scratch unsafe.Pointer) int32 {
	if o := thingParserServicesCurrent411540; o != nil && o.Audio != nil {
		return o.Audio(f, scratch)
	}
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return game2AudioParseAUD452BD0(f, scratch)
}
