package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The native ABI tests snapshot 16 bytes on either side of the dirty word.
var settingsDirtyStorage, _ = alloc.NewHigh(struct {
	before [16]byte
	dirty  int32
	after  [16]byte
}{})

// GAME.EXE 00409E53 marks the rule settings dirty through this PE32 DWORD.
var serverRuleFlagsDirty_5D5360 = &settingsDirtyStorage.dirty

// Subflags and the settings dirty word use separate native DWORD cells.
func settingFlagsNativeCell409E40(field int) unsafe.Pointer {
	switch field {
	case serverRuleFlagsCell_5D5330:
		return unsafe.Pointer(&worldWordStorage.serverGameplayRules_5D5330)
	case serverRuleDirtyCell_5D5360:
		return unsafe.Pointer(serverRuleFlagsDirty_5D5360)
	default:
		panic("unknown setting flags field")
	}
}

func resetPlayerCampingForRuleChange_4D7EA0() int32 {
	GetServer().S().ResetAllPlayerCamping_4D7EA0()
	return 0
}
