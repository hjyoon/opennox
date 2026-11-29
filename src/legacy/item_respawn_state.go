package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var itemRespawnStorage, _ = alloc.New(struct {
	head      *respawnRecord4EC5E0
	allocator unsafe.Pointer
}{})

var itemRespawnAllow uint32 = 1

func Nox_xxx_unitSetDecayTime_511660(obj *server.Object, a2 int) {
	GetServer().S().DecaySetTime511660(obj, uint32(a2))
}
