package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

func objectFieldMonsterAction5408A0(owner *server.Object) int32 {
	data := (*server.MonsterUpdateData)(owner.UpdateData)
	if data.IsCasting5408A0() {
		return 1
	}
	return 0
}

func updateSyncFlagsNative4E4500(worldObject *server.Object, pendingFieldMask, baselineFieldMask uint32, differsFromBaseline bool) unsafe.Pointer {
	worldObject.UpdateSyncFlags_4E4500(pendingFieldMask, baselineFieldMask, differsFromBaseline)
	return objectSyncFieldsEnd4E4500(worldObject)
}

func objectSyncFieldsEnd4E4500(owner *server.Object) unsafe.Pointer {
	return unsafe.Add(unsafe.Pointer(&owner.RecipientSyncFlags[0]), unsafe.Sizeof(owner.RecipientSyncFlags))
}

func objectFieldDrawableCode578B00(drawable *client.Drawable) uint32 {
	if drawable == nil || drawable.NetCode32 >= 0x8000 {
		return 0
	}
	code := drawable.NetCode32
	if uint32(drawable.ObjClass)&0x20400000 != 0 {
		code |= 0x8000
	}
	return code
}

// Keep a Go-owned receiver pinned until its complete C call has returned.
// Pinner ignores foreign C owners; the callback keeps its typed pointer result.
func pinObjectForC(owner *server.Object) func() {
	var pin runtime.Pinner
	pin.Pin(owner)
	return pin.Unpin
}
