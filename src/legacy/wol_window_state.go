package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// GAME.EXE 0043886E and 00438873 store the reply deadline's low and high words.
var lobbyConnectDeadline_69B500 uint64

const (
	// GAME.EXE 004378C9 and 004378CE (file offsets 0x378C9 and 0x378CE) store the refresh tick count.
	LobbyRefreshStartedAtOffset_69B578 = 0x69B578 - 0x5D4594
	// GAME.EXE 0043A953 (PE32 file offset 0x3A953) checks this word before dismissing the dialog.
	lobbyKeepDialogOnResetOffset_69B580 = 0x69B580 - 0x5D4594
)

func LobbyRefreshStartedAt_69B578() uint64 {
	return memmap.Uint64(0x5D4594, LobbyRefreshStartedAtOffset_69B578)
}

func SetLobbyRefreshStartedAt_69B578(ticks uint64) {
	*memmap.PtrUint64(0x5D4594, LobbyRefreshStartedAtOffset_69B578) = ticks
}

type wolWindowState struct {
	root             *gui.Window    // GAME.EXE 0069B518.
	mapPanel         *gui.Window    // GAME.EXE 0069B51C.
	regionPanel      *gui.Window    // GAME.EXE 00437B40 stores it at 0069B520.
	filter           *gui.Window    // GAME.EXE 00437BD1 stores it at 0069B524.
	heading          *gui.Window    // GAME.EXE 0069B528.
	serverInfo       *gui.Window    // GAME.EXE 0069B52C.
	serverDetails    *gui.Window    // GAME.EXE 0069B530.
	serverInfoButton *gui.Window    // GAME.EXE 00437BF2 stores it at 0069B534.
	gameList         *gui.Window    // GAME.EXE 0069B538.
	gameColumns      [5]*gui.Window // GAME.EXE 00437C08 through 00437C53 fill the PE32 array at 0069B53C.
}

var wolWindowStorage wolWindowState

func LobbyServerInfoWindow_69B52C() *gui.Window {
	return wolWindowStorage.serverInfo
}

func LobbyBrowserHeading_69B528() *gui.Window {
	return wolWindowStorage.heading
}

func LobbyServerMapWindow_69B51C() *gui.Window {
	return wolWindowStorage.mapPanel
}

func LobbyBrowserWindow_69B518() *gui.Window {
	root := wolWindowStorage.root
	if root != nil && root.Flags.Has(gui.StatusDestroyed) {
		return nil
	}
	return root
}

// BindLobbyBrowser_69B518 publishes the browser and its detached details window
// to the connection state and clears them when the browser is released.
func BindLobbyBrowser_69B518(root, info *gui.Window) {
	previous := wolWindowStorage.root
	wolWindowStorage.root, wolWindowStorage.serverInfo = root, info
	if root == nil || root == previous {
		return
	}
	root.AddCleanup(func() {
		if wolWindowStorage.root == root {
			wolWindowStorage.root, wolWindowStorage.serverInfo = nil, nil
		}
	})
}

func LobbyServerDetailsList_69B530() *gui.Window {
	return wolWindowStorage.serverDetails
}

func SetLobbyConnectDeadline_69B500(deadline uint64) {
	lobbyConnectDeadline_69B500 = deadline
}

func notifyWOLDisconnected(id string, pending *uint32) {
	if LobbyBrowserWindow_69B518() == nil {
		*pending = 1
		return
	}
	showWOLDisconnectedNotice(id, pending)
}

const wolDisconnectStringsFile = "noxworld.c"

func showWOLDisconnectedNotice(id string, pending *uint32) {
	world := GetServer().S()
	message := world.OriginalLocalizedText_40F1D0(id, wolDisconnectStringsFile)
	title := world.OriginalLocalizedText_40F1D0("Notification", wolDisconnectStringsFile)
	OpenModalDialogWithText_449A10(nil, &title, &message, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
	SetModalDialogFont_44A360(1)
	*pending = 0
}

// GAME.EXE 0043B6E0 (PE32 file offset 0x3B6E0) shows or defers the kick notice.
func notifyWOLKick_43B6E0() {
	notifyWOLDisconnected("Kicked", &legacyAddressableWords.wolKickedNoticePending_69B58C)
}

// GAME.EXE 0043B750 (PE32 file offset 0x3B750) shows or defers the WOL timeout notice.
func notifyWOLTimeout_43B750() {
	notifyWOLDisconnected("Timeout", &legacyAddressableWords.wolTimeoutNoticePending_69B590)
}

// ShowPendingWOLDisconnectNotice_43806B displays one notice when a new browser
// opens. A pending kick precedes a pending timeout.
func ShowPendingWOLDisconnectNotice_43806B() {
	if pending := &legacyAddressableWords.wolKickedNoticePending_69B58C; *pending != 0 {
		showWOLDisconnectedNotice("Kicked", pending)
	} else if pending := &legacyAddressableWords.wolTimeoutNoticePending_69B590; *pending != 0 {
		showWOLDisconnectedNotice("Timeout", pending)
	}
}

func ShowWOLConnectingDialog_43B630() {
	wolWindowStorage.serverInfo.StackPop()
	message := GetServer().S().OriginalLocalizedText_40F1D0("AttemptingConn", wolDisconnectStringsFile)
	OpenModalDialogWithText_449A10(LobbyBrowserWindow_69B518(), nil, &message, gui.DialogCancelButton|gui.DialogCloseOnResponse, nil, nil)
}
