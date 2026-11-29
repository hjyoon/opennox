package server

import (
	"testing"
	"unsafe"
)

func TestPendingCollisionUnsetSpecialCallbacks(t *testing.T) {
	var queue PendingCollisionQueue537580
	update := new(byte)
	obj := &Object{Update: unsafe.Pointer(update), ObjFlags: 12, TypeInd: 42}
	services := PendingCollisionRuntime537610{TypeByName: func(string) uint32 { return 1 }}
	queue.Enqueue(obj, services)
	if !queue.Empty() {
		t.Fatal("nil collide handler bypassed the restricted-object gate")
	}

	special := new(byte)
	obj.Collide = unsafe.Pointer(special)
	services.Fist = obj.Collide
	queue.Enqueue(obj, services)
	if queue.Head() != obj {
		t.Fatal("registered special collide handler must bypass the restricted-object gate")
	}
}
