package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var itemRespawnStorage, _ = alloc.New(struct {
	head      *respawnRecord4EC5E0 // PE32 007532AC. Updated at 004EC68D.
	allocator unsafe.Pointer       // PE32 007532A8. Allocator handle stored at 004ECA7B.
}{})

func loadItemRespawnHead_7532AC() *respawnRecord4EC5E0 {
	return itemRespawnStorage.head
}

func storeItemRespawnHead_7532AC(headRecord *respawnRecord4EC5E0) {
	storeForeignPointer(unsafe.Pointer(&itemRespawnStorage.head), unsafe.Pointer(headRecord))
}

// GAME.EXE 004EC5E0 reads the registration gate before allocating a record.
var itemRespawnRegistrationEnabled_5B9190 uint32 = 1

func Nox_xxx_unitSetDecayTime_511660(obj *server.Object, delayFrames int) {
	GetServer().S().DecaySetTime511660(obj, uint32(delayFrames))
}
