package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var _ = [1]struct{}{}[16-unsafe.Sizeof(server.MonsterAnim{})]

//export nox_xxx_animPlayerGetFrameRange_4F9F90
func nox_xxx_animPlayerGetFrameRange_4F9F90(animationIndex int32, outFrameCount, outFrameDelay *C.int) {
	frameCount, frameDelay := playerAnimFrames4F9F90(int(animationIndex))
	if outFrameCount != nil {
		*outFrameCount = C.int(frameCount)
	}
	if outFrameDelay != nil {
		*outFrameDelay = C.int(frameDelay)
	}
}
