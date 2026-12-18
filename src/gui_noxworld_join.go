package opennox

import (
	"net/netip"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func startNoxWorldJoin() {
	// GAME.EXE 43A02B..43A06C sets 69B558 after opening the player
	// picker. Install the join dispatcher while the native list is hidden.
	legacy.SetLobbyJoinPending_69B558(1)
	legacy.SetClientJoinState_43AF90(legacy.LobbyJoinBrowsing)
	noxServer.SetUpdateFunc2(noxWorldPollJoin)
}

func noxWorldPollJoin() bool {
	if noxClient != nil {
		noxClient.westwoodJoin.poll()
	}
	state := legacy.ClientJoinState_43AF80()
	if state == legacy.LobbyJoinBrowsing {
		// Player selection has not sent the request yet. Do not enter the
		// old dispatcher's discovery branch with its unused window globals.
		return true
	}
	// Retain the existing 438770 states, including the 20-second deadline,
	// ping/password handling, delayed retry and connected draw callback.
	ok := legacy.UpdateServerBrowserConnection_438770()
	if state == legacy.LobbyJoinShowError && noxClient != nil {
		noxClient.westwoodJoin.leave()
	}
	return ok
}

func noxWorldJoinDialogOK() {
	switch legacy.ClientJoinState_43AF80() {
	case legacy.LobbyJoinEnteringPassword:
		text := (*uint16)(gui.EventRespPtr(modalDialogEntryTextResponse_449E60(4)))
		password := noxnet.NewLobbyPassword(alloc.String16UnitsN(text, len(noxnet.LobbyPassword{})-1))
		packet, err := netmsg.Append([]byte{0, 0}, &password)
		if err == nil {
			addr := netip.AddrPortFrom(legacy.SelectedLobbyIPv4_43B300(), selectedLobbyUDPPort())
			_, _ = sendToServer(addr, packet)
		}
		legacy.AwaitLobbyJoinReply()
		setModalDialogFlags_449EA0(0)
	case legacy.LobbyJoinResultShown:
		noxWorldJoinDialogCancel()
	}
}

func noxWorldJoinDialogCancel() {
	// GAME.EXE 43A07B closes the dialog and returns to the browser.
	noxClient.westwoodJoin.leave()
	legacy.ResetLobbyJoin()
	dismissActiveDialog_44A400()
	showServerBrowser_4379F0()
}
