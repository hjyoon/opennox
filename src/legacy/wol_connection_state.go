package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const lobbyRetryDeadlineOffset_69B510 = 814972

func wolConnectionText(id string) string {
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	return alloc.GoString16(loadLocalizedString(id, source))
}

func wolWindowVisible(win *gui.Window) bool {
	return win != nil && !win.GetFlags().IsHidden()
}

func UpdateServerBrowserConnection_438770() bool {
	switch ClientJoinState_43AF80() {
	case 0:
		listVisible := wolWindowVisible(wolWindowStorage.mapPanel) ||
			wolWindowVisible(wolWindowStorage.regionPanel) ||
			wolWindowVisible(wolWindowStorage.gameList)
		if listVisible && LobbyHostSelectionActive_69B55C() == 0 && LobbyJoinPending_69B558() == 0 &&
			WOLServerRecordReady_43AF30() == 0 && !wolWindowVisible(wolWindowStorage.serverInfo) {
			if uint64(uint32(PlatformTicks())) > wolRefreshDeadline {
				RefreshLobbyServerList_4378B0()
			} else {
				CollectLobbyDiscoveryResults_438770()
			}
		}
	case 2:
		showWOLConnectionError()
		SetClientJoinState_43AF90(1)
	case 3:
		if uint64(uint32(PlatformTicks())) >= lobbyConnectDeadline_69B500 {
			Set_nox_client_connError_814552(8)
			SetClientJoinState_43AF90(2)
		}
	case 4:
		SetClientJoinState_43AF90(3)
		SetModalDialogText_449E30(wolConnectionText("TestCon"))
		SetLobbyConnectDeadline_69B500(uint64(uint32(PlatformTicks()) + 20000))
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
		*memmap.PtrUint64(0x5D4594, lobbyRetryDeadlineOffset_69B510) = ticks + 1000
	case 9:
		if uint64(uint32(PlatformTicks())) > memmap.Uint64(0x5D4594, lobbyRetryDeadlineOffset_69B510) {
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
	SetLobbyJoinPending_69B558(0)
	SetModalDialogFlags_449EA0(1)
	SetModalDialogFont_44A360(1)
	return SetMainMenuLoadingTextHidden_4A24C0(1)
}
