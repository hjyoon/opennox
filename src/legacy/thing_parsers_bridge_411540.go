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

// GAME.EXE 00411850 fills the 60-byte rows at 008623E0. Multibyte fields
// are little-endian, and the renderer's native image table lives in floorEdgeImageTables_862400.
type floorEdgeDefinitionPE32 struct {
	Name                [32]byte // 0x00. The parser writes through the first NUL.
	ImageReferences     [4]byte  // 0x20. Original image table pointer, read at 0048194B.
	SurfaceMaterial     [4]byte  // 0x24. Stock edge material codes share the floor material values.
	ReservedSurfaceWord [4]byte  // 0x28. Stored at 0041190A and zero in the stock archive.
	VariantCount        [2]byte  // 0x2C. Twice the sum of the X and Y extents.
	ImageBaseIndex      [2]byte  // 0x2E. Base index added to the placed edge variation at 00481944.
	reservedColor       [4]byte  // 0x30. The edge parser leaves the floor color slot intact.
	VariantExtentX      byte     // 0x34. Read at 00543EC3 to select a placed variant.
	VariantExtentY      byte     // 0x35. Read at 00543EC9 to select a placed variant.
	ImagesPerVariant    byte     // 0x36. Multiplies the extent sum at 00411A05.
	SurfaceTag          byte     // 0x37. Stock WaterEdge carries 4.
	SurfaceTagCopy      byte     // 0x38. Receives the same tag at 00411971.
	ReservedVariantByte byte     // 0x39. Stored at 00411925 before ImagesPerVariant.
	reservedTail        [2]byte  // 0x3A. The edge parser leaves these bytes intact.
}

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
	return game2AudioParseAUD452BD0(file, scratch)
}
