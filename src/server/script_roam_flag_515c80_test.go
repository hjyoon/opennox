package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
)

func TestSetRoamFlag515C80WritesOnlyLowByte(t *testing.T) {
	update := &MonsterUpdateData{RoamFlags: 0xdeadbeef}
	monster := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
	monster.SetRoamFlag515C80(0x42)
	if update.RoamFlags != 0xdeadbe42 {
		t.Fatalf("Field333 = %#x, want 0xdeadbe42", update.RoamFlags)
	}
	monster.SetRoamFlag515C80(0xff)
	if update.RoamFlags != 0xdeadbeff {
		t.Fatalf("Field333 = %#x, want 0xdeadbeff", update.RoamFlags)
	}
	other := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	other.SetRoamFlag515C80(0)
	(*Object)(nil).SetRoamFlag515C80(0)
	(&Object{ObjClass: object.ClassMonster}).SetRoamFlag515C80(0)
	if update.RoamFlags != 0xdeadbeff {
		t.Fatalf("non-monster or nil target changed Field333 to %#x", update.RoamFlags)
	}
}
