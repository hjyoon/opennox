package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestWorldOwnerStatePackedABI(t *testing.T) {
	pointerSize := unsafe.Sizeof(uintptr(0))
	if unsafe.Sizeof(worldOwnerState{}) != 6*pointerSize+8 ||
		unsafe.Offsetof(worldOwnerStorage.local_player_word) != 5*pointerSize ||
		unsafe.Offsetof(worldOwnerStorage.focusGainCallbackCount_68C744) != 6*pointerSize {
		t.Fatal("world owners lost their native ABI offsets")
	}
	old := Get_dword_8531A0_2576()
	t.Cleanup(func() { Set_dword_8531A0_2576(old) })
	player := new(server.Player)
	Set_dword_8531A0_2576(player)
	if Get_dword_8531A0_2576() != player || worldOwnerStorage.local_player_word != uintptr(player.C()) {
		t.Fatal("native local player mirrors disagree")
	}
	Set_dword_8531A0_2576(nil)
	if Get_dword_8531A0_2576() != nil || worldOwnerStorage.local_player_word != 0 {
		t.Fatal("clearing the local player left an address")
	}
}
