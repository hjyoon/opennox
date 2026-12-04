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
	floorTileRows          = 46
	floorTileRowTableBytes = 48 * 4 // The legacy tables reserve 48 uint32 entries.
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
		floorCache.stamps = append(floorCache.stamps, floorStampSpan{start: index, end: end})
		floorCache.pixels = append(floorCache.pixels, dst...)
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

func floorTileBase(x, y int32, shift uint8) int {
	dx := int32(legacyWords.floorBufferWrapX_973CC8) + x - int32(legacyWords.floorBufferWorldX_973CB8)
	dy := int32(legacyWords.floorBufferWrapY_973CCC) + y - int32(legacyWords.floorBufferWorldY_973CBC)
	return int(clientDisplayStorageNative.floorBufferByteStride_973CA8)*int(dy) + int(dx<<shift)
}

func floorTileRow(tables []byte, base, row int, shift uint8) (offset int, pixels uint32) {
	read := binary.LittleEndian.Uint32
	offset = base + row*int(clientDisplayStorageNative.floorBufferByteStride_973CA8) + int(read(tables[floorTileRowTableBytes+4*row:]))<<shift
	pixels = read(tables[2*floorTileRowTableBytes+4*row:])
	return offset, pixels
}

func drawTexturedFloorTile(pos *image.Point, handle noxrender.ImageHandle) bool {
	buffer := floorTileBuffer()
	pixels := floorImagePixels(handle)
	if len(buffer) == 0 || len(pixels) == 0 {
		return false
	}
	shift := memmap.Uint8(0x973F18, 7696)
	base := floorTileBase(int32(pos.X), int32(pos.Y), shift)
	tables := memmap.Slice(0x973CE0, 0)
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

func drawSolidFloorTile(pos *image.Point, tileIndex uint16) {
	tiles := floorTileStorage
	buffer := floorTileBuffer()
	if uint32(tileIndex) >= tiles.count || len(buffer) == 0 {
		return
	}
	tile := &tiles.definitions[tileIndex]
	if !Get_nox_client_texturedFloors_154956() && tile.TextureFlags&1 != 0 {
		SetFloorTexturesRequired_6F7A58(1)
	}
	shift := memmap.Uint8(0x973F18, 7696)
	base := floorTileBase(int32(pos.X), int32(pos.Y), shift)
	tables := memmap.Slice(0x973CE0, 0)
	for row := range floorTileRows {
		offset, count := floorTileRow(tables, base, row, shift)
		fillFloorSpan(buffer, offset, tile.SolidColor, int(count)<<shift)
	}
}

func floorDrawImageAt(images unsafe.Pointer, index int) noxrender.ImageHandle {
	return *(*noxrender.ImageHandle)(unsafe.Add(images, uintptr(index)*unsafe.Sizeof(noxrender.ImageHandle(nil))))
}

func floorImagePixels(handle noxrender.ImageHandle) []byte {
	return GetClient().R2().GetBag().AsImage(handle).Pixdata()
}

func drawTexturedFloorEdge(pos *image.Point, edge *tileListNativeNode411350) {
	tiles := floorTileStorage
	buffer := floorTileBuffer()
	if pos == nil || edge == nil || edge.TileIndex < 0 || uint32(edge.TileIndex) >= tiles.count ||
		edge.EdgeIndex < 0 || edge.EdgeIndex >= 64 || len(buffer) == 0 {
		return
	}
	tile := &tiles.definitions[edge.TileIndex]
	images := clientDisplayStorageNative.edgeImages[edge.EdgeIndex]
	if tile.ImageReferences == nil || images == nil {
		return
	}
	tileIndex := int(edge.TileVariant) + int(tile.ImageIndexOffset)
	edgeIndex := int(edge.EdgeVariant) + int(memmap.Uint16(0x85B3FC, 28690+60*uintptr(edge.EdgeIndex)))
	if tileIndex < 0 || edgeIndex < 0 {
		return
	}
	commands := floorImagePixels(floorDrawImageAt(images, edgeIndex))
	texture := floorImagePixels(floorDrawImageAt(tile.ImageReferences, tileIndex))
	if len(commands) < 2 || len(texture) == 0 {
		return
	}
	first, last := int(commands[0]), int(commands[1])
	if first > last || last >= floorTileRows {
		return
	}
	commands = commands[2:]
	*memmap.PtrUint32(0x5D4594, 2523980+4*uintptr(edge.EdgeIndex)) = 1
	shift := memmap.Uint8(0x973F18, 7696)
	base := floorTileBase(int32(pos.X), int32(pos.Y), shift)
	tables := memmap.Slice(0x973CE0, 0)
	read := binary.LittleEndian.Uint32
	for row := first; row <= last; row++ {
		dst, count := floorTileRow(tables, base, row, shift)
		src := int(read(tables[4*row:])) << shift
		remaining := int(int32(count))
		for remaining > 0 {
			if len(commands) < 2 {
				return
			}
			kind, count := commands[0], int(commands[1])
			commands = commands[2:]
			if count == 0 || count > remaining {
				return
			}
			size := count << shift
			switch kind {
			case 1:
			case 2:
				if size < 0 || size > len(commands) {
					return
				}
				copyFloorSpan(buffer, dst, commands[:size])
				commands = commands[size:]
			case 3:
				if src < 0 || src > len(texture) || size < 0 || size > len(texture)-src {
					return
				}
				copyFloorSpan(buffer, dst, texture[src:src+size])
			default:
				return
			}
			dst, src, remaining = dst+size, src+size, remaining-count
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
	x := int32(read(pixels[8:])) + int32(dr.PosVec.X) - int32(byte(dr.ImageAnchorAndBoundsFlag))
	y := int32(read(pixels[12:])) + int32(dr.PosVec.Y) - int32(dr.ZVal2) - int32(dr.ZVal) - int32(byte(dr.ImageAnchorAndBoundsFlag>>8))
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
