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
	// GAME.EXE 0043A016–0043A066 sets 0069B558 after opening the player picker.
	legacy.SetLobbyJoinPending_69B558(1)
	legacy.SetClientJoinState_43AF90(legacy.LobbyJoinBrowsing)
	noxServer.SetMainLoopCallback_43DE40(noxWorldPollJoin)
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

// The retained browser still receives modal choices through 00449D04 and 00449D56.
func isNoxWorldDialogChoice(owner *gui.Window, ev gui.WindowEvent) bool {
	choice, ok := ev.(*WindowControlActivated)
	if !ok || activeModalDialog_69F0A4 == nil || modalDialogOwner_69F0A8 != owner || choice.Control.Parent() != activeModalDialog_69F0A4 {
		return false
	}
	id := choice.Control.ID()
	return id == guiDialogOKID || id == guiDialogCancelID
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
	case legacy.LobbyJoinUpdatePasswordButton:
		// The Find control is hidden in OpenNox list mode.
	default:
		if st := noxWorldNative; st != nil && st.refreshDeferred {
			// GAME.EXE 0043A1AC delays a refresh deferred by a modal notice.
			st.refreshDeferred = false
			st.nextRefresh = legacy.PlatformTicks() + noxWorldRefreshDelay
		}
	}
}

func noxWorldJoinDialogCancel() {
	// GAME.EXE 0043A07B leaves the session, resets the join, and shows the browser.
	noxClient.westwoodJoin.leave()
	legacy.ResetLobbyJoinState_43A920()
	showServerBrowser_4379F0()
}
