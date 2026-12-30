package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	floorTileRows = 46

	// GAME.EXE 00485F8F initializes the three PE32 scanline tables. Each
	// table has 46 active uint32 entries and the starts are 192 bytes apart.
	FloorTileRowTablesBase_973CE0         = 0x973CE0
	FloorTileRowSourceStartsOffset_973CE0 = 0x973CE0 - FloorTileRowTablesBase_973CE0 // 004819EA indexes the packed source texture.
	FloorTileRowStartXOffset_973DA0       = 0x973DA0 - FloorTileRowTablesBase_973CE0 // 00481674 offsets the destination X.
	FloorTileRowWidthOffset_973E60        = 0x973E60 - FloorTileRowTablesBase_973CE0 // 00481680 reads the row's pixel count.
	floorTileEndByteOffset_973E58         = 0x973E58 - FloorTileRowTablesBase_973CE0 // 0048164E checks the tile against the buffer end.
	FloorPixelByteShiftOffset_975D28      = 0x975D28 - 0x973F18                      // 004819F3 loads the pixel-to-byte shift.
)

// Pixel commands read by GAME.EXE 00481A5D in the floor edge image.
const (
	floorEdgeRunSkipPixels    = 1
	floorEdgeRunLiteralPixels = 2
	floorEdgeRunTexturePixels = 3
)

var floorBufferStart_973CA0, floorBufferEnd_973CD0 unsafe.Pointer

func SetFloorBufferStart_973CA0(start unsafe.Pointer) {
	floorCache = floorFrameCache{}
	floorBufferStart_973CA0 = start
}

func SetFloorBufferEnd_973CD0(end unsafe.Pointer) {
	if end != floorBufferEnd_973CD0 {
		floorCache = floorFrameCache{}
	}
	floorBufferEnd_973CD0 = end
}

func floorTileBuffer() []byte {
	begin, end := floorBufferStart_973CA0, floorBufferEnd_973CD0
	if begin == nil || uintptr(end) <= uintptr(begin) {
		return nil
	}
	return unsafe.Slice((*byte)(begin), int(uintptr(end)-uintptr(begin)))
}

func floorBufferIndex(offset, size int) int {
	if uint(offset) < uint(size) {
		return offset
	}
	index := offset % size
	if index < 0 {
		index += size
	}
	return index
}

// copyFloorSpan_481693 copies packed pixels through the end of the floor
// buffer and resumes at the start. GAME.EXE PE32 file offset 0x081693.
func copyFloorSpan_481693(buffer []byte, destinationOffset int, sourcePixels []byte) {
	destinationIndex := floorBufferIndex(destinationOffset, len(buffer))
	for len(sourcePixels) != 0 {
		copied := copy(buffer[destinationIndex:], sourcePixels)
		sourcePixels = sourcePixels[copied:]
		destinationIndex = 0
	}
}

// copyFloorStamp_476CCE applies the original split copy for an object stamp.
// GAME.EXE PE32 file offset 0x076CCE. Active Go frames record the overwritten
// terrain for restoration after compositing.
func copyFloorStamp_476CCE(buffer []byte, destinationOffset int, spritePixels []byte) {
	if !floorCache.active {
		floorCache.valid = false
		copyFloorSpan_481693(buffer, destinationOffset, spritePixels)
		return
	}
	destinationIndex := floorBufferIndex(destinationOffset, len(buffer))
	for len(spritePixels) > 0 {
		copied := min(len(spritePixels), len(buffer)-destinationIndex)
		end := destinationIndex + copied
		destination := buffer[destinationIndex:end]
		floorCache.stampSpans = append(floorCache.stampSpans, floorStampSpan{start: destinationIndex, end: end})
		floorCache.terrainBeforeStamps = append(floorCache.terrainBeforeStamps, destination...)
		copy(destination, spritePixels[:copied])
		spritePixels = spritePixels[copied:]
		destinationIndex = 0
	}
}

func copyRGB555StampPixels_476D70(dst, src unsafe.Pointer, size uint32) uint16 {
	var last uint16
	offset := 0
	for range size >> 2 {
		from := unsafe.Slice((*byte)(unsafe.Add(src, offset)), 4)
		to := unsafe.Slice((*byte)(unsafe.Add(dst, offset)), 4)
		word := binary.LittleEndian.Uint32(from)
		binary.LittleEndian.PutUint32(to, word)
		last = uint16(word)
		offset += 4
	}
	// SHR ECX, 2 leaves size bit 1 in carry. The copy loop preserves carry.
	if size&2 != 0 {
		from := unsafe.Slice((*byte)(unsafe.Add(src, offset)), 2)
		to := unsafe.Slice((*byte)(unsafe.Add(dst, offset)), 2)
		last = binary.LittleEndian.Uint16(from)
		binary.LittleEndian.PutUint16(to, last)
	}
	return last
}

func dispatchFloorSpanFill_49D1C0(dst unsafe.Pointer, color uint32, size int32) {
	// The Go floor buffer uses the RGB555 target of the original dispatch.
	fillRGB555FloorSpan_49E3C0(dst, color, size)
}

func fillRGB555FloorSpan_49E3C0(dst unsafe.Pointer, color uint32, size int32) {
	if size <= 0 {
		return
	}
	pixels := unsafe.Slice((*byte)(dst), int(size))
	for len(pixels) >= 4 {
		binary.LittleEndian.PutUint32(pixels, color)
		pixels = pixels[4:]
	}
	if len(pixels) >= 2 {
		binary.LittleEndian.PutUint16(pixels, uint16(color))
	}
}

func fillFloorSpan(buffer []byte, offset int, color uint32, size int) {
	index := floorBufferIndex(offset, len(buffer))
	var pattern [4]byte
	binary.LittleEndian.PutUint32(pattern[:], color)
	for i := range size {
		buffer[index] = pattern[i&3]
		index++
		if index == len(buffer) {
			index = 0
		}
	}
}

// floorTileByteOffset_4815E6 uses DWORD arithmetic for the floor ring's origin,
// wrap offsets and stride. GAME.EXE PE32 file offset 0x0815E6.
func floorTileByteOffset_4815E6(worldX, worldY int32, pixelByteShift uint8) int {
	bufferX := int32(legacyWords.floorBufferWrapX_973CC8) + worldX - int32(legacyWords.floorBufferWorldX_973CB8)
	bufferY := int32(legacyWords.floorBufferWrapY_973CCC) + worldY - int32(legacyWords.floorBufferWorldY_973CBC)
	stride := int32(clientDisplayStorageNative.floorBufferByteStride_973CA8)
	return int(stride*bufferY + bufferX<<pixelByteShift)
}

// floorTileScanline_481674 resolves the destination start and width of a
// diamond row. GAME.EXE PE32 file offset 0x081674.
func floorTileScanline_481674(tables []byte, tileByteOffset, row int, pixelByteShift uint8) (byteOffset int, pixelCount uint32) {
	read := binary.LittleEndian.Uint32
	byteOffset = tileByteOffset + row*int(clientDisplayStorageNative.floorBufferByteStride_973CA8) + int(read(tables[FloorTileRowStartXOffset_973DA0+4*row:]))<<pixelByteShift
	pixelCount = read(tables[FloorTileRowWidthOffset_973E60+4*row:])
	return byteOffset, pixelCount
}

// drawTexturedFloorTile_4815E0 copies the packed texture rows into the floor
// diamond. GAME.EXE PE32 file offset 0x0815E0.
func drawTexturedFloorTile_4815E0(tilePosition *image.Point, texturePixels []byte) bool {
	buffer := floorTileBuffer()
	if len(buffer) == 0 || len(texturePixels) == 0 {
		return false
	}
	pixelByteShift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	tileByteOffset := floorTileByteOffset_4815E6(int32(tilePosition.X), int32(tilePosition.Y), pixelByteShift)
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	for row := range floorTileRows {
		scanlineOffset, pixelCount := floorTileScanline_481674(tables, tileByteOffset, row, pixelByteShift)
		scanlineBytes := int(pixelCount) << pixelByteShift
		if scanlineBytes < 0 || scanlineBytes > len(texturePixels) {
			return false
		}
		copyFloorSpan_481693(buffer, scanlineOffset, texturePixels[:scanlineBytes])
		texturePixels = texturePixels[scanlineBytes:]
	}
	return true
}

// drawSolidFloorTile_481770 fills a diamond with its tile definition's
// solid color and reports when texturing is required. GAME.EXE PE32 file
// offset 0x081770.
func drawSolidFloorTile_481770(tilePosition *image.Point, tile *server.TileDef) {
	buffer := floorTileBuffer()
	if len(buffer) == 0 {
		return
	}
	if !Get_nox_client_texturedFloors_154956() && tile.TextureFlags&1 != 0 {
		SetFloorTexturesRequired_6F7A58(1)
	}
	pixelByteShift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	tileByteOffset := floorTileByteOffset_4815E6(int32(tilePosition.X), int32(tilePosition.Y), pixelByteShift)
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	for row := range floorTileRows {
		rowByteOffset, pixelCount := floorTileScanline_481674(tables, tileByteOffset, row, pixelByteShift)
		fillFloorSpan(buffer, rowByteOffset, tile.SolidColor, int(pixelCount)<<pixelByteShift)
	}
}

// floorImageHandleAt reads one entry from a native image reference table.
// GAME.EXE uses four-byte entries at PE32 file offset 0x081935.
func floorImageHandleAt(imageReferences unsafe.Pointer, imageIndex int) noxrender.ImageHandle {
	return *(*noxrender.ImageHandle)(unsafe.Add(imageReferences, uintptr(imageIndex)*unsafe.Sizeof(noxrender.ImageHandle(nil))))
}

// floorImagePixels resolves the archive data for an image handle.
// GAME.EXE checks for a missing handle at PE32 file offset 0x02FB44.
func floorImagePixels(bag *noxrender.RenderSprites, handle noxrender.ImageHandle) []byte {
	if handle == nil {
		return nil
	}
	if bag == nil {
		bag = GetClient().R2().GetBag()
	}
	return bag.AsImage(handle).Pixdata()
}

// drawTexturedFloorEdge_481900 overlays the selected edge mask on a floor
// diamond. GAME.EXE PE32 file offset 0x081900.
func drawTexturedFloorEdge_481900(resources *floorRenderResources, tilePosition *image.Point, edge *tileListNativeNode411350) {
	buffer := floorTileBuffer()
	if tilePosition == nil || edge == nil || uint(edge.TileIndex) >= uint(len(resources.tiles)) ||
		uint(edge.EdgeIndex) >= server.FloorEdgeDefinitionLimit || len(buffer) == 0 {
		return
	}
	tile := &resources.tiles[edge.TileIndex]
	edgeImageReferences := resources.edges.imageTables[edge.EdgeIndex]
	if tile.ImageReferences == nil || edgeImageReferences == nil {
		return
	}
	textureImageIndex := int(edge.TileVariant) + int(tile.ImageIndexOffset)
	edgeBaseIndex := binary.LittleEndian.Uint16(resources.edges.definitions[edge.EdgeIndex].ImageBaseIndex[:])
	edgeImageIndex := int(edge.EdgeVariant) + int(edgeBaseIndex)
	if textureImageIndex < 0 || edgeImageIndex < 0 {
		return
	}
	textureHandle := floorImageHandleAt(tile.ImageReferences, textureImageIndex)
	edgeMaskHandle := floorImageHandleAt(edgeImageReferences, edgeImageIndex)
	*memmap.PtrUint32(0x5D4594, usedFloorEdgeFlagsOffset_83C8E0+4*uintptr(edge.EdgeIndex)) = 1
	edgeMask := floorImagePixels(resources.bag, edgeMaskHandle)
	if len(edgeMask) < 2 {
		return
	}
	texturePixels := floorImagePixels(resources.bag, textureHandle)
	applyFloorEdgeMask_4819D2(buffer, *tilePosition, edgeMask, texturePixels)
}

func applyFloorEdgeMask_4819D2(buffer []byte, tilePosition image.Point, edgeMask, texturePixels []byte) {
	firstRow, lastRow := int(edgeMask[0]), int(edgeMask[1])
	if len(texturePixels) == 0 || firstRow > lastRow || lastRow >= floorTileRows {
		return
	}
	commands := edgeMask[2:]
	pixelByteShift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	tileByteOffset := floorTileByteOffset_4815E6(int32(tilePosition.X), int32(tilePosition.Y), pixelByteShift)
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	textureRowOffset := int(binary.LittleEndian.Uint32(tables[FloorTileRowSourceStartsOffset_973CE0+4*firstRow:])) << pixelByteShift
	for row := firstRow; row <= lastRow; row++ {
		destinationOffset, rowPixels := floorTileScanline_481674(tables, tileByteOffset, row, pixelByteShift)
		textureOffset := textureRowOffset
		pixelsRemaining := int(int32(rowPixels))
		for pixelsRemaining > 0 {
			if len(commands) < 2 {
				return
			}
			runKind, runPixels := commands[0], int(commands[1])
			commands = commands[2:]
			if runPixels > pixelsRemaining {
				return
			}
			runBytes := runPixels << pixelByteShift
			switch runKind {
			case floorEdgeRunSkipPixels:
			case floorEdgeRunLiteralPixels:
				if runBytes < 0 || runBytes > len(commands) {
					return
				}
				copyFloorSpan_481693(buffer, destinationOffset, commands[:runBytes])
				commands = commands[runBytes:]
			case floorEdgeRunTexturePixels:
				if textureOffset < 0 || textureOffset > len(texturePixels) || runBytes < 0 || runBytes > len(texturePixels)-textureOffset {
					return
				}
				copyFloorSpan_481693(buffer, destinationOffset, texturePixels[textureOffset:textureOffset+runBytes])
			default:
				return
			}
			destinationOffset += runBytes
			textureOffset += runBytes
			pixelsRemaining -= runPixels
		}
		textureRowOffset += int(int32(rowPixels)) << pixelByteShift
	}
}

// floorStampWorldPosition_476B66 uses the unsigned image anchors and signed
// drawable height words. GAME.EXE PE32 file offset 0x076B66.
func floorStampWorldPosition_476B66(drawable *client.Drawable, imageOffsetX, imageOffsetY int32) (worldX, worldY int32) {
	anchorX := int32(byte(drawable.ImageAnchorAndBoundsFlag))
	anchorY := int32(byte(drawable.ImageAnchorAndBoundsFlag >> 8))
	elevation := int32(int16(drawable.Elevation))
	spriteZOffset := int32(int16(drawable.SpriteZOffset))
	worldX = int32(drawable.WorldPosition.X) + imageOffsetX - anchorX
	worldY = int32(drawable.WorldPosition.Y) + imageOffsetY - anchorY - elevation - spriteZOffset
	return worldX, worldY
}

// StampDrawableIntoFloor_476AE0 composites a static sprite into the floor
// raster when its bounds and stamp pass allow it. GAME.EXE PE32 offset 0x076AE0.
func StampDrawableIntoFloor_476AE0(_ *noxrender.Viewport, drawable *client.Drawable) {
	buffer := floorTileBuffer()
	if drawable == nil || drawable.DrawData == nil || len(buffer) == 0 {
		return
	}
	var bag *noxrender.RenderSprites
	if floorCache.active {
		bag = floorCache.bag
	}
	sprite := resolveFloorStampImage_476AF1(drawable, bag)
	stampFloorSpritePixels_476B61(buffer, sprite, drawable)
}

// resolveFloorStampImage_476AF1 selects a static or random-frame image from
// the active terrain frame's sprite archive.
func resolveFloorStampImage_476AF1(drawable *client.Drawable, bag *noxrender.RenderSprites) []byte {
	if drawable.DrawFuncPtr == clientDrawParserIDs.static {
		if drawable.ObjClass&object.ClassReadable != 0 && drawable.ObjFlags&object.FlagEnabled == 0 {
			return nil
		}
		return floorImagePixels(bag, (*staticDrawRecord)(drawable.DrawData).image)
	}
	handle, _ := (*randomDrawRecord)(drawable.DrawData).frameImage(drawable.AnimationFrame)
	return floorImagePixels(bag, handle)
}

func stampFloorSpritePixels_476B61(buffer, sprite []byte, drawable *client.Drawable) {
	const spriteHeaderBytes = 17
	if len(sprite) < spriteHeaderBytes {
		return
	}
	read := binary.LittleEndian.Uint32
	spriteWidth, spriteHeight := int32(read(sprite)), int32(read(sprite[4:]))
	worldX, worldY := floorStampWorldPosition_476B66(drawable, int32(read(sprite[8:])), int32(read(sprite[12:])))
	originX, originY := int32(legacyWords.floorBufferWorldX_973CB8), int32(legacyWords.floorBufferWorldY_973CBC)
	if worldX < originX || worldX+spriteWidth >= originX+int32(clientDisplayStorageNative.floorBufferPixelWidth_973CA4) ||
		worldY < originY || worldY+spriteHeight >= originY+int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC) {
		drawable.FloorStampPass = 0
		return
	}
	stampPass := int32(FloorStampPass_5ACD44())
	if stampPass <= 0 {
		drawable.FloorStampPass = 0
	} else if stampPass-int32(drawable.FloorStampPass) <= 1 {
		drawable.FloorStampPass = uint32(stampPass)
		return
	}

	commands := sprite[spriteHeaderBytes:]
	rowOffset := floorTileByteOffset_4815E6(worldX, worldY, 1)
	stride := int(clientDisplayStorageNative.floorBufferByteStride_973CA8)
	for range spriteHeight {
		destinationOffset, pixelsRemaining := rowOffset, spriteWidth
		for pixelsRemaining > 0 {
			if len(commands) < 2 {
				return
			}
			runKind, runPixels := commands[0]&0xf, int32(commands[1])
			commands = commands[2:]
			if runPixels > pixelsRemaining {
				return
			}
			if runPixels == 0 {
				continue
			}
			runBytes := 2 * int(runPixels)
			switch runKind {
			case 1:
				destinationOffset += runBytes
			case 2:
				if runBytes > len(commands) {
					return
				}
				copyFloorStamp_476CCE(buffer, destinationOffset, commands[:runBytes])
				commands = commands[runBytes:]
				destinationOffset += runBytes
			}
			pixelsRemaining -= runPixels
		}
		rowOffset += stride
	}
}
