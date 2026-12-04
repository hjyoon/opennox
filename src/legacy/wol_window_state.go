package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var lobbyConnectDeadline_69B500 uint64

// LobbyRefreshStartedAtOffset_69B578 is relative to the 005D4594 data segment.
const LobbyRefreshStartedAtOffset_69B578 = 815076

type wolWindowState struct {
	root             *gui.Window // GAME.EXE 0069B518.
	mapPanel         *gui.Window // GAME.EXE 0069B51C.
	regionPanel      *gui.Window
	filter           *gui.Window
	heading          *gui.Window // GAME.EXE 0069B528.
	serverInfo       *gui.Window // GAME.EXE 0069B52C.
	serverDetails    *gui.Window // GAME.EXE 0069B530.
	serverInfoButton *gui.Window
	gameList         *gui.Window // GAME.EXE 0069B538.
	gameColumns      [5]*gui.Window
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

func notifyWOLTimeout() {
	wolDisconnectedNotice("Timeout", &legacyAddressableWords.wolTimeoutNoticePending_69B590)
}

func ShowWOLConnectingDialog_43B630() {
	wolWindowStorage.serverInfo.StackPop()
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	message := alloc.GoString16(loadLocalizedString("AttemptingConn", source))
	OpenModalDialog_449A10(wolWindowStorage.root, "", message, gui.DialogFlags(34), nil, nil)
}
