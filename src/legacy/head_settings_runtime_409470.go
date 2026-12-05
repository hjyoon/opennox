package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Serial fixture hook. Each call reads the current observer afresh; a nested
// service may install its own observer and restore it before returning.
type headSettingsObserver409470 struct {
	Flags  func(uint32) bool
	Notify func(int32) int32
}

var headSettingsObserved409470 *headSettingsObserver409470

func headSettingsObserve409470(o *headSettingsObserver409470) func() {
	previous := headSettingsObserved409470
	headSettingsObserved409470 = o
	return func() {
		if headSettingsObserved409470 != o {
			panic("head settings observer restore order")
		}
		headSettingsObserved409470 = previous
	}
}
func headSettingsFlags409470(mask uint32) bool {
	if o := headSettingsObserved409470; o != nil && o.Flags != nil {
		return o.Flags(mask)
	}
	return noxflags.HasGame(noxflags.GameFlag(mask))
}
func headSettingsNotify409470(v int32) int32 {
	if o := headSettingsObserved409470; o != nil && o.Notify != nil {
		return o.Notify(v)
	}
	packet := [2]byte{0xec, byte(serverUpdateRate_40A6C0())}
	return int32(GetServer().S().QueueSequencedImportantPacket_4E5390(int(v), packet[:], nil, 1))
}
func headSettingsCompare409470(a, b unsafe.Pointer) int32 {
	return compareLegacyStringBytes(a, b, -1)
}
