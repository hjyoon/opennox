package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const questTransitionMapFilenameOffset_7531F8 = 0x7531F8 - questStateBase_5D4594

// GAME.EXE 004E8E50 returns the buffer written by the exit collision.
func questTransitionMapBuffer_4E8E50() *byte {
	return memmap.PtrUint8(questStateBase_5D4594, questTransitionMapFilenameOffset_7531F8)
}

func questTransitionMapName_4E8E50() string {
	return alloc.GoString(questTransitionMapBuffer_4E8E50())
}

// GAME.EXE 004E93A5–004E93CA copies the name including its terminator.
func storeQuestNextMap4E9090(name string) {
	dst := unsafe.Slice(questTransitionMapBuffer_4E8E50(), len(name)+1)
	copy(dst, name)
	dst[len(name)] = 0
}
