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
var settingsDirtyWord = &settingsDirtyStorage.dirty

// Subflags and the settings dirty word use separate native DWORD cells.
func settingFlagsNativeCell409E40(field int) unsafe.Pointer {
	switch field {
	case 0:
		return unsafe.Pointer(&worldWordStorage.serverGameplayRules_5D5330)
	case 1:
		return unsafe.Pointer(settingsDirtyWord)
	default:
		panic("unknown setting flags field")
	}
}

func settingFlagsNativeRefresh409E40() int32 {
	GetServer().S().ResetAllPlayerCamping_4D7EA0()
	return 0
}
