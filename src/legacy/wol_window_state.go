package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var wolConnectDeadline uint64

type wolWindowState struct {
	root             *gui.Window
	mapPanel         *gui.Window
	regionPanel      *gui.Window
	filter           *gui.Window
	heading          *gui.Window
	serverInfo       *gui.Window
	serverDetails    *gui.Window
	serverInfoButton *gui.Window
	gameList         *gui.Window
	gameColumns      [5]*gui.Window
}

var wolWindowStorage wolWindowState

func Get_dword_5d4594_815000() *gui.Window {
	return wolWindowStorage.serverInfo
}

func Get_dword_5d4594_814996() *gui.Window {
	return wolWindowStorage.heading
}

func Get_dword_5d4594_814984() *gui.Window {
	return wolWindowStorage.mapPanel
}

func Get_nox_wol_wnd_world_814980() *gui.Window {
	return wolWindowStorage.root
}

func Get_dword_5d4594_815004() *gui.Window {
	return wolWindowStorage.serverDetails
}

func Set_qword_5d4594_814956(v uint64) {
	wolConnectDeadline = v
}

func wolDisconnectedNotice(id string, pending *uint32) {
	if wolWindowStorage.root == nil {
		*pending = 1
		return
	}
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	message := alloc.GoString16(loadLocalizedString(id, source))
	title := alloc.GoString16(loadLocalizedString("Notification", source))
	Nox_xxx_dialogMsgBoxCreate_449A10(nil, title, message, gui.DialogFlags(33), nil, nil)
	Sub_44A360(1)
	*pending = 0
}

func notifyWOLTimeout() {
	wolDisconnectedNotice("Timeout", &legacyAddressableWords.dword_5d4594_815100)
}

func Sub_43B630() {
	wolWindowStorage.serverInfo.StackPop()
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	message := alloc.GoString16(loadLocalizedString("AttemptingConn", source))
	Nox_xxx_dialogMsgBoxCreate_449A10(wolWindowStorage.root, "", message, gui.DialogFlags(34), nil, nil)
}
