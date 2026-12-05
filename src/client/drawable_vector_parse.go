package client

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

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
		vector.FrameCount = uint16(file.ReadU8())
		vector.FrameDelay = uint16(file.ReadU8())
		kindName, readErr := file.ReadString8()
		if readErr != nil {
			return readErr
		}
		vector.Kind = ParseAnimKind(kindName)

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
		for frameIndex := range frames {
			imageID := file.ReadI32()
			var (
				imageType byte
				imageName string
			)
			if imageID == -1 {
				imageType = file.ReadU8()
				imageName, readErr = file.ReadString8()
				if readErr != nil {
					return readErr
				}
			}
			frames[frameIndex] = imageRef(int(imageID), imageType, imageName)
		}
	}
}
