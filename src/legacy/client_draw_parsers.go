package legacy

import (
	"errors"
	"fmt"
	"io"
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

const drawParserScratchSize = 256

var errDrawRecordAllocation = errors.New("cannot allocate draw record")

func lookupClientObjectTypeByName_44D330(name *byte) *client.ObjectType {
	if name == nil {
		return nil
	}
	return GetClient().Cli().Things.TypeByID(alloc.GoString(name))
}

func wrapDrawParse(parse func(*client.ObjectType, *binfile.MemFile, []byte, bool) error) client.ThingFieldFunc {
	return func(typ *client.ObjectType, file *binfile.MemFile, value string, scratch []byte) error {
		if len(scratch) < drawParserScratchSize {
			scratch = make([]byte, drawParserScratchSize)
		}
		StrNCopyBytes(scratch, value)
		return parse(typ, file, scratch, typ.UsesHighNativeMemory())
	}
}

func readDrawImage_42FAA0(file *binfile.MemFile, scratch []byte, nameOffset uintptr) (noxrender.ImageHandle, error) {
	imageID, imageType, name, err := client.ReadDrawImageReference_44BCAC(file)
	if err != nil {
		return nil, err
	}
	scratch[0] = memmap.Uint8(0x5D4594, nameOffset)
	if imageID == -1 {
		StrCopyBytes(scratch, name)
	}
	return GetClient().R2().GetBag().ImageRef(imageID, imageType, name).C(), nil
}

func readDrawImageList(file *binfile.MemFile, scratch []byte, count int, nameOffset uintptr, high bool) (*noxrender.ImageHandle, error) {
	if count == 0 {
		return nil, nil
	}
	base := (*noxrender.ImageHandle)(allocateDrawMemory(count, unsafe.Sizeof(noxrender.ImageHandle(nil)), high))
	if base == nil {
		return nil, errDrawRecordAllocation
	}
	images := unsafe.Slice(base, count)
	for i := range images {
		image, err := readDrawImage_42FAA0(file, scratch, nameOffset)
		if err != nil {
			freeDrawMemory(unsafe.Pointer(base))
			return nil, err
		}
		images[i] = image
	}
	return base, nil
}

func readSingleAnimationFrames_44BE90(vector *client.AnimationVector, file *binfile.MemFile) error {
	var scratch [drawParserScratchSize]byte
	images, err := readDrawImageList(file, scratch[:], int(vector.FrameCount), 830848, false)
	if err != nil {
		return err
	}
	vector.Frames[0] = images
	return nil
}

func loadStaticRandomDrawData_44C000(file *binfile.MemFile, scratch []byte, high bool) (_ *randomDrawRecord, err error) {
	size := unsafe.Sizeof(randomDrawRecord{})
	data := (*randomDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return nil, errDrawRecordAllocation
	}
	defer func() {
		if err != nil {
			freeDrawMemory(unsafe.Pointer(data))
		}
	}()
	data.size = uint32(size)
	if file == nil || len(file.Data()) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	data.count = file.ReadU8()
	data.images, err = readDrawImageList(file, scratch, int(data.count), 830852, high)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func parseStaticDraw_44C160(thing *client.ObjectType, file *binfile.MemFile, scratch []byte, high bool) error {
	size := unsafe.Sizeof(staticDrawRecord{})
	data := (*staticDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return errDrawRecordAllocation
	}
	data.size = uint32(size)
	image, err := readDrawImage_42FAA0(file, scratch, 830856)
	if err != nil {
		freeDrawMemory(unsafe.Pointer(data))
		return err
	}
	data.image = image
	thing.DrawFunc = clientDrawParserIDs.static
	thing.DrawData = unsafe.Pointer(data)
	return nil
}

func parseStaticRandomDraw_44BFD0(thing *client.ObjectType, file *binfile.MemFile, scratch []byte, high bool) error {
	thing.DrawFunc = clientDrawParserIDs.staticRandom
	data, err := loadStaticRandomDrawData_44C000(file, scratch, high)
	thing.DrawData = unsafe.Pointer(data)
	return err
}

func readDrawAnimationHeader_44B3B1(file *binfile.MemFile, scratch []byte) (frameCount, frameDelay byte, playbackKind uint32, err error) {
	if file == nil || len(file.Data()) < 3 {
		return 0, 0, 0, io.ErrUnexpectedEOF
	}
	frameCount = file.ReadU8()
	frameDelay = file.ReadU8()
	name, err := file.ReadString8()
	if err != nil {
		return 0, 0, 0, err
	}
	StrCopyBytes(scratch, name)
	return frameCount, frameDelay, uint32(client.ParseAnimKind(name)), nil
}

func parseAnimatedDraw_44B390(thing *client.ObjectType, file *binfile.MemFile, scratch []byte, high bool) (err error) {
	size := unsafe.Sizeof(animatedDrawRecord{})
	data := (*animatedDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return errDrawRecordAllocation
	}
	defer func() {
		if err != nil {
			freeDrawMemory(unsafe.Pointer(data))
		}
	}()
	data.size = uint32(size)
	data.frameCount, data.frameDelay, data.animationKind, err = readDrawAnimationHeader_44B3B1(file, scratch)
	if err != nil {
		return err
	}
	data.images, err = readDrawImageList(file, scratch, int(data.frameCount), 830832, high)
	if err != nil {
		return err
	}
	thing.DrawData = unsafe.Pointer(data)
	thing.DrawFunc = clientDrawParserIDs.animate
	return nil
}

func parseConditionalDraw_44B560(thing *client.ObjectType, file *binfile.MemFile, scratch []byte, high bool) (err error) {
	size := unsafe.Sizeof(conditionalDrawRecord{})
	data := (*conditionalDrawRecord)(allocateDrawMemory(1, size, high))
	if data == nil {
		return errDrawRecordAllocation
	}
	defer func() {
		if err != nil {
			FreeDrawDataByKind_44C650(unsafe.Pointer(data), client.DrawDataConditional)
		}
	}()
	data.sizeMarker = 0x10
	if file == nil || len(file.Data()) == 0 {
		return io.ErrUnexpectedEOF
	}
	states := int(file.ReadU8())
	if states > len(data.images) {
		return fmt.Errorf("invalid conditional draw state count: %d", states)
	}
	for state := range states {
		data.frameCount[state], data.frameDelay[state], data.animationKind[state], err = readDrawAnimationHeader_44B3B1(file, scratch)
		if err != nil {
			return err
		}
		data.images[state], err = readDrawImageList(file, scratch, int(data.frameCount[state]), 830836, high)
		if err != nil {
			return err
		}
	}
	thing.DrawData = unsafe.Pointer(data)
	thing.DrawFunc = clientDrawParserIDs.conditional
	thing.InitialAnimationFrame = 0
	return nil
}

func legacyAllocateAnimationFrames(count int) ([]noxrender.ImageHandle, func()) {
	pointer := allocateDrawMemory(count, unsafe.Sizeof(noxrender.ImageHandle(nil)), false)
	if pointer == nil {
		return nil, nil
	}
	return unsafe.Slice((*noxrender.ImageHandle)(pointer), count), func() { freeDrawMemory(pointer) }
}

func parseSlaveDraw_44C120(thing *client.ObjectType, file *binfile.MemFile, scratch []byte, high bool) error {
	thing.DrawFunc = clientDrawParserIDs.slave
	data, err := loadStaticRandomDrawData_44C000(file, scratch, high)
	thing.DrawData = unsafe.Pointer(data)
	thing.InitialAnimationFrame = 0
	return err
}

func parseDoorDraw_44C0F0(thing *client.ObjectType, file *binfile.MemFile, scratch []byte, high bool) error {
	thing.DrawFunc = clientDrawParserIDs.door
	data, err := loadStaticRandomDrawData_44C000(file, scratch, high)
	thing.DrawData = unsafe.Pointer(data)
	return err
}
