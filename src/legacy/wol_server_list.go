package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type wolServerListNode struct {
	link   intrusiveListNode425760
	record Nox_gui_server_ent_t
	row    *gui.Window
}

var wolServerList intrusiveListNode425760

func lobbyServerListHead_4A0020() *intrusiveListNode425760 { return &wolServerList }

// WOLServerSortMode_5AFB30 is shared by every browser opened in this process.
func WOLServerSortMode_5AFB30() *uint32 {
	return &legacyAddressableWords.wolServerSortMode_5AFB30
}

func SelectWOLServerSortMode_4A0290(buttonID int) int {
	current := WOLServerSortMode_5AFB30()
	column := buttonID - 10047
	if column < 0 || column >= 5 {
		return int(*current)
	}
	mode := uint32(2 * column)
	if *current == mode {
		mode++
	}
	*current = mode
	return int(mode)
}

func ensureWOLServerList() {
	if wolServerList.next == nil || wolServerList.prev == nil {
		intrusiveListClear425760(&wolServerList)
	}
}

func ClearLobbyServerList_49FFA0(destroy int) { clearWOLServers(int32(destroy) != 0) }

func clearWOLServers(destroy bool) {
	head := lobbyServerListHead_4A0020()
	initialized := memmap.PtrUint32(0x5D4594, 1305808)
	if *initialized == 0 {
		intrusiveListClear425760(head)
	} else {
		ensureWOLServerList()
	}
	for item := intrusiveListFirstSafe425890(head); item != nil; {
		next := intrusiveListNextSafe4258A0(item)
		node := (*wolServerListNode)(unsafe.Pointer(item))
		intrusiveListRemove425920(item)
		if destroy && node.row != nil {
			destroyClientWindow(node.row)
		}
		alloc.FreeWithCRT(unsafe.Pointer(node))
		item = next
	}
	*initialized = 1
}

func assignWOLSortKey(record *Nox_gui_server_ent_t, mode uint32) {
	// GAME.EXE 004A0236 and 004A0243 (file offsets 0xA0236 and 0xA0243).
	const accessSortMask = server.ServerClosed | server.ServerPrivate

	switch mode {
	case 2:
		record.SortKey = int32(record.CurrentPlayerCount)
	case 3:
		record.SortKey = 32 - int32(record.CurrentPlayerCount)
	case 6:
		record.SortKey = record.PingMilliseconds
	case 7:
		record.SortKey = 1000 - record.PingMilliseconds
	case 8:
		record.SortKey = int32(server.ServerFlags(record.AccessFlags) & accessSortMask)
	case 9:
		record.SortKey = int32(accessSortMask) - int32(server.ServerFlags(record.AccessFlags)&accessSortMask)
	}
}

func wolServerSortsBefore(a, b *Nox_gui_server_ent_t, mode uint32) bool {
	switch mode {
	case 0, 1:
		cmp := compareLegacyStringBytes(unsafe.Pointer(&a.ServerNameText[0]), unsafe.Pointer(&b.ServerNameText[0]), -1)
		if mode == 0 {
			return cmp <= 0
		}
		return cmp >= 0
	case 4, 5:
		first := wolGameModeLabel(a.Flags())
		second := wolGameModeLabel(b.Flags())
		cmp := compareWOLModeLabels(first, second)
		if mode == 4 {
			return cmp <= 0
		}
		return cmp >= 0
	case 2, 3, 6, 7, 8, 9:
		return a.SortKey <= b.SortKey
	}
	return false
}

func insertWOLServerNode(node *intrusiveListNode425760) int32 {
	record := &(*wolServerListNode)(unsafe.Pointer(node)).record
	mode := *WOLServerSortMode_5AFB30()
	assignWOLSortKey(record, mode)
	head := lobbyServerListHead_4A0020()
	var index int32
	for item := intrusiveListFirstSafe425890(head); item != nil; item = intrusiveListNextSafe4258A0(item) {
		candidate := &(*wolServerListNode)(unsafe.Pointer(item)).record
		if wolServerSortsBefore(record, candidate, mode) {
			intrusiveListBefore4258E0(item, node)
			return index
		}
		index++
	}
	intrusiveListBefore4258E0(head, node)
	return index
}

func Nox_wol_servers_addResult_4A0030(record *Nox_gui_server_ent_t) { addWOLServer(record) }

func addWOLServer(record *Nox_gui_server_ent_t) int32 {
	if record == nil {
		return -1
	}
	ensureWOLServerList()
	node := (*wolServerListNode)(alloc.CallocC(1, unsafe.Sizeof(wolServerListNode{})))
	if node == nil {
		return -1
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(&node.record)), server.PublishedServerRecordSizePE32)
	src := unsafe.Slice((*byte)(unsafe.Pointer(record)), server.PublishedServerRecordSizePE32)
	copy(dst, src)
	return insertWOLServerNode(&node.link)
}

func resortLobbyResults_4A0390() {
	head := lobbyServerListHead_4A0020()
	var items []*intrusiveListNode425760
	for item := intrusiveListFirstSafe425890(head); item != nil; {
		next := intrusiveListNextSafe4258A0(item)
		intrusiveListRemove425920(item)
		items = append(items, item)
		item = next
	}
	for _, item := range items {
		insertWOLServerNode(item)
	}
	RefreshLobbyMapRows_4A0360()
}

func IsNewLobbyServerEndpoint_4A0410(address string, port int) bool {
	if end := strings.IndexByte(address, 0); end >= 0 {
		address = address[:end]
	}
	// GAME.EXE 004A0462 compares the complete port WORD without sign extension.
	portWord := int(uint16(port))
	for item := intrusiveListFirstSafe425890(lobbyServerListHead_4A0020()); item != nil; item = intrusiveListNextSafe4258A0(item) {
		server := &(*wolServerListNode)(unsafe.Pointer(item)).record
		if server.Addr() == address && server.Port() == portWord {
			return false
		}
	}
	return true
}

func findLobbyServerByResultID_4A0490(id uint32) *Nox_gui_server_ent_t {
	for item := intrusiveListFirstSafe425890(lobbyServerListHead_4A0020()); item != nil; item = intrusiveListNextSafe4258A0(item) {
		record := &(*wolServerListNode)(unsafe.Pointer(item)).record
		if record.ResultIndex == id {
			return record
		}
	}
	return nil
}

func lobbyServerAtIndex_4A04C0(index int32) *Nox_gui_server_ent_t {
	for item := intrusiveListFirstSafe425890(lobbyServerListHead_4A0020()); item != nil; item = intrusiveListNextSafe4258A0(item) {
		if index == 0 {
			return &(*wolServerListNode)(unsafe.Pointer(item)).record
		}
		index--
	}
	return nil
}
