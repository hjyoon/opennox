package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestLobbyRefreshDeadlineAcrossClockRollover(t *testing.T) {
	const deadline = 1<<32 + 500
	oldState := ClientJoinState_43AF80()
	oldSelection, oldPending := LobbyHostSelectionActive_69B55C(), LobbyJoinPending_69B558()
	oldReady, oldWindows, oldDeadline := clientUIWords.wolServerRecordReady_69B560, wolWindowStorage, lobbyRefreshDeadline_69B570
	oldClock, oldRefresh, oldCollect := PlatformTicks, RefreshLobbyServerList_4378B0, CollectLobbyDiscoveryResults_438770
	guiSystem := gui.NewHigh(nil)
	t.Cleanup(func() {
		SetClientJoinState_43AF90(oldState)
		SetLobbyHostSelectionActive_69B55C(oldSelection)
		SetLobbyJoinPending_69B558(oldPending)
		clientUIWords.wolServerRecordReady_69B560, wolWindowStorage, lobbyRefreshDeadline_69B570 = oldReady, oldWindows, oldDeadline
		PlatformTicks, RefreshLobbyServerList_4378B0, CollectLobbyDiscoveryResults_438770 = oldClock, oldRefresh, oldCollect
		guiSystem.DestroyAll()
	})
	wolWindowStorage = wolWindowState{mapPanel: guiSystem.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 32, 32, nil)}
	SetLobbyHostSelectionActive_69B55C(0)
	SetLobbyJoinPending_69B558(0)
	clientUIWords.wolServerRecordReady_69B560 = 0
	SetClientJoinState_43AF90(LobbyJoinBrowsing)
	SetLobbyRefreshDeadline_69B570(deadline)
	var now uint64 = deadline
	PlatformTicks = func() uint64 { return now }
	var refreshed, collected int
	RefreshLobbyServerList_4378B0 = func() { refreshed++ }
	CollectLobbyDiscoveryResults_438770 = func() { collected++ }
	UpdateServerBrowserConnection_438770()
	if refreshed != 0 || collected != 1 {
		t.Fatalf("at deadline refreshed %d times and collected %d times", refreshed, collected)
	}
	now++
	UpdateServerBrowserConnection_438770()
	if refreshed != 1 || collected != 1 {
		t.Fatalf("after deadline refreshed %d times and collected %d times", refreshed, collected)
	}
}
