package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

var pendingCollisionQueue537580 server.PendingCollisionQueue537580
var pendingCollisionRuntime537610 = server.PendingCollisionRuntime537610{
	TypeByName: func(name string) uint32 { return uint32(GetServer().S().Types.IndByID(name)) },

	PreparePath: func() { GetServer().S().AI.Paths.ClearPathCalculated_50B500() },
}

// pendingCollisionPresence mirrors original head and tail globals 00833EB0 and 00833EB4.
var pendingCollisionPresence struct {
	headPresent, tailPresent uint32
}

func PendingCollisionHeadWord_833EB0() int {
	return int(pendingCollisionPresence.headPresent)
}

func pendingCollisionSync537580() {
	pendingCollisionPresence.headPresent = 0
	pendingCollisionPresence.tailPresent = 0
	if pendingCollisionQueue537580.Head() != nil {
		pendingCollisionPresence.headPresent = 1
	}
	if pendingCollisionQueue537580.Tail() != nil {
		pendingCollisionPresence.tailPresent = 1
	}
}
func pendingCollisionEnqueue537610(o *server.Object) byte {
	services := pendingCollisionRuntime537610
	if services.Fist == nil {
		services.Fist, _, _ = server.ObjectCollideHandler("FistCollide")
	}
	if services.UndeadKiller == nil {
		services.UndeadKiller, _, _ = server.ObjectCollideHandler("UndeadKillerCollide")
	}
	result := pendingCollisionQueue537580.Enqueue(o, services)
	pendingCollisionSync537580()
	return result
}

func pendingCollisionRemove5375A0(o *server.Object) {
	pendingCollisionQueue537580.Remove(o)
	pendingCollisionSync537580()
}

func PopPendingCollision_537700() *server.Object {
	o := pendingCollisionQueue537580.Pop()
	pendingCollisionSync537580()
	return o
}

func enqueueUnitCollision5117F0(obj *server.Object) byte {
	if obj == nil {
		return 0
	}
	if obj.ObjClass.Has(object.ClassMissile) {
		// On this branch GAME.EXE leaves the object's address low byte in AL.
		return byte(uintptr(unsafe.Pointer(obj)))
	}
	return pendingCollisionEnqueue537610(obj)
}

func QueueUnitCollision_5117F0(obj *server.Object) {
	enqueueUnitCollision5117F0(obj)
}

func RemoveUnitCollision_511810(obj *server.Object) {
	if obj == nil || obj.ObjClass.Has(object.ClassMissile) || pendingCollisionQueue537580.Contains(obj) == 0 {
		return
	}
	pendingCollisionRemove5375A0(obj)
}
