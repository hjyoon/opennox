package client

import (
	"testing"
	"unsafe"
)

func TestObjectTypeNativeLayout(t *testing.T) {
	typ := ObjectType{}
	ptrSize := unsafe.Sizeof(uintptr(0))
	type layout struct {
		spriteZOffset, typeIndex, lightColor, reservedRGB, drawFunc, drawData  uintptr
		clientUpdate, loopSoundID, next, lifetime, health, healthPadding, size uintptr
	}
	want := layout{22, 28, 48, 60, 88, 92, 100, 104, 108, 120, 124, 126, 128}
	if ptrSize == 8 {
		want = layout{34, 40, 64, 88, 120, 128, 144, 152, 160, 176, 180, 182, 184}
	}
	got := layout{
		unsafe.Offsetof(typ.SpriteZOffset),
		unsafe.Offsetof(typ.TypeIndex),
		unsafe.Offsetof(typ.LightColor),
		unsafe.Offsetof(typ.ReservedAfterLightRGB),
		unsafe.Offsetof(typ.DrawFunc),
		unsafe.Offsetof(typ.DrawData),
		unsafe.Offsetof(typ.ClientUpdate),
		unsafe.Offsetof(typ.AmbientLoopSoundID),
		unsafe.Offsetof(typ.NextDefinition),
		unsafe.Offsetof(typ.LifetimeFrames),
		unsafe.Offsetof(typ.Health),
		unsafe.Offsetof(typ.HealthPadding),
		unsafe.Sizeof(typ),
	}
	if got != want {
		t.Fatalf("ObjectType native layout mismatch: got %+v, want %+v", got, want)
	}
}
