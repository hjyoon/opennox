package server

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const FloorTileDefinitionLimit = 176

type TileDef struct {
	NameBuf             [32]byte       // PE32 offset 0x00.
	ImageReferences     unsafe.Pointer // PE32 offset 0x20. Native image reference table installed at 00485C3F.
	FootstepMaterial    int32          // PE32 offset 0x24. Surface material selected for running and walking sounds.
	SurfaceFlags        int32          // PE32 offset 0x28. Stored at 00411686. Stock Lava carries 0x1000.
	VariantCount        uint16         // PE32 offset 0x2C. Column count times row count, checked at 0041103B.
	ImageIndexOffset    uint16         // PE32 offset 0x2E. Base index added to the placed tile's variation.
	SolidColor          uint32         // PE32 offset 0x30. Fill color used by the untextured tile renderer.
	VariantColumns      byte           // PE32 offset 0x34. Wraps the horizontal brush coordinate at 0051DB24.
	VariantRows         byte           // PE32 offset 0x35. Wraps the vertical brush coordinate at 0051DB45.
	ImagesPerVariant    byte           // PE32 offset 0x36. Multiplies the number of image references at 00411760.
	SurfaceTag          byte           // PE32 offset 0x37. Stored at 00411719. Stock Water and WaterNoTeleport carry 4.
	SurfaceTagCopy      byte           // PE32 offset 0x38. GAME.EXE 0041171F writes the same tag.
	ReservedVariantByte byte           // PE32 offset 0x39. GAME.EXE 004116A1 stores the byte before the row and column counts.
	TextureFlags        byte           // PE32 offset 0x3A. Bit zero marks floors that require texturing.
	reservedTail        byte           // PE32 offset 0x3B. The FLOR parser leaves it intact.
}

func (t *TileDef) Name() string {
	return alloc.GoStringS(t.NameBuf[:])
}

// FloorTileDefinitions retains the table layout used by the optional C ABI.
type FloorTileDefinitions struct {
	Count       uint32                            // GAME.EXE 00611C44.
	Definitions [FloorTileDefinitionLimit]TileDef // GAME.EXE 008632E0, PE32 stride 0x3C.
}

func (t *FloorTileDefinitions) Active() []TileDef {
	return t.Definitions[:max(0, min(int(int32(t.Count)), len(t.Definitions)))]
}

func (t *FloorTileDefinitions) FreeImages() {
	active := t.Active()
	for i := range active {
		alloc.FreeWithCRT(active[i].ImageReferences)
		active[i].ImageReferences = nil
	}
}

type worldFloorTiles struct {
	FloorTileDefinitions
	lookupInitialized bool
	teleportBlocked   [5]int32 // GAME.EXE 0058D794.
	transparent       int32    // GAME.EXE 005BF148.
}

func (t *worldFloorTiles) initLookup() {
	if !t.lookupInitialized {
		t.teleportBlocked = [5]int32{-1, -1, -1, -1, -1}
		t.transparent = -1
		t.lookupInitialized = true
	}
}

func (t *worldFloorTiles) TeleportBlockedIndices() *[5]int32 {
	t.initLookup()
	return &t.teleportBlocked
}

func (t *worldFloorTiles) TransparentTileIndex() *int32 {
	t.initLookup()
	return &t.transparent
}
