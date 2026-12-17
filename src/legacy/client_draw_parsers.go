package legacy

import (
	"errors"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type staticDrawRecord struct {
	size  uint32
	image noxrender.ImageHandle // PE32 offset 0x04. Read by GAME.EXE 00476B14.
}

type randomDrawRecord struct {
	size   uint32
	images *noxrender.ImageHandle // PE32 offset 0x04. Indexed by GAME.EXE 00476B28.
	count  byte
}

func (data *randomDrawRecord) frameImage(index uint32) (noxrender.ImageHandle, bool) {
	if data == nil || data.images == nil || index >= uint32(data.count) {
		return nil, false
	}
	return unsafe.Slice(data.images, int(data.count))[index], true
}

type animatedDrawRecord struct {
	size          uint32                 // PE32 +0x00. 0044B3AB writes the 0x10-byte record size.
	images        *noxrender.ImageHandle // PE32 +0x04. Frame image array.
	frameCount    byte                   // PE32 +0x08. First archive byte, stored at 0044B3BA.
	frameDelay    byte                   // PE32 +0x09. 004BBDE7 divides by the delay plus one.
	animationKind uint32                 // PE32 +0x0C. Playback kind stored at 0044B3F5.
}

type conditionalDrawRecord struct {
	sizeMarker    uint32                    // PE32 +0x00. 0044B574 writes 0x10 after allocating 0x38 bytes.
	images        [5]*noxrender.ImageHandle // PE32 +0x04. Frame image arrays indexed by state.
	frameCount    [5]byte                   // PE32 +0x18. Counts stored at 0044B5C5.
	frameDelay    [5]byte                   // PE32 +0x1D. Delays stored at 0044B5D1.
	animationKind [5]uint32                 // PE32 +0x24. Playback kinds read at 004BC957 and 004BC96B.
}

type clientDrawParserIdentities struct {
	static, staticRandom, animate, conditional, slave, door unsafe.Pointer
}

func readLegacyDrawByte(file *binfile.MemFile) byte {
	if file == nil {
		return 0
	}
	return file.ReadU8()
}

func wrapDrawParse(parse func(*client.ObjectType, *binfile.MemFile, *byte, bool) bool) client.ThingFieldFunc {
	return func(typ *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		StrNCopyBytes(buf, str)
		if !parse(typ, f, &buf[0], typ.UsesHighNativeMemory()) {
			return errors.New("cannot load draw record")
		}
		return nil
	}
}

func readLegacyDrawImage(file *binfile.MemFile, scratch *byte, nameOffset uintptr) noxrender.ImageHandle {
	var id int32
	if file != nil && len(file.Data()) >= 4 {
		id = file.ReadI32()
	}
	*scratch = memmap.Uint8(0x5D4594, nameOffset)
	var kind byte
	if id == -1 {
		kind = file.ReadU8()
		readLegacyDrawReferenceName(file, scratch)
	}
	return GetClient().R2().GetBag().ImageRef(int(id), kind, alloc.GoString(scratch)).C()
}

func legacyDrawImageList(file *binfile.MemFile, scratch *byte, count int, nameOffset uintptr, high bool) (*noxrender.ImageHandle, bool) {
	if count == 0 {
		return nil, true
	}
	base := (*noxrender.ImageHandle)(allocateDrawMemory(count, unsafe.Sizeof(unsafe.Pointer(nil)), high))
	if base == nil {
		return nil, false
	}
	images := unsafe.Slice(base, count)
	for i := range images {
		images[i] = readLegacyDrawImage(file, scratch, nameOffset)
	}
	return base, true
}

func loadStaticRandomDrawData(scratch *byte, file *binfile.MemFile, high bool) *randomDrawRecord {
	size := unsafe.Sizeof(randomDrawRecord{})
	data := (*randomDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return nil
	}
	data.size = uint32(size)
	data.count = readLegacyDrawByte(file)
	images, ok := legacyDrawImageList(file, scratch, int(data.count), 830852, high)
	if !ok {
		freeDrawMemory(unsafe.Pointer(data))
		return nil
	}
	data.images = images
	return data
}

func parseStaticDraw(thing *client.ObjectType, file *binfile.MemFile, scratch *byte, high bool) bool {
	size := unsafe.Sizeof(staticDrawRecord{})
	data := (*staticDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return false
	}
	data.size = uint32(size)
	data.image = readLegacyDrawImage(file, scratch, 830856)
	thing.DrawFunc = clientDrawParserIDs.static
	thing.DrawData = unsafe.Pointer(data)
	return true
}

func parseStaticRandomDraw(thing *client.ObjectType, file *binfile.MemFile, scratch *byte, high bool) bool {
	thing.DrawFunc = clientDrawParserIDs.staticRandom
	data := loadStaticRandomDrawData(scratch, file, high)
	thing.DrawData = unsafe.Pointer(data)
	return data != nil
}

func readLegacyAnimationKind(file *binfile.MemFile, scratch *byte) uint32 {
	readLegacyDrawReferenceName(file, scratch)
	return uint32(client.ParseAnimKind(alloc.GoString(scratch)))
}

func readLegacyDrawReferenceName(file *binfile.MemFile, scratch *byte) {
	var length byte
	if file != nil {
		length = file.ReadU8()
		if length != 0 {
			_, _ = file.Read(unsafe.Slice(scratch, int(length)))
		}
	}
	*(*byte)(unsafe.Add(unsafe.Pointer(scratch), uintptr(length))) = 0
}

func parseAnimateDraw(thing *client.ObjectType, file *binfile.MemFile, scratch *byte, high bool) bool {
	size := unsafe.Sizeof(animatedDrawRecord{})
	data := (*animatedDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return false
	}
	data.size = uint32(size)
	data.frameCount = readLegacyDrawByte(file)
	data.frameDelay = readLegacyDrawByte(file)
	data.animationKind = readLegacyAnimationKind(file, scratch)
	images, ok := legacyDrawImageList(file, scratch, int(data.frameCount), 830832, high)
	if !ok {
		freeDrawMemory(unsafe.Pointer(data))
		return false
	}
	data.images = images
	thing.DrawData = unsafe.Pointer(data)
	thing.DrawFunc = clientDrawParserIDs.animate
	return true
}

func parseConditionalAnimateDraw(thing *client.ObjectType, file *binfile.MemFile, scratch *byte, high bool) bool {
	size := unsafe.Sizeof(conditionalDrawRecord{})
	data := (*conditionalDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return false
	}
	data.sizeMarker = 0x10
	states := int(readLegacyDrawByte(file))
	if states > len(data.images) {
		freeDrawMemory(unsafe.Pointer(data))
		return false
	}
	for state := range states {
		data.frameCount[state] = readLegacyDrawByte(file)
		data.frameDelay[state] = readLegacyDrawByte(file)
		data.animationKind[state] = readLegacyAnimationKind(file, scratch)
		images, ok := legacyDrawImageList(file, scratch, int(data.frameCount[state]), 830836, high)
		if !ok {
			for _, previous := range data.images[:state] {
				freeDrawMemory(unsafe.Pointer(previous))
			}
			freeDrawMemory(unsafe.Pointer(data))
			return false
		}
		data.images[state] = images
	}
	thing.DrawData = unsafe.Pointer(data)
	thing.DrawFunc = clientDrawParserIDs.conditional
	thing.InitialAnimationFrame = 0
	return true
}

func legacyAllocateAnimationFrames(count int) ([]noxrender.ImageHandle, func()) {
	pointer := allocateDrawMemory(count, unsafe.Sizeof(noxrender.ImageHandle(nil)), false)
	if pointer == nil {
		return nil, nil
	}
	return unsafe.Slice((*noxrender.ImageHandle)(pointer), count), func() { freeDrawMemory(pointer) }
}

func parseSlaveDraw(thing *client.ObjectType, file *binfile.MemFile, attrs *byte, high bool) bool {
	thing.DrawFunc = clientDrawParserIDs.slave
	data := loadStaticRandomDrawData(attrs, file, high)
	thing.DrawData = unsafe.Pointer(data)
	thing.InitialAnimationFrame = 0
	return data != nil
}

func parseDoorDraw(thing *client.ObjectType, file *binfile.MemFile, attrs *byte, high bool) bool {
	thing.DrawFunc = clientDrawParserIDs.door
	data := loadStaticRandomDrawData(attrs, file, high)
	thing.DrawData = unsafe.Pointer(data)
	return data != nil
}
