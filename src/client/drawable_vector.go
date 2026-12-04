package client

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

type AnimKind uint32

const (
	AnimOneShot       = AnimKind(0)
	AnimOneShotRemove = AnimKind(1)
	AnimLoop          = AnimKind(2)
	AnimLoopAndFade   = AnimKind(3)
	AnimRandom        = AnimKind(4)
	AnimSlave         = AnimKind(5)
)

func ParseAnimKind(str string) AnimKind {
	switch str {
	case "OneShot":
		return AnimOneShot
	case "OneShotRemove":
		return AnimOneShotRemove
	case "Loop":
		return AnimLoop
	case "LoopAndFade":
		return AnimLoopAndFade
	case "Random":
		return AnimRandom
	case "Slave":
		return AnimSlave
	}
	return AnimOneShot
}

type AnimationVector struct {
	Size       uint32                    // PE32 +0x00. Size of the vector record.
	Frames     [9]*noxrender.ImageHandle // PE32 +0x04. Frame arrays by direction. GAME.EXE 0044BC50 skips direction slot 4.
	FrameCount uint16                    // PE32 +0x28. GAME.EXE 0044B8D5 stores the number of frames per direction.
	FrameDelay uint16                    // PE32 +0x2A. GAME.EXE 0044B8E6 stores the delay. 004BC626 divides by delay plus one.
	Kind       AnimKind                  // PE32 +0x2C. GAME.EXE 0044B920 stores the parsed animation kind.
}

// AnimationStateDrawData stores the three state-dependent vectors used by
// AnimateStateDraw. The original PE32 layout is 148 bytes; native 64-bit
// builds widen the pointer-bearing vectors instead of indexing them with the
// original 48-byte stride.
type AnimationStateDrawData struct {
	Size uint32
	Anim [3]AnimationVector
}

func (a *AnimationVector) FramesSlice(direction int) []noxrender.ImageHandle {
	return unsafe.Slice(a.Frames[direction], a.FrameCount)
}
