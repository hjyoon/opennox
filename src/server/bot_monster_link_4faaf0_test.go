package server

import (
	"math"
	"reflect"
	"runtime"
	"testing"
	"unsafe"
)

func TestBotMonsterLink4FAAF0NativeWidthAndUnchangedLayout(t *testing.T) {
	var update MonsterUpdateData
	field := reflect.TypeOf(update.BotPlayerUpdate)
	if field.Kind() != reflect.Pointer || field != reflect.TypeOf((*PlayerUpdateData)(nil)) {
		t.Fatalf("PE32 +2180 bot-player link type = %v, want *PlayerUpdateData", field)
	}
	wantSize, wantLink, want546, want547, want548 := uintptr(2200), uintptr(2180), uintptr(2184), uintptr(2188), uintptr(2192)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantSize, wantLink, want546, want547, want548 = 2960, 2928, 2936, 2940, 2944
	}
	if unsafe.Sizeof(update) != wantSize || unsafe.Offsetof(update.BotPlayerUpdate) != wantLink ||
		unsafe.Offsetof(update.LastHitCode) != want546 || unsafe.Offsetof(update.LastHitKind) != want547 ||
		unsafe.Offsetof(update.SpawnGenerator) != want548 || unsafe.Sizeof(update.BotPlayerUpdate) != unsafe.Sizeof(uintptr(0)) {
		t.Fatalf("monster layout: size=%d link=%d/%d fields546..548=%d/%d/%d", unsafe.Sizeof(update),
			unsafe.Offsetof(update.BotPlayerUpdate), unsafe.Sizeof(update.BotPlayerUpdate), unsafe.Offsetof(update.LastHitCode),
			unsafe.Offsetof(update.LastHitKind), unsafe.Offsetof(update.SpawnGenerator))
	}
	player := new(PlayerUpdateData)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(player)) <= math.MaxUint32 {
		t.Fatalf("bot player record=%p, want above 4 GiB", player)
	}
	reflect.ValueOf(&update).Elem().FieldByName("BotPlayerUpdate").Set(reflect.ValueOf(player))
	if got := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&update), wantLink)); got != unsafe.Pointer(player) {
		t.Fatalf("native bot link=%p, want %p", got, player)
	}
	runtime.KeepAlive(player)
}
