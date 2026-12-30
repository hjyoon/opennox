package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	lobbyConnectTimeoutMillis       = 20_000              // GAME.EXE 00438865.
	lobbyJoinRetryDelayMillis       = 1_000               // GAME.EXE 004387E5.
	lobbyRefreshDelayMillis         = 1_000               // GAME.EXE 00438013 and 0043A1B1.
	lobbyRetryDeadlineOffset_69B510 = 0x69B510 - 0x5D4594 // GAME.EXE 004387F7 and 004387FC store both clock words.
)

func wolConnectionText(id string) string {
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	return alloc.GoString16(loadLocalizedString(id, source))
}

func wolWindowVisible(win *gui.Window) bool {
	return win != nil && !win.GetFlags().IsHidden()
}

// AwaitLobbyJoinReply starts the reply window after a request or password.
func AwaitLobbyJoinReply() {
	SetClientJoinState_43AF90(LobbyJoinWaitingForReply)
	restartLobbyJoinReplyDeadline()
}

func restartLobbyJoinReplyDeadline() {
	SetLobbyConnectDeadline_69B500(PlatformTicks() + lobbyConnectTimeoutMillis)
}

// ResetLobbyJoin returns to browsing and closes the join packet gate.
func ResetLobbyJoin() {
	SetLobbyJoinPending_69B558(0)
	SetClientJoinState_43AF90(LobbyJoinBrowsing)
}

// UpdateServerBrowserConnection_438770 advances discovery and join states.
// GAME.EXE PE32 file offset 0x38770.
func UpdateServerBrowserConnection_438770() bool {
	switch ClientJoinState_43AF80() {
	case LobbyJoinBrowsing:
		listVisible := wolWindowVisible(wolWindowStorage.mapPanel) ||
			wolWindowVisible(wolWindowStorage.regionPanel) ||
			wolWindowVisible(wolWindowStorage.gameList)
		if listVisible && LobbyHostSelectionActive_69B55C() == 0 && LobbyJoinPending_69B558() == 0 &&
			WOLServerRecordReady_43AF30() == 0 && !wolWindowVisible(wolWindowStorage.serverInfo) {
			if PlatformTicks() > lobbyRefreshDeadline_69B570 {
				RefreshLobbyServerList_4378B0()
			} else {
				CollectLobbyDiscoveryResults_438770()
			}
		}
	case LobbyJoinShowError:
		showWOLConnectionError_438BD0()
		SetClientJoinState_43AF90(LobbyJoinResultShown)
	case LobbyJoinWaitingForReply:
		if PlatformTicks() >= lobbyConnectDeadline_69B500 {
			SetLobbyJoinError_69B36C(8)
			SetClientJoinState_43AF90(LobbyJoinShowError)
		}
	case LobbyJoinShowConnectionTest:
		SetClientJoinState_43AF90(LobbyJoinWaitingForReply)
		SetModalDialogText_449E30(wolConnectionText("TestCon"))
		restartLobbyJoinReplyDeadline()
	case LobbyJoinShowPasswordPrompt:
		SetModalDialogTitle_449E00(wolConnectionText("Password"))
		SetModalDialogText_449E30(wolConnectionText("PasswordRequired"))
		SetModalDialogFlags_449EA0(7)
		SetModalDialogFont_44A360(0)
		SetClientJoinState_43AF90(LobbyJoinEnteringPassword)
		SetMainMenuLoadingTextHidden_4A24C0(1)
	case LobbyJoinShowConnected:
		SetModalDialogFont_44A360(1)
		SetModalDialogText_449E30(wolConnectionText("Connected"))
		SetModalDialogFlags_449EA0(0)
		GetClient().SetDrawFunc(func() bool { return Nox_xxx_cliDrawConnectedLoop_43B360() != 0 })
		SetClientJoinState_43AF90(LobbyJoinResultShown)
	case LobbyJoinScheduleRetry:
		nowMillis := PlatformTicks()
		SetClientJoinState_43AF90(LobbyJoinWaitingToRetry)
		*memmap.PtrUint64(0x5D4594, lobbyRetryDeadlineOffset_69B510) = nowMillis + lobbyJoinRetryDelayMillis
	case LobbyJoinWaitingToRetry:
		if PlatformTicks() > memmap.Uint64(0x5D4594, lobbyRetryDeadlineOffset_69B510) {
			Nox_client_joinGame_438A90()
		}
	case LobbyJoinUpdatePasswordButton:
		password := (*uint16)(alloc.PointerFromNativeWord(ModalDialogEntryTextPointer_449E60(4)))
		button := legacyWindowChildByID(nil, 4001)
		button.SetEnabled(password != nil && *password != 0)
	}
	return true
}

func showWOLConnectionError_438BD0() int {
	if HasModalDialog_44A4A0() == 0 {
		OpenModalDialog_449A10(wolWindowStorage.root, "", "", 0, nil, nil)
	}
	code := lobbyJoinError_69B36C
	if code != 8 && code != 9 && code != 10 {
		SetModalDialogTitle_449E00(wolConnectionText("ConnError"))
		code = lobbyJoinError_69B36C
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
