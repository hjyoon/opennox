package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_clientIsObserver_4372E0() int {
	player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.local_player_word))
	// The original reads the whole active word, including three reserved bytes.
	return bool2int(player != nil && *(*uint32)(unsafe.Pointer(&player.Active)) == 1 && player.Field3680&3 != 0)
}

func Nox_xxx_playerAnimCheck_4372B0() int {
	player := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	return bool2int(player == nil || player.AnimInd == 1 || player.AnimInd == 2 || player.AnimInd == 51)
}

func Nox_window_set_visible_unk5(visible int) {
	inventoryWindowOwner.weaponHUD.SetHidden(int32(visible) == 0)
}

func Sub_467BB0() { openInventoryTray() }

func openInventoryTray() int32 {
	if result := Nox_gui_xxx_check_446360(); result != 0 {
		return int32(result)
	}
	if inGameOptionsVisible() || inGameInputBindingsVisible() {
		return 1
	}
	if result := memmap.Int32(0x5D4594, 1096672); result != 0 {
		return result
	}
	if Nox_xxx_playerAnimCheck_4372B0() != 0 || pauseFXStateNative57AF30.active {
		return 1
	}
	state := memmap.PtrUint8(0x5D4594, 1049868)
	if *state == 3 || *state == 0 {
		*state = 1
		Nox_xxx_clientPlaySoundSpecial_452D80(789, 100)
	}
	position := legacyWords.dword_5d4594_1062516
	legacyWords.dword_5d4594_1062512 = position
	return int32(position)
}

func Sub_467CA0() { resetInventoryScroll() }

func resetInventoryScroll() int32 {
	if state := Nox_client_inventoryAnimationState(); state == 1 || state == 2 {
		return 1
	}
	legacyWords.dword_5d4594_1062516 = 0
	win := inventoryWindowOwner.slider
	if win == nil {
		return 0
	}
	slider := (*gui.SliderData)(win.WidgetData)
	return int32(gui.EventRespInt(win.Func94(gui.AsWindowEvent(16394, uintptr(slider.Max), 0))))
}
