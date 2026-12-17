package client

import (
	"fmt"
	"io"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ReadHeader_44B8B0 reads an animation vector's count, delay and playback name.
// GAME.EXE stores the first two bytes as WORDs at PE32 offsets +0x28 and +0x2A.
func (vector *AnimationVector) ReadHeader_44B8B0(file *binfile.MemFile) error {
	if len(file.Data()) < 3 {
		return io.ErrUnexpectedEOF
	}
	vector.FrameCount = uint16(file.ReadU8())
	vector.FrameDelay = uint16(file.ReadU8())
	name, err := file.ReadString8()
	if err != nil {
		return err
	}
	vector.Kind = ParseAnimKind(name)
	return nil
}

// ReadFacingFrames_44BC50 loads the eight facing arrays around the center slot.
// GAME.EXE uses the same frame format for player equipment at 0044B940.
func ReadFacingFrames_44BC50(
	file *binfile.MemFile, slots *[9]*noxrender.ImageHandle, frameCount int,
	imageRef func(imageID int, imageType byte, imageName string) noxrender.ImageHandle,
	allocateFrames func(count int) ([]noxrender.ImageHandle, func()),
) (err error) {
	oldPointers := *slots
	var releases [9]func()
	defer func() {
		if err != nil {
			*slots = oldPointers
			for _, release := range releases {
				if release != nil {
					release()
				}
			}
		}
	}()

	// GAME.EXE 0044BC88 allocates an owner for every direction, including
	// when the frame count is zero. Go's native allocator needs a nonzero size.
	storageCount := max(1, frameCount)
	for facing := range slots {
		if facing == 4 { // PE32 0044BC72 skips the center.
			continue
		}
		frames, release := allocateFrames(storageCount)
		releases[facing] = release
		if len(frames) != storageCount {
			return fmt.Errorf("cannot allocate %d animation frames for facing %d", frameCount, facing)
		}
		slots[facing] = &frames[0]
		if err := readAnimationImageSequence_44BCAC(file, frames[:frameCount], imageRef); err != nil {
			return fmt.Errorf("animation frames for facing %d: %w", facing, err)
		}
	}
	return nil
}

func readAnimationImageSequence_44BCAC(
	file *binfile.MemFile,
	frames []noxrender.ImageHandle,
	imageRef func(imageID int, imageType byte, imageName string) noxrender.ImageHandle,
) error {
	for i := range frames {
		imageID, imageType, name, err := ReadDrawImageReference_44BCAC(file)
		if err != nil {
			return err
		}
		name, _, _ = strings.Cut(name, "\x00")
		frames[i] = imageRef(imageID, imageType, name)
	}
	return nil
}

// ReadDrawImageReference_44BCAC reads a bag index or the type and counted
// name of an external image. The full name is available for the PE32 scratch copy.
func ReadDrawImageReference_44BCAC(file *binfile.MemFile) (imageID int, imageType byte, imageName string, err error) {
	if file == nil || len(file.Data()) < 4 {
		return 0, 0, "", io.ErrUnexpectedEOF
	}
	imageID = int(file.ReadI32())
	if imageID != -1 {
		return imageID, 0, "", nil
	}
	if len(file.Data()) < 2 {
		return imageID, 0, "", io.ErrUnexpectedEOF
	}
	imageType = file.ReadU8()
	imageName, err = file.ReadString8()
	return imageID, imageType, imageName, err
}

// ParseAnimStateDrawData reads GAME.EXE's animation state format from 0044BD90.
func ParseAnimStateDrawData(drawData *AnimationStateDrawData, file *binfile.MemFile, imageRef func(id int, typ byte, name string) noxrender.ImageHandle) error {
	return ParseAnimStateDrawDataWithAllocator(drawData, file, imageRef, func(count int) ([]noxrender.ImageHandle, func()) {
		return alloc.Make([]noxrender.ImageHandle{}, count)
	})
}

// ParseAnimStateDrawDataHigh uses the same binary parser and failure cleanup
// while requesting high foreign frame arrays for an explicit native owner.
func ParseAnimStateDrawDataHigh(drawData *AnimationStateDrawData, file *binfile.MemFile, imageRef func(id int, typ byte, name string) noxrender.ImageHandle) error {
	return ParseAnimStateDrawDataWithAllocator(drawData, file, imageRef, func(count int) ([]noxrender.ImageHandle, func()) {
		return alloc.MakeHigh([]noxrender.ImageHandle{}, count)
	})
}

// ParseAnimStateDrawDataWithAllocator lets the C ABI supply its current
// allocation policy while using the same layout, parser and cleanup.
func ParseAnimStateDrawDataWithAllocator(
	drawData *AnimationStateDrawData, file *binfile.MemFile,
	imageRef func(imageID int, imageType byte, imageName string) noxrender.ImageHandle,
	allocateFrames func(count int) ([]noxrender.ImageHandle, func()),
) (err error) {
	drawData.Size = uint32(unsafe.Sizeof(*drawData))
	var freeStateFrames [3]func()
	defer func() {
		if err != nil {
			for stateIndex, free := range freeStateFrames {
				if free != nil {
					free()
					drawData.Anim[stateIndex].Frames[0] = nil
				}
			}
		}
	}()

	for {
		if sectionTag := file.ReadU32(); sectionTag == AnimationSectionEndTag {
			return nil
		}
		stateBits := file.ReadU32()
		if stateBits&(AnimationStatePrimaryBit|AnimationStateSecondaryBit|AnimationStateTertiaryBit) == 0 {
			return fmt.Errorf("invalid animate-state parameters: %#x", stateBits)
		}

		// These are legacy selector strings (normally "NULL" and empty).
		file.SkipString8()
		file.SkipString8()

		stateIndex := AnimationStateVectorIndex_44BE05(stateBits)
		vector := &drawData.Anim[stateIndex]
		if err := vector.ReadHeader_44B8B0(file); err != nil {
			return err
		}

		if free := freeStateFrames[stateIndex]; free != nil {
			free()
			freeStateFrames[stateIndex] = nil
			vector.Frames[0] = nil
		}
		frameCount := int(vector.FrameCount)
		if frameCount == 0 {
			continue
		}
		if imageRef == nil {
			return fmt.Errorf("animate-state image resolver is nil")
		}
		frames, free := allocateFrames(frameCount)
		freeStateFrames[stateIndex] = free
		if len(frames) != frameCount {
			return fmt.Errorf("cannot allocate %d animate-state frames", frameCount)
		}
		vector.Frames[0] = &frames[0]
		if err := readAnimationImageSequence_44BCAC(file, frames, imageRef); err != nil {
			return err
		}
	}
}
