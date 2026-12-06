package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	Nox_xxx_gLoadImg  func(name string) *noxrender.Image
	Nox_xxx_gLoadAnim func(name string) *ImageRef
)

const (
	ImageRefStatic   = 1 // GAME.EXE 0042F6EB tests for the image index or external file.
	ImageRefAnimated = 2 // GAME.EXE 0042F7D6 tests for the animation record.

	ImageAnimationOneShot = 0 // GAME.EXE 0042F87E.
	ImageAnimationLoop    = 2 // GAME.EXE 0042F89B.
)

type ImageRefAnim struct {
	OnEnd          unsafe.Pointer         // PE32 +0x00. 004BE6BE passes the owning *ImageRef to the callback.
	FrameImages    *noxrender.ImageHandle // PE32 +0x04. 0042F826 stores the frame array.
	FrameCount     uint8                  // PE32 +0x08. 0042F80A stores the frame count.
	FrameDelay     uint8                  // PE32 +0x09. 004BE682 and 004BE6A7 divide input ticks by FrameDelay + 1.
	PlaybackMode   uint8                  // PE32 +0x0A. 004BE661 selects one-shot or loop playback.
	Reserved0B     uint8                  // PE32 +0x0B.
	StartInputTick uint32                 // PE32 +0x0C. 0045B167 records the start of a one-shot animation.
}

func (r *ImageRefAnim) C() unsafe.Pointer {
	return unsafe.Pointer(r)
}

func (animation *ImageRefAnim) Images() []noxrender.ImageHandle {
	if animation == nil || animation.FrameImages == nil {
		return nil
	}
	return unsafe.Slice(animation.FrameImages, animation.FrameCount)
}

func (animation *ImageRefAnim) Frame(frameIndex int) noxrender.ImageHandle {
	frames := animation.Images()
	if uint(frameIndex) >= uint(len(frames)) {
		return nil
	}
	return frames[frameIndex]
}

func AsImageRefP(p unsafe.Pointer) *ImageRef {
	return (*ImageRef)(p)
}

type ImageRef struct {
	NameBuf           [32]byte       // PE32 +0x00. 0042FA20 searches by this resource name.
	ExternalNameBuf   [64]byte       // PE32 +0x20. 0042F970 passes this filename to the external image loader.
	IndexOrAnimation  unsafe.Pointer // PE32 +0x60. 0042F7CD stores the signed image index, 0042F93F the animation pointer.
	ExternalImageType int8           // PE32 +0x64. 0042F7A5 stores the type, 0042F7B7 writes -1 on load failure.
	RefKind           int8           // PE32 +0x65. 0042F6FA stores the reference kind.
	Reserved66        int16          // PE32 +0x66.
}

const imageRefPointerSize = unsafe.Sizeof(uintptr(0))

var (
	_ [96 + 2*imageRefPointerSize]byte = [unsafe.Sizeof(ImageRef{})]byte{}
	_ [32]byte                         = [unsafe.Offsetof(ImageRef{}.ExternalNameBuf)]byte{}
	_ [96]byte                         = [unsafe.Offsetof(ImageRef{}.IndexOrAnimation)]byte{}
	_ [96 + imageRefPointerSize]byte   = [unsafe.Offsetof(ImageRef{}.ExternalImageType)]byte{}
	_ [97 + imageRefPointerSize]byte   = [unsafe.Offsetof(ImageRef{}.RefKind)]byte{}
	_ [98 + imageRefPointerSize]byte   = [unsafe.Offsetof(ImageRef{}.Reserved66)]byte{}

	_ [8 + 2*imageRefPointerSize]byte = [unsafe.Sizeof(ImageRefAnim{})]byte{}
	_ [imageRefPointerSize]byte       = [unsafe.Offsetof(ImageRefAnim{}.FrameImages)]byte{}
	_ [2 * imageRefPointerSize]byte   = [unsafe.Offsetof(ImageRefAnim{}.FrameCount)]byte{}
	_ [2*imageRefPointerSize + 1]byte = [unsafe.Offsetof(ImageRefAnim{}.FrameDelay)]byte{}
	_ [2*imageRefPointerSize + 2]byte = [unsafe.Offsetof(ImageRefAnim{}.PlaybackMode)]byte{}
	_ [2*imageRefPointerSize + 3]byte = [unsafe.Offsetof(ImageRefAnim{}.Reserved0B)]byte{}
	_ [2*imageRefPointerSize + 4]byte = [unsafe.Offsetof(ImageRefAnim{}.StartInputTick)]byte{}
)

func (r *ImageRef) C() unsafe.Pointer {
	return unsafe.Pointer(r)
}

func (ref *ImageRef) Name() string {
	return alloc.GoStringS(ref.NameBuf[:])
}

func (ref *ImageRef) SetName(name string) {
	alloc.StrCopyZero(ref.NameBuf[:], name)
}

func (ref *ImageRef) ExternalName() string {
	return alloc.GoStringS(ref.ExternalNameBuf[:])
}

func (ref *ImageRef) SetExternalName(name string) {
	alloc.StrCopyZero(ref.ExternalNameBuf[:], name)
}

func (ref *ImageRef) Kind() int {
	return int(ref.RefKind)
}

func (ref *ImageRef) ImageIndex() int {
	if ref.RefKind == ImageRefAnimated {
		panic("animation reference has no bag index")
	}
	return int(int32(*(*uintptr)(unsafe.Pointer(&ref.IndexOrAnimation))))
}

// setImageIndex writes the signed index into the native union word at PE32 +0x60.
func (ref *ImageRef) setImageIndex(index int32) {
	*(*uintptr)(unsafe.Pointer(&ref.IndexOrAnimation)) = uintptr(index)
}

func (ref *ImageRef) Animation() *ImageRefAnim {
	if ref == nil || ref.RefKind != ImageRefAnimated {
		return nil
	}
	return (*ImageRefAnim)(ref.IndexOrAnimation)
}

// FrameAtInputTick_4BE640 selects a cursor or UI animation frame. The input
// tick and elapsed interval wrap at 32 bits. GAME.EXE PE32 file offset 0x0BE640.
func (ref *ImageRef) FrameAtInputTick_4BE640(inputTick uint32, onEnd func(*ImageRef)) noxrender.ImageHandle {
	animation := ref.Animation()
	if animation == nil {
		return nil
	}
	ticksPerFrame := uint32(animation.FrameDelay) + 1
	frameCount := int32(animation.FrameCount)
	var frameIndex int32
	switch animation.PlaybackMode {
	case ImageAnimationOneShot:
		frameIndex = int32((inputTick - animation.StartInputTick) / ticksPerFrame)
		if lastFrameIndex := frameCount - 1; frameIndex >= lastFrameIndex {
			frameIndex = lastFrameIndex
			if animation.OnEnd != nil && onEnd != nil {
				onEnd(ref)
			}
		}
	case ImageAnimationLoop:
		if frameCount == 0 {
			return nil
		}
		frameIndex = int32(inputTick/ticksPerFrame) % frameCount
	default:
		return nil
	}
	return animation.Frame(int(frameIndex))
}
