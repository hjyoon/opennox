package legacy

import "github.com/opennox/opennox/v1/common/memmap"

func Nox_xxx_consoleEsc_49B7A0() {
	if memmap.Uint32(0x5D4594, InGameHUDHiddenOffset_6E0174) != 0 || Nox_video_inFadeTransition_44E0D0() != 0 {
		return
	}
	closed := cancelQuickbarInputDrag()
	if closeClientChat_46A6A0() || closed {
		return
	}
	if BookRewardActive_45D9B0() == 1 {
		FinishBookRewardAnimation_45D870()
		return
	}

	// Each handler runs before testing whether this Escape was consumed.
	closed = ItemAmountCancel4BFE40() != 0
	closed = closeQuickbar() != 0 || closed
	closed = closeInventoryIdentify_462740() || closed
	if CancelModalDialog_44A4E0() != 0 || closed {
		return
	}
	switch clientUIWords.shopMode_6E0918 {
	case ShopModeStock, ShopModeSell, ShopModeRepair:
		setShopMode_4795A0(ShopModeGreeting)
		return
	}
	if tryClientShopClose_478040() != 0 || closeNPCDialogChoice_479950() {
		return
	}

	closed = CloseInventoryTray_467C10() != 0
	closed = Nox_xxx_bookHideMB_45ACA0(0) != 0 || closed
	closed = Nox_gui_console_Hide_4512B0() != 0 || closed
	closed = closeMOTD() || closed
	closed = Nox_xxx_guiServerOptionsTryHide_4574D0() != 0 || closed
	closed = closeClientVoteWindow_48CAD0() != 0 || closed
	closed = closeInGameOptions_4AD9B0(true) || closed
	closed = closeGameInputBindings_4C35B0(true) != 0 || closed
	if HideCampaignSaveWindow_46D6F0() != 0 || closed {
		return
	}
	if CanStartCoopSaveLoad_4DCCB0() != 0 {
		ToggleEscapeMenu_445C40()
	} else {
		Nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
	}
}
