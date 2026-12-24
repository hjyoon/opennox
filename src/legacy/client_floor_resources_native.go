package legacy

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	floorTextureNamePrefix_6F7A7C = 0x6F7A7C - 0x5D4594
	edgeTextureNamePrefix_6F7A80  = 0x6F7A80 - 0x5D4594
)

// GAME.EXE resolves entries in wire order at 00485CB9 and 00485EEB. The
// separately allocated table holds handles to images owned by the sprite bag.
func readFloorImageRefs(file *binfile.MemFile, scratch []byte, imageCount int, externalImageType, namePrefix byte) (*noxrender.ImageHandle, bool) {
	return readFloorImageRefsFromBag(nil, file, scratch, imageCount, externalImageType, namePrefix)
}

func readFloorImageRefsFromBag(bag *noxrender.RenderSprites, file *binfile.MemFile, scratch []byte, imageCount int, externalImageType, namePrefix byte) (*noxrender.ImageHandle, bool) {
	if imageCount < 0 || imageCount > len(file.Data())/4 || (imageCount > 0 && len(scratch) == 0) {
		return nil, false
	}
	imageTable, free := alloc.Calloc(max(imageCount, 1), unsafe.Sizeof(noxrender.ImageHandle(nil)))
	if imageTable == nil {
		return nil, false
	}
	firstImage := (*noxrender.ImageHandle)(imageTable)
	references := unsafe.Slice(firstImage, imageCount)
	for slot := range references {
		if len(file.Data()) < 4 {
			free()
			return nil, false
		}
		imageIndex := file.ReadI32()
		scratch[0] = namePrefix
		var externalImageName string
		if uint32(imageIndex) == thingExternalImageIndex {
			if len(file.Data()) < 2 {
				free()
				return nil, false
			}
			externalImageType = file.ReadU8()
			nameLength := int(file.ReadU8())
			if nameLength >= len(scratch) || nameLength > len(file.Data()) {
				free()
				return nil, false
			}
			copy(scratch, file.Data()[:nameLength])
			scratch[nameLength] = 0
			file.Skip(nameLength)
			externalImageName = alloc.GoStringS(scratch[:nameLength])
		}
		if bag == nil {
			bag = GetClient().R2().GetBag()
		}
		references[slot] = bag.ImageRef(int(imageIndex), externalImageType, externalImageName).C()
	}
	return firstImage, true
}

// readFloorTileImages_485B30 resolves a FLOR record against the registered
// floor definitions at 008632E0. GAME.EXE PE32 file offset 0x085B30.
func readFloorTileImages_485B30(file *binfile.MemFile, scratch []byte) int {
	return readFloorTileImages(nil, nil, file, scratch)
}

func readFloorTileImages(world *server.Server, bag *noxrender.RenderSprites, file *binfile.MemFile, scratch []byte) int {
	if len(file.Data()) < thingDefinitionCountSize+1 {
		return 0
	}
	file.Skip(thingDefinitionCountSize)
	nameBytes, err := file.ReadBytes8()
	if err != nil {
		return 0
	}
	floorName := alloc.GoStringS(nameBytes)
	tiles := floorTileDefinitionsInWorld(world).Active()
	definitionIndex := -1
	for candidate := range tiles {
		if tiles[candidate].Name() == floorName {
			definitionIndex = candidate
			break
		}
	}
	_, debug := os.LookupEnv("NOX_DEBUG_THINGS")
	if debug {
		fmt.Fprintf(os.Stderr, "[things-floor] name=%s len=%d\n", floorName, len(nameBytes))
	}
	const fieldsBeforeVariants = 3 + 4 + 4 + 1 // RGB, material, flags, reserved variant byte.
	if definitionIndex < 0 || len(file.Data()) < fieldsBeforeVariants+4 {
		return 0
	}
	file.Skip(fieldsBeforeVariants)
	variantRows, variantColumns, imagesPerVariant := file.ReadU8(), file.ReadU8(), file.ReadU8()
	file.Skip(1) // Surface tag.
	imageCount := int(variantRows) * int(variantColumns) * int(imagesPerVariant)
	if debug {
		fmt.Fprintf(os.Stderr, "[things-floor] index=%d type=%d width=%d height=%d count=%d\n",
			definitionIndex, variantRows, variantColumns, imagesPerVariant, imageCount)
	}
	prefix := memmap.Uint8(0x5D4594, floorTextureNamePrefix_6F7A7C)
	images, ok := readFloorImageRefsFromBag(bag, file, scratch, imageCount, variantRows, prefix)
	if !ok {
		return 0
	}
	replaceFloorImageTable(&tiles[definitionIndex].ImageReferences, images)
	invalidateFloorFrameResources(world)
	if debug {
		fmt.Fprintf(os.Stderr, "[things-floor] images=%p\n[things-floor] done index=%d\n", images, definitionIndex)
	}
	return 1
}

// readFloorEdgeImages_485D40 resolves an EDGE record against the registered
// edge definitions at 008623E0. GAME.EXE PE32 file offset 0x085D40.
func readFloorEdgeImages_485D40(file *binfile.MemFile, scratch []byte) int {
	return readFloorEdgeImages(nil, nil, file, scratch)
}

func readFloorEdgeImages(world *server.Server, bag *noxrender.RenderSprites, file *binfile.MemFile, scratch []byte) int {
	if len(file.Data()) < thingDefinitionCountSize+1 {
		return 0
	}
	file.Skip(thingDefinitionCountSize)
	nameBytes, err := file.ReadBytes8()
	if err != nil {
		return 0
	}
	edgeName := alloc.GoStringS(nameBytes)
	edges := floorEdgeCatalogInWorld(world)
	definitionIndex := -1
	for candidate := range edges.activeCount() {
		name := edges.definitions[candidate].Name[:]
		if alloc.GoStringS(name) == edgeName {
			definitionIndex = candidate
			break
		}
	}
	const fieldsBeforeVariants = 4 + 4 + 1 // Material, reserved surface word, reserved variant byte.
	if definitionIndex < 0 || len(file.Data()) < fieldsBeforeVariants+5 {
		return 0
	}
	file.Skip(fieldsBeforeVariants)
	imagesPerVariant := file.ReadU8()
	file.Skip(1) // Surface tag.
	if formatFlag := file.ReadU8(); formatFlag == 1 {
		return 0
	}
	variantExtentY, variantExtentX := file.ReadU8(), file.ReadU8()
	imageCount := 2 * int(imagesPerVariant) * (int(variantExtentX) + int(variantExtentY))
	prefix := memmap.Uint8(0x5D4594, edgeTextureNamePrefix_6F7A80)
	images, ok := readFloorImageRefsFromBag(bag, file, scratch, imageCount, imagesPerVariant, prefix)
	if !ok {
		return 0
	}
	if len(file.Data()) < 4 || file.ReadU32() != thingSectionEnd {
		freeDrawMemory(unsafe.Pointer(images))
		return 0
	}
	replaceFloorImageTable(&edges.imageTables[definitionIndex], images)
	invalidateFloorFrameResources(world)
	edges.definitions[definitionIndex].ImageReferences = [4]byte{}
	return 1
}

func replaceFloorImageTable(owner *unsafe.Pointer, images *noxrender.ImageHandle) {
	freeDrawMemory(*owner)
	*owner = unsafe.Pointer(images)
}

func invalidateFloorBuffer_486060() uint32 {
	SetFloorBufferDirty_6F7A78(1)
	lastRowByteOffset := (floorTileRows - 1) * clientDisplayStorageNative.floorBufferByteStride_973CA8
	pixelByteShift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	*memmap.PtrUint32(FloorTileRowTablesBase_973CE0, floorTileEndByteOffset_973E58) = lastRowByteOffset + uint32(floorTileRows)<<pixelByteShift
	return lastRowByteOffset
}

func InvalidateFloorBuffer_486060() {
	invalidateFloorBuffer_486060()
}

// FreeFloorTileImages_485CF0 clears each floor definition's image table.
// GAME.EXE PE32 file offset 0x085CF0.
func FreeFloorTileImages_485CF0() {
	FreeFloorTileImagesInWorld_485CF0(nil)
}

func FreeFloorTileImagesInWorld_485CF0(world *server.Server) {
	invalidateFloorFrameResources(world)
	floorTileDefinitionsInWorld(world).FreeImages()
}

func ResetFloorDefinitionsInWorld_611C44(world *server.Server) {
	FreeFloorTileImagesInWorld_485CF0(world)
	floorTileDefinitionsInWorld(world).Count = 0
}

// FreeFloorEdgeImages_485F30 clears each edge definition's image table.
// GAME.EXE PE32 file offset 0x085F30.
func FreeFloorEdgeImages_485F30() {
	FreeFloorEdgeImagesInWorld_485F30(nil)
}

func FreeFloorEdgeImagesInWorld_485F30(world *server.Server) {
	invalidateFloorFrameResources(world)
	edges := floorEdgeCatalogInWorld(world)
	count := edges.activeCount()
	server.FreeFloorEdgeImageTables(edges.definitions[:count], edges.imageTables[:count])
}

func ResetFloorEdgeDefinitionsInWorld_611C48(world *server.Server) {
	FreeFloorEdgeImagesInWorld_485F30(world)
	*floorEdgeCatalogInWorld(world).count = 0
}

func ReadFloorTileImages_485B30(file *binfile.MemFile, scratch []byte) int {
	return ReadFloorTileImagesInWorld_485B30(nil, nil, file, scratch)
}

func ReadFloorTileImagesInWorld_485B30(world *server.Server, bag *noxrender.RenderSprites, file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return readFloorTileImages(world, bag, file, scratch[:256])
}

func Nox_thing_read_edge_485D40(file *binfile.MemFile, scratch []byte) int {
	return ReadFloorEdgeImagesInWorld_485D40(nil, nil, file, scratch)
}

func ReadFloorEdgeImagesInWorld_485D40(world *server.Server, bag *noxrender.RenderSprites, file *binfile.MemFile, scratch []byte) int {
	if cap(scratch) < 256*1024 {
		panic(cap(scratch))
	}
	return readFloorEdgeImages(world, bag, file, scratch[:256])
}
