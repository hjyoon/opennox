package legacy

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func readFloorImageRefs(f *binfile.MemFile, name []byte, count int, imageType, defaultName byte) (*noxrender.ImageHandle, bool) {
	if count < 0 || count > len(f.Data())/4 {
		return nil, false
	}
	block, free := alloc.Calloc(max(count, 1), unsafe.Sizeof(noxrender.ImageHandle(nil)))
	if block == nil {
		return nil, false
	}
	images := (*noxrender.ImageHandle)(block)
	references := unsafe.Slice(images, count)
	for i := range references {
		if len(f.Data()) < 4 {
			free()
			return nil, false
		}
		id := f.ReadI32()
		name[0] = defaultName
		if id == -1 {
			if len(f.Data()) < 2 {
				free()
				return nil, false
			}
			imageType = f.ReadU8()
			length := int(f.ReadU8())
			if length >= len(name) || length > len(f.Data()) {
				free()
				return nil, false
			}
			copy(name, f.Data()[:length])
			name[length] = 0
			f.Skip(length)
		}
		references[i] = GetClient().R2().GetBag().ImageRef(int(id), imageType, alloc.GoString(&name[0])).C()
	}
	return images, true
}

func readFloorTileImages(f *binfile.MemFile, scratch []byte) int {
	if len(f.Data()) < 5 {
		return 0
	}
	f.Skip(4)
	rawName, err := f.ReadBytes8()
	if err != nil {
		return 0
	}
	name := alloc.GoStringS(rawName)
	tiles := floorTileStorage
	index := len(rawName)
	if tiles.count > 0 {
		index = -1
		for i := range min(int(tiles.count), len(tiles.definitions)) {
			tileName := tiles.definitions[i].NameBuf[:]
			if alloc.GoStringS(tileName) == name {
				index = i
				break
			}
		}
	}
	_, debug := os.LookupEnv("NOX_DEBUG_THINGS")
	if debug {
		fmt.Fprintf(os.Stderr, "[things-floor] name=%s len=%d\n", name, len(rawName))
	}
	if index < 0 || index >= len(tiles.definitions) || len(f.Data()) < 16 {
		return 0
	}
	f.Skip(12)
	imageType, width, height := f.ReadU8(), f.ReadU8(), f.ReadU8()
	f.Skip(1)
	count := int(imageType) * int(width) * int(height)
	if debug {
		fmt.Fprintf(os.Stderr, "[things-floor] index=%d type=%d width=%d height=%d count=%d\n", index, imageType, width, height, count)
	}
	images, ok := readFloorImageRefs(f, scratch, count, imageType, memmap.Uint8(0x5D4594, 1193192))
	if !ok {
		return 0
	}
	tiles.definitions[index].ImageReferences = unsafe.Pointer(images)
	floorCache.valid = false
	if debug {
		fmt.Fprintf(os.Stderr, "[things-floor] images=%p\n[things-floor] done index=%d\n", images, index)
	}
	return 1
}

func readFloorEdgeImages(f *binfile.MemFile, scratch []byte) int {
	if len(f.Data()) < 5 {
		return 0
	}
	f.Skip(4)
	rawName, err := f.ReadBytes8()
	if err != nil {
		return 0
	}
	name := alloc.GoStringS(rawName)
	count := min(int(*thingEdgeCountCell411850()), len(clientDisplayStorageNative.edgeImages))
	index := 0
	for index < count && GoStringP(memmap.PtrOff(0x85B3FC, floorEdgeDefinitionsOffset_8623E0+floorEdgeDefinitionSizePE32*uintptr(index))) != name {
		index++
	}
	if index == count || len(f.Data()) < 14 {
		return 0
	}
	f.Skip(9)
	imageType := f.ReadU8()
	f.Skip(1)
	if f.ReadU8() == 1 {
		return 0
	}
	imageCount := 2 * int(imageType) * (int(f.ReadU8()) + int(f.ReadU8()))
	images, ok := readFloorImageRefs(f, scratch, imageCount, imageType, memmap.Uint8(0x5D4594, 1193196))
	if !ok || images == nil {
		return 0
	}
	if len(f.Data()) < 4 || f.ReadU32() != 0x454e4420 {
		freeDrawMemory(unsafe.Pointer(images))
		return 0
	}
	clientDisplayStorageNative.edgeImages[index] = unsafe.Pointer(images)
	floorCache.valid = false
	floorEdgeDefinitionAt_8623E0(uint32(index)).ImageReferences = [4]byte{}
	return 1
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

func freeFloorTileImages() {
	floorCache.valid = false
	tiles := floorTileStorage
	count := min(int(tiles.count), len(tiles.definitions))
	for i := range count {
		tile := &tiles.definitions[i]
		if tile.ImageReferences != nil {
			freeDrawMemory(tile.ImageReferences)
			tile.ImageReferences = nil
		}
	}
}

func FreeFloorTileImages_485CF0() {
	freeFloorTileImages()
}

func freeFloorEdgeImages() {
	floorCache.valid = false
	count := min(int(int32(*thingEdgeCountCell411850())), len(clientDisplayStorageNative.edgeImages))
	for i := range count {
		images := thingEdgeImageCell411850(uint32(i))
		if *images != nil {
			freeDrawMemory(*images)
			*images = nil
		}
		floorEdgeDefinitionAt_8623E0(uint32(i)).ImageReferences = [4]byte{}
	}
}

func FreeFloorEdgeImages_485F30() {
	freeFloorEdgeImages()
}

func ReadFloorTileImages_485B30(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return readFloorTileImages(f, buf[:256])
}

func Nox_thing_read_edge_485D40(f *binfile.MemFile, buf []byte) int {
	if cap(buf) < 256*1024 {
		panic(cap(buf))
	}
	return readFloorEdgeImages(f, buf[:256])
}
