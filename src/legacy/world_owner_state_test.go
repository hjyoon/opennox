package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestWorldOwnerStatePackedABI(t *testing.T) {
	pointerSize := unsafe.Sizeof(uintptr(0))
	if unsafe.Sizeof(worldOwnerState{}) != 6*pointerSize+8 ||
		unsafe.Offsetof(worldOwnerStorage.localClientPlayerWord_853BB0) != 5*pointerSize ||
		unsafe.Offsetof(worldOwnerStorage.focusGainCallbackCount_68C744) != 6*pointerSize {
		t.Fatal("world owners lost their native ABI offsets")
	}
	old := LocalClientPlayer_853BB0()
	t.Cleanup(func() { SetLocalClientPlayer_853BB0(old) })
	player := new(server.Player)
	SetLocalClientPlayer_853BB0(player)
	if LocalClientPlayer_853BB0() != player || worldOwnerStorage.localClientPlayerWord_853BB0 != uintptr(player.C()) {
		t.Fatal("native local player mirrors disagree")
	}
	SetLocalClientPlayer_853BB0(nil)
	if LocalClientPlayer_853BB0() != nil || worldOwnerStorage.localClientPlayerWord_853BB0 != 0 {
		t.Fatal("clearing the local player left an address")
	}
}
