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
	Frames     [9]*noxrender.ImageHandle // PE32 +0x04. Facing arrays read by 004BC6D5. The 0044BC50 loader skips slot 4.
	FrameCount uint16                    // PE32 +0x28. GAME.EXE 0044B8D5 stores the number of frames per direction.
	FrameDelay uint16                    // PE32 +0x2A. GAME.EXE 0044B8E6 stores the delay. 004BC626 divides by delay plus one.
	Kind       AnimKind                  // PE32 +0x2C. GAME.EXE 0044B920 stores the parsed animation kind.
}

const (
	AnimationSectionEndTag     = 0x454E4420 // "END " at 0044BBA7 and 0044BDB8.
	AnimationStatePrimaryBit   = 0x02       // GAME.EXE 0044BE05 and 004BBF20 select vector 0.
	AnimationStateSecondaryBit = 0x04       // GAME.EXE 0044BE14 and 004BBF36 select vector 1.
	AnimationStateTertiaryBit  = 0x08       // GAME.EXE 0044BE20 and 004BBF41 select vector 2.
)

// AnimationStateVectorIndex_44BE05 uses the state-bit priority shared by the
// asset record loader at 0044BE05 and Drawable +0x118 at 004BBF20.
func AnimationStateVectorIndex_44BE05(stateBits uint32) int {
	switch {
	case stateBits&AnimationStatePrimaryBit != 0:
		return 0
	case stateBits&AnimationStateSecondaryBit != 0:
		return 1
	case stateBits&AnimationStateTertiaryBit != 0:
		return 2
	default:
		return 0
	}
}

// AnimationStateDrawData stores the three state-dependent vectors used by
// AnimateStateDraw. The original PE32 layout is 148 bytes; native 64-bit
// builds widen the pointer-bearing vectors instead of indexing them with the
// original 48-byte stride.
type AnimationStateDrawData struct {
	Size uint32             // PE32 +0x00. Record size 0x94 written at 0044BDA9.
	Anim [3]AnimationVector // PE32 +0x04. Vector selected by status bits at 004BBF52.
}

func (vector *AnimationVector) FramesSlice(facingIndex int) []noxrender.ImageHandle {
	return unsafe.Slice(vector.Frames[facingIndex], vector.FrameCount)
}
