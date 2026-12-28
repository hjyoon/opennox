package legacy

import (
	"unsafe"

	"github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	floorEdgeDefinitionSizePE32          = 60
	floorEdgeDefinitionsOffset_8623E0    = 0x8623E0 - 0x85B3FC
	floorEdgeImageBaseIndexOffset_86240E = 0x86240E - 0x85B3FC // Record offset 0x2E.
	floorEdgeVariantCountOffset_86240C   = 0x86240C - 0x85B3FC // Record offset 0x2C.
	floorEdgeVariantExtentOffset_862414  = 0x862414 - 0x85B3FC // Record offset 0x34.
	floorImageScratchPrefix_611C4C       = 0x611C4C - 0x5D4594
	edgeImageScratchPrefix_611C50        = 0x611C50 - 0x5D4594
)

type floorEdgeDefinitionPE32 = server.FloorEdgeDefinition

var _ [floorEdgeDefinitionSizePE32]byte = [unsafe.Sizeof(floorEdgeDefinitionPE32{})]byte{}

func floorEdgeDefinitionAt_8623E0(edgeIndex uint32) *floorEdgeDefinitionPE32 {
	return memmap.PtrT[floorEdgeDefinitionPE32](0x85B3FC, floorEdgeDefinitionsOffset_8623E0+floorEdgeDefinitionSizePE32*uintptr(edgeIndex))
}

func thingEdgeCountCell411850() *uint32 {
	return &clientDisplayStorageNative.floorEdgeDefinitionCount_611C48 // GAME.EXE 00611C48.
}
func thingEdgeImageCell411850(edgeIndex uint32) *unsafe.Pointer {
	return &clientDisplayStorageNative.floorEdgeImageTables_862400[edgeIndex]
}
func thingEdgeBytes411850(edgeIndex uint32, fieldOffset uintptr, byteCount int) []byte {
	return unsafe.Slice((*byte)(memmap.PtrOff(0x85B3FC, fieldOffset+floorEdgeDefinitionSizePE32*uintptr(edgeIndex))), byteCount)
}

type floorEdgeCatalog struct {
	count       *uint32
	definitions *[server.FloorEdgeDefinitionLimit]server.FloorEdgeDefinition
	imageTables *[server.FloorEdgeDefinitionLimit]unsafe.Pointer
}

func floorEdgeCatalogInWorld(world *server.Server) floorEdgeCatalog {
	if world == nil {
		return floorEdgeCatalog{
			count:       thingEdgeCountCell411850(),
			definitions: memmap.PtrT[[server.FloorEdgeDefinitionLimit]server.FloorEdgeDefinition](0x85B3FC, floorEdgeDefinitionsOffset_8623E0),
			imageTables: &clientDisplayStorageNative.floorEdgeImageTables_862400,
		}
	}
	edges := &world.FloorEdges
	return floorEdgeCatalog{count: &edges.Count, definitions: &edges.Definitions, imageTables: &edges.ImageTables}
}

func (edges floorEdgeCatalog) activeCount() int {
	return max(0, min(int(int32(*edges.count)), len(edges.definitions)))
}

// The PE32 EDGE rows at 008623E0 end where FLOR starts at 008632E0.
// Both tables supply the extent bytes when an original selector spans them.
func floorEdgeExtentsInWorld(world *server.Server, edgeIndex int32) (x, y byte, ok bool) {
	if world == nil || uint32(edgeIndex) >= server.FloorEdgeDefinitionLimit+server.FloorTileDefinitionLimit {
		return 0, 0, false
	}
	if edgeIndex < server.FloorEdgeDefinitionLimit {
		def := &world.FloorEdges.Definitions[edgeIndex]
		return def.VariantExtentX, def.VariantExtentY, true
	}
	tile := &world.FloorTiles.Definitions[edgeIndex-server.FloorEdgeDefinitionLimit]
	return tile.VariantColumns, tile.VariantRows, true
}
func packFloorSolidColor(red, green, blue byte) uint32 {
	// GAME.EXE 00411618 delegates to the active RGB packer. The RGB555
	// path at 004351C0 narrows each channel to a byte and repeats the pixel.
	return noxcolor.RGB5551Color(red, green, blue).Color32()
}

type thingParserServices411540 struct {
	FloorNeedsTexture   func(*server.TileDef) int32
	ReadAudioDefinition func(*binfile.MemFile, unsafe.Pointer) int32
}

var thingParserServicesCurrent411540 *thingParserServices411540

func pushThingParserServices411540(services *thingParserServices411540) func() {
	previous := thingParserServicesCurrent411540
	thingParserServicesCurrent411540 = services
	return func() {
		if thingParserServicesCurrent411540 != services {
			panic("thing parser observer pop order")
		}
		thingParserServicesCurrent411540 = previous
	}
}
func checkFloorTextureRequirement(definition *server.TileDef) int32 {
	if services := thingParserServicesCurrent411540; services != nil && services.FloorNeedsTexture != nil {
		return services.FloorNeedsTexture(definition)
	}
	return floorNeedsTexture_4117E0(definition)
}
func readThingAudioDefinition(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	if services := thingParserServicesCurrent411540; services != nil && services.ReadAudioDefinition != nil {
		return services.ReadAudioDefinition(file, scratch)
	}
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return readClientAUDDefinition_452BD0(file, scratch)
}
