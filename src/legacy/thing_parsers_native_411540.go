package legacy

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"unsafe"

	"github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	thingDefinitionCountSize = 4
	thingExternalImageIndex  = 0xFFFFFFFF
	thingSectionEnd          = 0x454E4420 // "END "
	thingAudioSettingsSize   = 9
)

// A failed read consumes the remaining input and retains writes made to
// earlier fields. Legacy memfile offsets are relative to the archive start.
type thingParserCursor struct {
	file  *binfile.MemFile
	valid bool
}

func newThingParserCursor(file *binfile.MemFile) *thingParserCursor {
	_, valid := file.CheckedOffset()
	return &thingParserCursor{file: file, valid: valid}
}

func (cursor *thingParserCursor) take(size int) []byte {
	if !cursor.valid {
		return nil
	}
	remaining := cursor.file.Data()
	if size < 0 || size > len(remaining) {
		cursor.valid = false
		cursor.file.Skip(len(remaining))
		return nil
	}
	if size == 0 {
		return nil
	}
	cursor.file.Skip(size)
	return remaining[:size]
}

func (cursor *thingParserCursor) skip(size int) { cursor.take(size) }

func (cursor *thingParserCursor) u8() byte {
	field := cursor.take(1)
	if !cursor.valid {
		return 0
	}
	return field[0]
}

func (cursor *thingParserCursor) i16() int16 {
	field := cursor.take(2)
	if !cursor.valid {
		return 0
	}
	return int16(binary.LittleEndian.Uint16(field))
}

func (cursor *thingParserCursor) u32() uint32 {
	field := cursor.take(4)
	if !cursor.valid {
		return 0
	}
	return binary.LittleEndian.Uint32(field)
}

func (cursor *thingParserCursor) alignedCount() byte {
	if !cursor.valid {
		return 0
	}
	const wordSize = 8
	offset, _ := cursor.file.CheckedOffset()
	cursor.skip((-offset) & (wordSize - 1))
	countWord := cursor.take(wordSize)
	if !cursor.valid {
		return 0
	}
	return countWord[0]
}

func (cursor *thingParserCursor) skipString8() {
	length := cursor.u8()
	cursor.skip(int(length))
}

func (cursor *thingParserCursor) skipImageReference() {
	imageIndex := cursor.u32()
	if imageIndex == thingExternalImageIndex {
		cursor.skip(1) // External image type.
		cursor.skipString8()
	}
}

func (cursor *thingParserCursor) copyString8(scratch unsafe.Pointer, terminate bool) bool {
	length := cursor.u8()
	text := cursor.take(int(length))
	return cursor.valid && copyThingParserScratch(scratch, text, terminate)
}

func (cursor *thingParserCursor) readEndMarker() int32 {
	if marker := cursor.u32(); cursor.valid && marker == thingSectionEnd {
		return 1
	}
	return 0
}

// The exported scratch ABI requires at least 256 bytes for a byte-length
// string plus its terminator. An empty unterminated copy needs no buffer.
func copyThingParserScratch(scratch unsafe.Pointer, data []byte, terminate bool) bool {
	size := len(data)
	if terminate {
		size++
	}
	if size == 0 {
		return true
	}
	if scratch == nil {
		return false
	}
	out := unsafe.Slice((*byte)(scratch), size)
	copy(out, data)
	if terminate {
		out[len(data)] = 0
	}
	runtime.KeepAlive(scratch)
	return true
}

func readFloorDefinition_411540(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	return readFloorDefinition(file, scratch, floorTileStorage)
}

func readFloorDefinition(file *binfile.MemFile, scratch unsafe.Pointer, tiles *server.FloorTileDefinitions) int32 {
	definitionIndex := tiles.Count
	if definitionIndex >= uint32(len(tiles.Definitions)) {
		return 0
	}
	definition := &tiles.Definitions[definitionIndex]
	cursor := newThingParserCursor(file)
	cursor.skip(thingDefinitionCountSize)
	nameLength := cursor.u8()
	if !cursor.valid || int(nameLength) >= len(definition.NameBuf) {
		return 0
	}
	name := cursor.take(int(nameLength))
	if !cursor.valid {
		return 0
	}
	if endOfName := bytes.IndexByte(name, 0); endOfName >= 0 {
		name = name[:endOfName]
	}
	// The original strncpy pads the first 31 bytes and preserves byte 31.
	nameField := definition.NameBuf[:len(definition.NameBuf)-1]
	clear(nameField)
	copy(nameField, name)

	rgb := cursor.take(3)
	if !cursor.valid {
		return 0
	}
	if rgb[0] == 255 && rgb[1] == 0 && rgb[2] == 255 {
		definition.SolidColor = noxcolor.Transparent32RGBA5551
	} else {
		definition.SolidColor = packFloorSolidColor(rgb[0], rgb[1], rgb[2])
	}
	definition.TextureFlags = 0
	if bytes.IndexByte(definition.NameBuf[:], 0) < 0 {
		return 0
	}
	if checkFloorTextureRequirement(definition) == 1 {
		definition.TextureFlags |= 1
	}

	footstepMaterial := cursor.u32()
	if !cursor.valid {
		return 0
	}
	definition.FootstepMaterial = int32(footstepMaterial)
	surfaceFlags := cursor.u32()
	if !cursor.valid {
		return 0
	}
	definition.SurfaceFlags = int32(surfaceFlags)
	reservedVariantByte := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.ReservedVariantByte = reservedVariantByte
	variantRows := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.VariantRows = variantRows
	variantColumns := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.VariantColumns = variantColumns
	imagesPerVariant := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.ImagesPerVariant = imagesPerVariant
	definition.ImageIndexOffset = 0
	surfaceTag := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.SurfaceTag, definition.SurfaceTagCopy = surfaceTag, surfaceTag
	definition.VariantCount = uint16(variantColumns) * uint16(variantRows)
	imageCount := int(definition.VariantCount) * int(imagesPerVariant)
	definition.ImageReferences = nil
	for image := 0; image < imageCount; image++ {
		imageIndex := cursor.u32()
		if !cursor.valid {
			return 0
		}
		prefix := memmap.Uint8(0x5D4594, floorImageScratchPrefix_611C4C)
		if !copyThingParserScratch(scratch, []byte{prefix}, false) {
			return 0
		}
		if imageIndex == thingExternalImageIndex {
			cursor.skip(1) // External image type.
			if !cursor.copyString8(scratch, true) {
				return 0
			}
		}
	}
	tiles.Count++
	runtime.KeepAlive(file)
	runtime.KeepAlive(scratch)
	return 1
}

func readFloorEdgeDefinition_411850(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	return readFloorEdgeDefinition(file, scratch, floorEdgeCatalogInWorld(nil))
}

func readFloorEdgeDefinition(file *binfile.MemFile, scratch unsafe.Pointer, edges floorEdgeCatalog) int32 {
	edgeIndex := *edges.count
	if edgeIndex >= uint32(len(edges.definitions)) {
		return 0
	}
	cursor := newThingParserCursor(file)
	cursor.skip(thingDefinitionCountSize)
	nameLength := cursor.u8()
	if !cursor.valid || int(nameLength) >= len(floorEdgeDefinitionPE32{}.Name) {
		return 0
	}
	name := cursor.take(int(nameLength))
	if !cursor.valid {
		return 0
	}
	definition := &edges.definitions[edgeIndex]
	// The file consumes the length-prefixed name, and strcpy stops at its first NUL.
	if endOfName := bytes.IndexByte(name, 0); endOfName >= 0 {
		name = name[:endOfName]
	}
	copy(definition.Name[:], name)
	definition.Name[len(name)] = 0

	surfaceMaterial := cursor.u32()
	if !cursor.valid {
		return 0
	}
	binary.LittleEndian.PutUint32(definition.SurfaceMaterial[:], surfaceMaterial)
	reservedSurfaceWord := cursor.u32()
	if !cursor.valid {
		return 0
	}
	binary.LittleEndian.PutUint32(definition.ReservedSurfaceWord[:], reservedSurfaceWord)
	reservedVariantByte := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.ReservedVariantByte = reservedVariantByte
	imagesPerVariant := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.ImagesPerVariant = imagesPerVariant
	definition.ImageBaseIndex = [2]byte{}
	surfaceTag := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.SurfaceTag, definition.SurfaceTagCopy = surfaceTag, surfaceTag
	formatFlag := cursor.u8()
	if !cursor.valid || formatFlag == 1 {
		return 0
	}
	variantExtentY := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.VariantExtentY = variantExtentY
	variantExtentX := cursor.u8()
	if !cursor.valid {
		return 0
	}
	definition.VariantExtentX = variantExtentX
	variantCount := 2 * (uint16(variantExtentX) + uint16(variantExtentY))
	binary.LittleEndian.PutUint16(definition.VariantCount[:], variantCount)
	definition.ImageReferences = [4]byte{}
	edges.imageTables[edgeIndex] = nil

	imageCount := int(variantCount) * int(imagesPerVariant)
	for image := 0; image < imageCount; image++ {
		imageIndex := cursor.u32()
		if !cursor.valid {
			return 0
		}
		prefix := memmap.Uint8(0x5D4594, edgeImageScratchPrefix_611C50)
		if !copyThingParserScratch(scratch, []byte{prefix}, false) {
			return 0
		}
		if imageIndex == thingExternalImageIndex {
			cursor.skip(1) // External image type.
			if !cursor.copyString8(scratch, true) {
				return 0
			}
		}
	}
	if cursor.readEndMarker() == 0 {
		return 0
	}
	(*edges.count)++
	runtime.KeepAlive(file)
	runtime.KeepAlive(scratch)
	return 1
}

func (cursor *thingParserCursor) skipAudioDefinition() bool {
	cursor.skipString8() // Sound event name.
	cursor.skip(thingAudioSettingsSize)
	for {
		sampleNameLength := cursor.u8()
		if !cursor.valid {
			return false
		}
		if sampleNameLength == 0 {
			return true
		}
		cursor.skip(int(sampleNameLength))
	}
}

func skipAudioDefinitions_414D40(file *binfile.MemFile) int32 {
	cursor := newThingParserCursor(file)
	definitionCount := int32(cursor.u32())
	if !cursor.valid {
		return 0
	}
	for definition := int32(0); definition < definitionCount; definition++ {
		if !cursor.skipAudioDefinition() {
			return 0
		}
	}
	return 1
}

func skipFloorDefinition_414DB0(file *binfile.MemFile) int32 {
	cursor := newThingParserCursor(file)
	cursor.skip(thingDefinitionCountSize)
	cursor.skipString8()       // Floor name.
	cursor.skip(3 + 4 + 4 + 1) // RGB, footstep material, surface flags, reserved variant byte.
	variantRows, variantColumns, imagesPerVariant := cursor.u8(), cursor.u8(), cursor.u8()
	cursor.skip(1) // Surface tag.
	imageCount := int(variantRows) * int(variantColumns) * int(imagesPerVariant)
	for image := 0; image < imageCount; image++ {
		cursor.skipImageReference()
		if !cursor.valid {
			return 0
		}
	}
	return cursor.readEndMarker()
}

func skipFloorEdgeDefinition_414E70(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	cursor := newThingParserCursor(file)
	cursor.skip(thingDefinitionCountSize)
	if !cursor.copyString8(scratch, false) {
		return 0
	}
	cursor.skip(4 + 4 + 1) // Surface material, reserved surface word, reserved variant byte.
	imagesPerVariant := cursor.u8()
	cursor.skip(1) // Surface tag.
	formatFlag := cursor.u8()
	if !cursor.valid || formatFlag == 1 {
		return 0
	}
	variantExtentY, variantExtentX := cursor.u8(), cursor.u8()
	imageCount := 2 * int(imagesPerVariant) * (int(variantExtentX) + int(variantExtentY))
	for image := 0; image < imageCount; image++ {
		cursor.skipImageReference()
		if !cursor.valid {
			return 0
		}
	}
	return cursor.readEndMarker()
}

func skipWallDefinition_414F60(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	cursor := newThingParserCursor(file)
	cursor.skip(thingDefinitionCountSize)
	if !cursor.copyString8(scratch, true) {
		return 0
	}
	cursor.skip(3*4 + 2) // Flags, material words, reserved byte, and health.
	brickCount := cursor.alignedCount()
	for brick := 0; brick < int(brickCount); brick++ {
		if brick >= 8 || !cursor.copyString8(scratch, true) {
			return 0
		}
	}
	for sound := 0; sound < 3; sound++ {
		// The sound names are serialized in open, close, break order.
		if !cursor.copyString8(scratch, true) {
			return 0
		}
	}
	cursor.skip(1) // Variation period.
	for direction := server.WallDirUp; direction <= server.WallDirLeftHalfArrowUp; direction++ {
		variationCount := cursor.alignedCount()
		if !cursor.valid {
			return 0
		}
		for variation := 0; variation < int(variationCount); variation++ {
			for sprite := 0; sprite < 4; sprite++ {
				cursor.skip(2 * 4) // X and Y draw offsets.
				cursor.skipImageReference()
				if !cursor.valid {
					return 0
				}
			}
		}
	}
	return cursor.readEndMarker()
}

func skipSpellDefinitions_415100(file *binfile.MemFile) int32 {
	cursor := newThingParserCursor(file)
	definitionCount := int32(cursor.u32())
	if !cursor.valid {
		return 0
	}
	for definition := int32(0); definition < definitionCount; definition++ {
		cursor.skipString8() // Spell ID.
		cursor.skip(1 + 2)   // Mana cost and price.
		cursor.skipString8() // Length-prefixed phoneme sequence.
		for icon := 0; icon < 2; icon++ {
			cursor.skipImageReference()
		}
		cursor.skip(4)       // Spell flags.
		cursor.skipString8() // Title string ID.
		descriptionLength := cursor.i16()
		cursor.skip(int(descriptionLength))
		for sound := 0; sound < 3; sound++ {
			// The sound names are serialized in cast, on, off order.
			cursor.skipString8()
		}
		if !cursor.valid {
			return 0
		}
	}
	return 1
}

func skipImageResources_415240(file *binfile.MemFile) int32 {
	cursor := newThingParserCursor(file)
	resourceCount := int32(cursor.u32())
	if !cursor.valid {
		return 0
	}
	for resource := int32(0); resource < resourceCount; resource++ {
		cursor.skipString8() // Image resource name.
		resourceKind := cursor.u8()
		imageCount := byte(1)
		if resourceKind == ImageRefAnimated {
			imageCount = cursor.u8()
			cursor.skip(1)       // Frame delay.
			cursor.skipString8() // Animation playback mode.
		}
		for image := 0; image < int(imageCount); image++ {
			cursor.skipImageReference()
			if !cursor.valid {
				return 0
			}
		}
		if !cursor.valid {
			return 0
		}
	}
	return 1
}

func skipAbilityDefinitions_415320(file *binfile.MemFile) int32 {
	cursor := newThingParserCursor(file)
	definitionCount := int32(cursor.u32())
	if !cursor.valid {
		return 0
	}
	for definition := int32(0); definition < definitionCount; definition++ {
		cursor.skipString8() // Ability ID.
		cursor.skip(1)       // Ability flags.
		for icon := 0; icon < 3; icon++ {
			cursor.skipImageReference()
		}
		cursor.skipString8() // Name string ID.
		descriptionLength := cursor.i16()
		cursor.skip(int(descriptionLength))
		for sound := 0; sound < 3; sound++ {
			// The sound names are serialized in invoke, activate, deactivate order.
			cursor.skipString8()
		}
		if !cursor.valid {
			return 0
		}
	}
	return 1
}

func readAudioDefinitions_415660(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	cursor := newThingParserCursor(file)
	definitionCount := int32(cursor.u32())
	if !cursor.valid {
		return 0
	}
	for definition := int32(0); definition < definitionCount; definition++ {
		// Check that the whole record fits before calling the audio decoder
		// with the live cursor. A short record consumes the remaining input.
		probeFile := *file
		probe := newThingParserCursor(&probeFile)
		if !probe.skipAudioDefinition() {
			file.Skip(len(file.Data()))
			return 0
		}
		if scratch == nil || readThingAudioDefinition(file, scratch) == 0 {
			return 0
		}
		if _, valid := file.CheckedOffset(); !valid {
			return 0
		}
	}
	runtime.KeepAlive(file)
	runtime.KeepAlive(scratch)
	return 1
}
