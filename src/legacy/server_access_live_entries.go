package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverAccessPlayerByName(name *uint16) *server.Player {
	if name == nil {
		return nil
	}
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		if compareLegacyStringWide(&player.NameFinal[0], name) == 0 {
			return player
		}
	}
	return nil
}

func ownedServerWindowEvent(win *gui.Window, event int, a, b uintptr) uintptr {
	if win == nil || !GetClient().Cli().GUI.OwnsWindow(win) {
		return 0
	}
	return serverOptionEvent(win, event, a, b)
}

func ownedServerWindowText(win *gui.Window, event int, text unsafe.Pointer, color uintptr) uintptr {
	if win == nil || !GetClient().Cli().GUI.OwnsWindow(win) {
		return 0
	}
	return serverOptionText(win, event, text, color)
}

func AddServerAccessUser_455920(name *uint16) { addServerAccessPlayer(name) }

func addServerAccessPlayer(name *uint16) int32 {
	win := serverAccessWindows
	if win.root == nil || win.connectedUsers_6D39B4 == nil {
		return 0
	}
	return int32(ownedServerWindowText(win.connectedUsers_6D39B4, 16397, unsafe.Pointer(name), 3))
}

func RemoveServerAccessUser_455950(name *uint16) {
	win := serverAccessWindows
	if win.root == nil {
		return
	}
	if index := findServerAccessPlayer_4559B0(name); index >= 0 {
		ownedServerWindowEvent(win.connectedUsers_6D39B4, 16398, uintptr(index), 0)
		if !serverAccessHasRemoteSelection_455770() {
			enableServerOptionRange(win.root, 10191, 10192, false)
		}
	}
}

func findServerAccessPlayer_4559B0(name *uint16) int32 {
	list := serverAccessWindows.connectedUsers_6D39B4
	if list == nil {
		return -1
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	if data == nil {
		return -1
	}
	for row := 0; row < int(data.ItemCount); row++ {
		entry := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(list, 16406, uintptr(row), 0)))
		if entry != nil && equalLegacyWide(entry, name) {
			return int32(row)
		}
	}
	return -1
}

func serverAccessHasRemoteSelection_455770() bool {
	list := serverAccessWindows.connectedUsers_6D39B4
	selection := (*int32)(alloc.PointerFromNativeWord(ownedServerWindowEvent(list, 16404, 0, 0)))
	for ptr := selection; ptr != nil && *ptr >= 0; ptr = (*int32)(unsafe.Add(unsafe.Pointer(ptr), 4)) {
		name := (*uint16)(alloc.PointerFromNativeWord(ownedServerWindowEvent(list, 16406, uintptr(*ptr), 0)))
		if player := serverAccessPlayerByName(name); player != nil && player.Index() != server.HostPlayerIndex {
			return true
		}
	}
	return false
}
