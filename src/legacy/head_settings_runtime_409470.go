package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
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
func hasServerSettingsGameFlags_40A5C0(mask uint32) bool {
	return hasServerSettingsGameFlagsInWorld_40A5C0(nil, mask)
}

func hasServerSettingsGameFlagsInWorld_40A5C0(world *server.Server, mask uint32) bool {
	if o := headSettingsObserved409470; o != nil && o.Flags != nil {
		return o.Flags(mask)
	}
	return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameFlag(mask))
}
func sendServerUpdateRatePacketInWorld_4D7F10(world *server.Server, recipient int32) int32 {
	if o := headSettingsObserved409470; o != nil && o.Notify != nil {
		return o.Notify(recipient)
	}
	packet := encodeUpdateRatePacket_4D7F10(ServerUpdateRateInWorld_40A6C0(world))
	if world == nil {
		world = GetServer().S()
	}
	return int32(world.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1))
}
func compareSettingsCStringsIgnoreCase_407B00(left, right unsafe.Pointer) int32 {
	return compareLegacyStringBytes(left, right, -1)
}
