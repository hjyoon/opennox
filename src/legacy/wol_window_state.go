package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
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
	return wolWindowStorage.root
}

func LobbyServerDetailsList_69B530() *gui.Window {
	return wolWindowStorage.serverDetails
}

func SetLobbyConnectDeadline_69B500(deadline uint64) {
	lobbyConnectDeadline_69B500 = deadline
}

func wolDisconnectedNotice(id string, pending *uint32) {
	if wolWindowStorage.root == nil {
		*pending = 1
		return
	}
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	message := alloc.GoString16(loadLocalizedString(id, source))
	title := alloc.GoString16(loadLocalizedString("Notification", source))
	OpenModalDialog_449A10(nil, title, message, gui.DialogFlags(33), nil, nil)
	SetModalDialogFont_44A360(1)
	*pending = 0
}

// GAME.EXE 0043B750 (PE32 file offset 0x3B750) shows or defers the WOL timeout notice.
func notifyWOLTimeout_43B750() {
	wolDisconnectedNotice("Timeout", &legacyAddressableWords.wolTimeoutNoticePending_69B590)
}

func ShowWOLConnectingDialog_43B630() {
	wolWindowStorage.serverInfo.StackPop()
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	message := alloc.GoString16(loadLocalizedString("AttemptingConn", source))
	OpenModalDialog_449A10(wolWindowStorage.root, "", message, gui.DialogFlags(34), nil, nil)
}
