package legacy

import "unsafe"

type serverRosterPlayerEntry struct {
	link    accessListNode416720
	name    [24]uint16
	netCode uint32
	_       [8]byte
}

func Sub_457140(id int, name *uint16) { addServerRosterPlayer(uint32(id), name) }

func addServerRosterPlayer(id uint32, name *uint16) int32 {
	root := serverWindows.players
	if root == nil || name == nil {
		return 0
	}
	list := serverOptionChild(root, 10501)
	if list == nil {
		return 0
	}
	entry := (*serverRosterPlayerEntry)(g2ServerAllocate(1, unsafe.Sizeof(serverRosterPlayerEntry{})))
	if entry == nil {
		return 0
	}
	accessListNativeInit416720(&entry.link)
	accessListNativeAppend416720(&serverRoster.players, &entry.link)
	copyLegacyWide(&entry.name[0], name)
	entry.netCode = id
	return int32(ownedServerWindowText(list, 16397, unsafe.Pointer(name), 3))
}

func Sub_456DF0(id int) { removeServerRosterPlayer(uint32(id)) }

func removeServerRosterPlayer(id uint32) int32 {
	root := serverWindows.players
	if root == nil {
		return 0
	}
	index := findServerRosterPlayer(id, true)
	if index < 0 {
		return -1
	}
	list := serverOptionChild(root, 10501)
	return int32(ownedServerWindowEvent(list, 16398, uintptr(index), 0))
}

func findServerRosterPlayer(id uint32, remove bool) int {
	index := 0
	for node := accessListNativeNext416720(&serverRoster.players); node != nil; node = accessListNativeNext416720(node) {
		if entry := (*serverRosterPlayerEntry)(unsafe.Pointer(node)); entry.netCode == id {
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
