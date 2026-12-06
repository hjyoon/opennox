package legacy

import (
	"fmt"
	"io"
	"unsafe"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ImageResourceTable owns the contiguous rows at GAME.EXE 00694868. The PE32
// capacity and loaded count are at 0069486C and 00694870, with a 0x68-byte stride.
type ImageResourceTable []ImageRef

// ReadImageResources_415700 reads an IMAG section. GAME.EXE PE32 file offset
// 0x015700. The table remains private until every reference has been read.
func ReadImageResources_415700(file *binfile.MemFile, resolveImage func(int, byte, string) noxrender.ImageHandle) (ImageResourceTable, error) {
	if _, ok := file.CheckedOffset(); !ok {
		return nil, io.ErrUnexpectedEOF
	}
	reader := binenc.NewReader(file.Data())
	defer func() { file.Skip(reader.Offset()) }()

	resourceCount, ok := reader.ReadI32()
	if !ok {
		return nil, io.ErrUnexpectedEOF
	}
	const minimumRecordSize = 6 // Name length, reference kind and bag index.
	const maxResources = int(^uint(0)>>1) / int(unsafe.Sizeof(ImageRef{}))
	if resourceCount < 0 || int(resourceCount) > maxResources {
		return nil, fmt.Errorf("invalid image resource count: %d", resourceCount)
	}
	if int(resourceCount) > reader.Remaining()/minimumRecordSize {
		return nil, io.ErrUnexpectedEOF
	}
	if resourceCount == 0 {
		return nil, nil
	}

	// 0042F610 allocates one native row array for all references.
	rows, _ := alloc.Make([]ImageRef{}, resourceCount)
	table := ImageResourceTable(rows)
	for resourceIndex := range table {
		if err := readImageResource_42F660(reader, &table[resourceIndex], resolveImage); err != nil {
			table.Free_42F526()
			return nil, fmt.Errorf("cannot read image %d: %w", resourceIndex, err)
		}
	}
	return table, nil
}

// readImageResource_42F660 reads one static image or animation in archive order.
// GAME.EXE PE32 file offset 0x02F660.
func readImageResource_42F660(reader *binenc.Reader, ref *ImageRef, resolveImage func(int, byte, string) noxrender.ImageHandle) error {
	name, ok := reader.ReadString8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	kind, ok := reader.ReadI8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	ref.SetName(name)
	ref.RefKind = kind

	switch kind {
	case ImageRefStatic:
		imageIndex, externalType, externalName, err := readImageResourceHandle(reader)
		if err != nil {
			return err
		}
		ref.setImageIndex(imageIndex)
		if imageIndex == -1 {
			ref.ExternalImageType = -1
			if resolveImage(-1, externalType, externalName) != nil {
				ref.SetExternalName(externalName)
				ref.ExternalImageType = int8(externalType)
			}
		}
		return nil
	case ImageRefAnimated:
		return readImageResourceAnimation_42F7DF(reader, ref, resolveImage)
	default:
		return fmt.Errorf("unsupported image kind: %d", kind)
	}
}

// readImageResourceAnimation_42F7DF owns the frame array and 0x10-byte PE32
// animation descriptor. GAME.EXE PE32 file offset 0x02F7DF.
func readImageResourceAnimation_42F7DF(reader *binenc.Reader, ref *ImageRef, resolveImage func(int, byte, string) noxrender.ImageHandle) error {
	frameCount, ok := reader.ReadU8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	frameDelay, ok := reader.ReadU8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	playbackName, ok := reader.ReadString8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	var playbackMode byte
	switch playbackName {
	case "OneShot":
		playbackMode = ImageAnimationOneShot
	case "Loop":
		playbackMode = ImageAnimationLoop
	default:
		return fmt.Errorf("unexpected anim type: %q", playbackName)
	}

	// The original heap supplies an owner even for a zero-byte frame array.
	frames, freeFrames := alloc.Make([]noxrender.ImageHandle{}, max(1, int(frameCount)))
	for frameIndex := range int(frameCount) {
		imageIndex, externalType, externalName, err := readImageResourceHandle(reader)
		if err != nil {
			freeFrames()
			return err
		}
		frames[frameIndex] = resolveImage(int(imageIndex), externalType, externalName)
	}
	animation, _ := alloc.New(ImageRefAnim{})
	*animation = ImageRefAnim{
		FrameImages:  &frames[0],
		FrameCount:   frameCount,
		FrameDelay:   frameDelay,
		PlaybackMode: playbackMode,
	}
	ref.IndexOrAnimation = animation.C()
	return nil
}

func readImageResourceHandle(reader *binenc.Reader) (imageIndex int32, externalType byte, externalName string, err error) {
	imageIndex, ok := reader.ReadI32()
	if !ok {
		return 0, 0, "", io.ErrUnexpectedEOF
	}
	if imageIndex != -1 {
		return imageIndex, 0, "", nil
	}
	externalType, ok = reader.ReadU8()
	if !ok {
		return 0, 0, "", io.ErrUnexpectedEOF
	}
	externalName, ok = reader.ReadString8()
	if !ok {
		return 0, 0, "", io.ErrUnexpectedEOF
	}
	return imageIndex, externalType, externalName, nil
}

// Find_42FA20 returns the first case-sensitive match in archive order.
// GAME.EXE PE32 file offset 0x02FA20.
func (table ImageResourceTable) Find_42FA20(name string) *ImageRef {
	for resourceIndex := range table {
		if ref := &table[resourceIndex]; ref.Name() == name {
			return ref
		}
	}
	return nil
}

// Free_42F526 releases the animation owners followed by the image table.
// GAME.EXE PE32 file offset 0x02F526.
func (table ImageResourceTable) Free_42F526() {
	for resourceIndex := range table {
		if animation := table[resourceIndex].Animation(); animation != nil {
			alloc.Free(animation.FrameImages)
			alloc.Free(animation)
		}
	}
	if len(table) != 0 {
		alloc.Free(&table[0])
	}
}
