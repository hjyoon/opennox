package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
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

func copyFloorSpan(buffer []byte, offset int, source []byte) {
	index := floorBufferIndex(offset, len(buffer))
	for len(source) != 0 {
		count := copy(buffer[index:], source)
		source = source[count:]
		index = 0
	}
}

func copyFloorStamp(buffer []byte, offset int, source []byte) {
	if !floorCache.active {
		floorCache.valid = false
		copyFloorSpan(buffer, offset, source)
		return
	}
	index := floorBufferIndex(offset, len(buffer))
	for len(source) > 0 {
		width := min(len(source), len(buffer)-index)
		end := index + width
		dst := buffer[index:end]
		floorCache.stampSpans = append(floorCache.stampSpans, floorStampSpan{start: index, end: end})
		floorCache.terrainBeforeStamps = append(floorCache.terrainBeforeStamps, dst...)
		copy(dst, source[:width])
		source = source[width:]
		index = 0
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

func floorTileBase(worldX, worldY int32, pixelByteShift uint8) int {
	bufferX := int32(legacyWords.floorBufferWrapX_973CC8) + worldX - int32(legacyWords.floorBufferWorldX_973CB8)
	bufferY := int32(legacyWords.floorBufferWrapY_973CCC) + worldY - int32(legacyWords.floorBufferWorldY_973CBC)
	return int(clientDisplayStorageNative.floorBufferByteStride_973CA8)*int(bufferY) + int(bufferX<<pixelByteShift)
}

func floorTileRow(tables []byte, tileBase, row int, pixelByteShift uint8) (byteOffset int, pixelCount uint32) {
	read := binary.LittleEndian.Uint32
	byteOffset = tileBase + row*int(clientDisplayStorageNative.floorBufferByteStride_973CA8) + int(read(tables[FloorTileRowStartXOffset_973DA0+4*row:]))<<pixelByteShift
	pixelCount = read(tables[FloorTileRowWidthOffset_973E60+4*row:])
	return byteOffset, pixelCount
}

func drawTexturedFloorTile(pos *image.Point, handle noxrender.ImageHandle) bool {
	buffer := floorTileBuffer()
	pixels := floorImagePixels(handle)
	if len(buffer) == 0 || len(pixels) == 0 {
		return false
	}
	shift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	base := floorTileBase(int32(pos.X), int32(pos.Y), shift)
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	for row := range floorTileRows {
		offset, count := floorTileRow(tables, base, row, shift)
		size := int(count) << shift
		if size < 0 || size > len(pixels) {
			return false
		}
		copyFloorSpan(buffer, offset, pixels[:size])
		pixels = pixels[size:]
	}
	return true
}

// drawSolidFloorTile_481770 fills a diamond with its tile definition's
// solid color and reports when texturing is required. GAME.EXE PE32 file
// offset 0x081770.
func drawSolidFloorTile_481770(tilePosition *image.Point, tileIndex uint16) {
	tiles := floorTileStorage
	buffer := floorTileBuffer()
	if uint32(tileIndex) >= tiles.count || len(buffer) == 0 {
		return
	}
	tile := &tiles.definitions[tileIndex]
	if !Get_nox_client_texturedFloors_154956() && tile.TextureFlags&1 != 0 {
		SetFloorTexturesRequired_6F7A58(1)
	}
	pixelByteShift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	tileByteOffset := floorTileBase(int32(tilePosition.X), int32(tilePosition.Y), pixelByteShift)
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	for row := range floorTileRows {
		rowByteOffset, pixelCount := floorTileRow(tables, tileByteOffset, row, pixelByteShift)
		fillFloorSpan(buffer, rowByteOffset, tile.SolidColor, int(pixelCount)<<pixelByteShift)
	}
}

func floorDrawImageAt(images unsafe.Pointer, index int) noxrender.ImageHandle {
	return *(*noxrender.ImageHandle)(unsafe.Add(images, uintptr(index)*unsafe.Sizeof(noxrender.ImageHandle(nil))))
}

func floorImagePixels(handle noxrender.ImageHandle) []byte {
	return GetClient().R2().GetBag().AsImage(handle).Pixdata()
}

func drawTexturedFloorEdge(tilePos *image.Point, edge *tileListNativeNode411350) {
	tiles := floorTileStorage
	buffer := floorTileBuffer()
	if tilePos == nil || edge == nil || edge.TileIndex < 0 || uint32(edge.TileIndex) >= tiles.count ||
		edge.EdgeIndex < 0 || edge.EdgeIndex >= 64 || len(buffer) == 0 {
		return
	}
	tile := &tiles.definitions[edge.TileIndex]
	images := clientDisplayStorageNative.edgeImages[edge.EdgeIndex]
	if tile.ImageReferences == nil || images == nil {
		return
	}
	textureImageIndex := int(edge.TileVariant) + int(tile.ImageIndexOffset)
	edgeImageIndex := int(edge.EdgeVariant) + int(memmap.Uint16(0x85B3FC, floorEdgeImageBaseIndexOffset_86240E+floorEdgeDefinitionSizePE32*uintptr(edge.EdgeIndex)))
	if textureImageIndex < 0 || edgeImageIndex < 0 {
		return
	}
	commands := floorImagePixels(floorDrawImageAt(images, edgeImageIndex))
	texture := floorImagePixels(floorDrawImageAt(tile.ImageReferences, textureImageIndex))
	if len(commands) < 2 || len(texture) == 0 {
		return
	}
	firstRow, lastRow := int(commands[0]), int(commands[1])
	if firstRow > lastRow || lastRow >= floorTileRows {
		return
	}
	commands = commands[2:]
	*memmap.PtrUint32(0x5D4594, drawnFloorEdgeFlagsOffset_83C8E0+4*uintptr(edge.EdgeIndex)) = 1
	pixelByteShift := memmap.Uint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	tileBase := floorTileBase(int32(tilePos.X), int32(tilePos.Y), pixelByteShift)
	tables := memmap.Slice(FloorTileRowTablesBase_973CE0, 0)
	read := binary.LittleEndian.Uint32
	for row := firstRow; row <= lastRow; row++ {
		destination, rowPixels := floorTileRow(tables, tileBase, row, pixelByteShift)
		source := int(read(tables[FloorTileRowSourceStartsOffset_973CE0+4*row:])) << pixelByteShift
		pixelsRemaining := int(int32(rowPixels))
		for pixelsRemaining > 0 {
			if len(commands) < 2 {
				return
			}
			runKind, runPixels := commands[0], int(commands[1])
			commands = commands[2:]
			if runPixels == 0 || runPixels > pixelsRemaining {
				return
			}
			runBytes := runPixels << pixelByteShift
			switch runKind {
			case floorEdgeRunSkipPixels:
			case floorEdgeRunLiteralPixels:
				if runBytes < 0 || runBytes > len(commands) {
					return
				}
				copyFloorSpan(buffer, destination, commands[:runBytes])
				commands = commands[runBytes:]
			case floorEdgeRunTexturePixels:
				if source < 0 || source > len(texture) || runBytes < 0 || runBytes > len(texture)-source {
					return
				}
				copyFloorSpan(buffer, destination, texture[source:source+runBytes])
			default:
				return
			}
			destination, source, pixelsRemaining = destination+runBytes, source+runBytes, pixelsRemaining-runPixels
		}
	}
}

func StampDrawableIntoFloor_476AE0(_ *noxrender.Viewport, dr *client.Drawable) {
	buffer := floorTileBuffer()
	if dr == nil || dr.DrawData == nil || len(buffer) == 0 {
		return
	}
	var handle noxrender.ImageHandle
	if dr.DrawFuncPtr == clientDrawParserIDs.static {
		if dr.ObjClass&0x40000 != 0 && dr.ObjFlags&0x1000000 == 0 {
			return
		}
		handle = (*staticDrawRecord)(dr.DrawData).image
	} else {
		data := (*randomDrawRecord)(dr.DrawData)
		if data.images == nil || dr.AnimationFrame >= uint32(data.count) {
			return
		}
		handle = floorDrawImageAt(unsafe.Pointer(data.images), int(dr.AnimationFrame))
	}
	pixels := floorImagePixels(handle)
	if len(pixels) < 17 {
		return
	}
	read := binary.LittleEndian.Uint32
	width, height := int32(read(pixels)), int32(read(pixels[4:]))
	x := int32(read(pixels[8:])) + int32(dr.WorldPosition.X) - int32(byte(dr.ImageAnchorAndBoundsFlag))
	y := int32(read(pixels[12:])) + int32(dr.WorldPosition.Y) - int32(dr.SpriteZOffset) - int32(dr.Elevation) - int32(byte(dr.ImageAnchorAndBoundsFlag>>8))
	originX, originY := int32(legacyWords.floorBufferWorldX_973CB8), int32(legacyWords.floorBufferWorldY_973CBC)
	if x < originX || x+width >= originX+int32(clientDisplayStorageNative.floorBufferPixelWidth_973CA4) ||
		y < originY || y+height >= originY+int32(clientDisplayStorageNative.floorBufferPixelHeight_973CAC) {
		dr.FloorStampPass = 0
		return
	}
	stampPass := int32(FloorStampPass_5ACD44())
	if stampPass <= 0 {
		dr.FloorStampPass = 0
	} else if stampPass-int32(dr.FloorStampPass) <= 1 {
		dr.FloorStampPass = uint32(stampPass)
		return
	}

	runs := pixels[17:]
	rowOffset := floorTileBase(x, y, 1)
	for range height {
		dst, remaining := rowOffset, width
		for remaining > 0 {
			if len(runs) < 2 {
				return
			}
			kind, count := runs[0]&0xf, int32(runs[1])
			runs = runs[2:]
			if count == 0 || count > remaining {
				return
			}
			size := 2 * int(count)
			switch kind {
			case 1:
				dst += size
			case 2:
				if size > len(runs) {
					return
				}
				copyFloorStamp(buffer, dst, runs[:size])
				runs = runs[size:]
				dst += size
			}
			remaining -= count
		}
		rowOffset += int(clientDisplayStorageNative.floorBufferByteStride_973CA8)
	}
}
