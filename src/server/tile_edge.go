package server

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const FloorEdgeDefinitionLimit = 64

// FloorEdgeDefinition preserves the PE32 row written at GAME.EXE 00411850.
// Native image table pointers are kept in FloorEdgeDefinitions.ImageTables.
type FloorEdgeDefinition struct {
	Name                [32]byte // PE32 +0x00. The parser writes through the first NUL.
	ImageReferences     [4]byte  // PE32 +0x20. Original image table pointer.
	SurfaceMaterial     [4]byte  // PE32 +0x24.
	ReservedSurfaceWord [4]byte  // PE32 +0x28. Zero in the stock archive.
	VariantCount        [2]byte  // PE32 +0x2C. Twice the sum of the X and Y extents.
	ImageBaseIndex      [2]byte  // PE32 +0x2E. Added to the placed edge variation.
	reservedColor       [4]byte  // PE32 +0x30. Preserved by the edge parser.
	VariantExtentX      byte     // PE32 +0x34. Read at 00543EC3.
	VariantExtentY      byte     // PE32 +0x35. Read at 00543EC9.
	ImagesPerVariant    byte     // PE32 +0x36.
	SurfaceTag          byte     // PE32 +0x37. Stock WaterEdge uses 4.
	SurfaceTagCopy      byte     // PE32 +0x38.
	ReservedVariantByte byte     // PE32 +0x39.
	reservedTail        [2]byte  // PE32 +0x3A. Preserved by the edge parser.
}

type FloorEdgeDefinitions struct {
	Count       uint32                                        // GAME.EXE 00611C48.
	Definitions [FloorEdgeDefinitionLimit]FloorEdgeDefinition // GAME.EXE 008623E0.
	ImageTables [FloorEdgeDefinitionLimit]unsafe.Pointer
}

func FreeFloorEdgeImageTables(definitions []FloorEdgeDefinition, images []unsafe.Pointer) {
	for i := range definitions {
		alloc.FreeWithCRT(images[i])
		images[i] = nil
		definitions[i].ImageReferences = [4]byte{}
	}
}

func (t *FloorEdgeDefinitions) FreeImages() {
	count := max(0, min(int(int32(t.Count)), len(t.Definitions)))
	FreeFloorEdgeImageTables(t.Definitions[:count], t.ImageTables[:count])
}
