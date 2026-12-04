package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func wolConnectionText(id string) string {
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	return alloc.GoString16(loadLocalizedString(id, source))
}

func wolWindowVisible(win *gui.Window) bool {
	return win != nil && !win.GetFlags().IsHidden()
}

func Sub_438770() bool {
	switch ClientJoinState_43AF80() {
	case 0:
		listVisible := wolWindowVisible(wolWindowStorage.mapPanel) ||
			wolWindowVisible(wolWindowStorage.regionPanel) ||
			wolWindowVisible(wolWindowStorage.gameList)
		if listVisible && Get_nox_game_createOrJoin_815048() == 0 && Get_dword_5d4594_815044() == 0 &&
			Sub_43AF30() == 0 && !wolWindowVisible(wolWindowStorage.serverInfo) {
			if uint64(uint32(PlatformTicks())) > wolRefreshDeadline {
				Nox_client_refreshServerList_4378B0()
			} else {
				Sub_438770_waitList()
			}
		}
	case 2:
		showWOLConnectionError()
		SetClientJoinState_43AF90(1)
	case 3:
		if uint64(uint32(PlatformTicks())) >= wolConnectDeadline {
			Set_nox_client_connError_814552(8)
			SetClientJoinState_43AF90(2)
		}
	case 4:
		SetClientJoinState_43AF90(3)
		SetModalDialogText_449E30(wolConnectionText("TestCon"))
		Set_qword_5d4594_814956(uint64(uint32(PlatformTicks()) + 20000))
	case 5:
		SetModalDialogTitle_449E00(wolConnectionText("Password"))
		SetModalDialogText_449E30(wolConnectionText("PasswordRequired"))
		SetModalDialogFlags_449EA0(7)
		SetModalDialogFont_44A360(0)
		SetClientJoinState_43AF90(6)
		SetMainMenuLoadingTextHidden_4A24C0(1)
	case 7:
		SetModalDialogFont_44A360(1)
		SetModalDialogText_449E30(wolConnectionText("Connected"))
		SetModalDialogFlags_449EA0(0)
		GetClient().SetDrawFunc(func() bool { return Nox_xxx_cliDrawConnectedLoop_43B360() != 0 })
		SetClientJoinState_43AF90(1)
	case 8:
		ticks := uint64(uint32(PlatformTicks()))
		SetClientJoinState_43AF90(9)
		*memmap.PtrUint64(0x5D4594, 814972) = ticks + 1000
	case 9:
		if uint64(uint32(PlatformTicks())) > memmap.Uint64(0x5D4594, 814972) {
			Nox_client_joinGame_438A90()
		}
	case 10:
		password := (*uint16)(alloc.PointerFromNativeWord(ModalDialogEntryTextPointer_449E60(4)))
		button := legacyWindowChildByID(nil, 4001)
		button.SetEnabled(password != nil && *password != 0)
	}
	return true
}

func showWOLConnectionError() int {
	if HasModalDialog_44A4A0() == 0 {
		OpenModalDialog_449A10(wolWindowStorage.root, "", "", 0, nil, nil)
	}
	code := wolConnectionError
	if code != 8 && code != 9 && code != 10 {
		SetModalDialogTitle_449E00(wolConnectionText("ConnError"))
		code = wolConnectionError
	}
	ids := [...]string{
		"ErrLowPing", "ErrHighPing", "ErrLowLevel", "ErrHighLevel",
		"ErrClosed", "ErrBanned", "ErrWrongPassword", "ErrIllegalClass",
		"ErrTimeOut", "ErrFindFailed", "ErrNeedRefresh", "ErrFull",
		"ErrDupSerial", "ErrWrongVer",
	}
	message := "ConnError"
	if uint(code) < uint(len(ids)) {
		message = ids[code]
	}
	SetModalDialogText_449E30(wolConnectionText(message))
	Set_dword_5d4594_815044(0)
	SetModalDialogFlags_449EA0(1)
	SetModalDialogFont_44A360(1)
	return SetMainMenuLoadingTextHidden_4A24C0(1)
}
