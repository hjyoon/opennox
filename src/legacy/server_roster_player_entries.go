package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

// GAME.EXE 0045714B allocates the 0x48-byte PE32 roster record.
type serverRosterPlayerEntry struct {
	link       accessListNode416720 // PE32 +0x00, list head at 006D3A28.
	playerName [24]uint16           // PE32 +0x0C at 00457169.
	netCode    uint32               // PE32 +0x3C at 0045717C.
	_          [8]byte              // PE32 +0x40.
}

func AddServerRosterPlayer_457140(netCode int, name *uint16) {
	addServerRosterPlayer_457140(uint32(netCode), name)
}

func addServerRosterPlayer_457140(netCode uint32, name *uint16) int32 {
	root := serverWindows.players
	if root == nil || name == nil {
		return 0
	}
	list := serverOptionChild(root, serverRosterPlayerListID)
	if list == nil {
		return 0
	}
	entry := (*serverRosterPlayerEntry)(g2ServerAllocate(1, unsafe.Sizeof(serverRosterPlayerEntry{})))
	if entry == nil {
		return 0
	}
	accessListNativeInit416720(&entry.link)
	accessListNativeAppend416720(&serverRoster.players, &entry.link)
	copyLegacyWide(&entry.playerName[0], name)
	entry.netCode = netCode
	return int32(ownedServerWindowText(list, gui.EventListAddText, unsafe.Pointer(name), serverRosterUnassignedRowColorIndex))
}

func RemoveServerRosterPlayer_456DF0(netCode int) {
	removeServerRosterPlayer_456DF0(uint32(netCode))
}

func removeServerRosterPlayer_456DF0(netCode uint32) int32 {
	if serverWindows.players == nil {
		return 0
	}
	index := findServerRosterPlayer_456E40(netCode, true)
	if index < 0 {
		return -1
	}
	// 00456E10 reloads the active roster after removing and releasing the record.
	list := serverOptionChild(serverWindows.players, serverRosterPlayerListID)
	return int32(ownedServerWindowEvent(list, gui.EventListDeleteItem, uintptr(index), 0))
}

func findServerRosterPlayer_456E40(netCode uint32, remove bool) int {
	index := 0
	for node := accessListNativeNext416720(&serverRoster.players); node != nil; node = accessListNativeNext416720(node) {
		if entry := (*serverRosterPlayerEntry)(unsafe.Pointer(node)); entry.netCode == netCode {
			if remove {
				accessListNativeRemove416720(node)
				g2ServerRelease(unsafe.Pointer(node))
			}
			return index
		}
		index++
	}
	return -1
}
