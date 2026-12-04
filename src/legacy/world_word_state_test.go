package legacy

import (
	"testing"
	"unsafe"
)

func TestWorldWordStatePackedABI(t *testing.T) {
	const words = 15
	if unsafe.Sizeof(worldWordState{}) != words*4 || unsafe.Alignof(worldWordState{}) != 4 {
		t.Fatal("world word storage lost its packed DWORD layout")
	}
	raw := (*[words]uint32)(unsafe.Pointer(worldWordStorage))
	want := [words]uint32{0xffffffff, 0x1d, 14: 1}
	if raw[0] != want[0] || raw[1] != want[1] || raw[14] != want[14] {
		t.Fatalf("critical defaults = %#x, %#x, %#x", raw[0], raw[1], raw[14])
	}
	if &raw[2] != &worldWordStorage.wolServiceCallsDisabled_5D707C ||
		&raw[11] != &worldWordStorage.serverGameplayRules_5D5330 ||
		unsafe.Pointer(&raw[11]) != settingFlagsNativeCell409E40(serverRuleFlagsCell_5D5330) ||
		unsafe.Pointer(serverRuleFlagsDirty_5D5360) != settingFlagsNativeCell409E40(serverRuleDirtyCell_5D5360) {
		t.Fatal("the settings paths do not share their live storage")
	}
}
