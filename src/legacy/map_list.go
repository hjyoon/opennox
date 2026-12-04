package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE 004D07F7 initializes the map list sentinel at 00748308.
var mapListHead_748308, _ = alloc.New(intrusiveListNode425760{})

type Nox_map_list_item struct {
	list                  intrusiveListNode425760 // PE32 +0x00.
	Name                  [12]byte                // PE32 +0x0C.
	Available             int32                   // PE32 +0x18. Set by 004D0913 after validation.
	MapModeFlags          uint32                  // PE32 +0x1C. Copied from 00974DF0 by 004D0920.
	MinRecommendedPlayers byte                    // PE32 +0x20. First limit in the RecPlayers label.
	MaxRecommendedPlayers byte                    // PE32 +0x21. Second limit in the RecPlayers label.
	ReservedTail          uint16                  // PE32 +0x22. The map scanner leaves this word alone.
}

func Get_nox_common_maplist() unsafe.Pointer {
	return unsafe.Pointer(mapListHead_748308)
}

func InitMapListEntry_425770(entry *Nox_map_list_item) {
	intrusiveListInit425770((*intrusiveListNode425760)(unsafe.Pointer(entry)))
}

func Nox_common_maplist_free_4D0970() {
	head := mapListHead_748308
	for node := head.next; node != nil && node != head; {
		next := node.next
		alloc.FreePtr(unsafe.Pointer(node))
		node = next
	}
	intrusiveListClear425760(head)
}

// ConsoleMapNames4D09B0 reads the bounded names from the native list.
func ConsoleMapNames4D09B0() []string {
	head := mapListHead_748308
	var names []string
	for node := head.next; node != nil && node != head; node = node.next {
		entry := (*Nox_map_list_item)(unsafe.Pointer(node))
		names = append(names, alloc.GoStringS(entry.Name[:]))
	}
	return names
}

func mapMetadataGameModeFlags_4CFFA0(metadata unsafe.Pointer) int32 {
	mapModeFlags := *(*uint32)(unsafe.Add(metadata, MapMetadataModeFlagsFieldOffset_4CFFA4))
	return int32(Nox_mapToGameFlags(int(int32(mapModeFlags))))
}

func mapListGameModeFlags_4CFFC0(entry *Nox_map_list_item) int32 {
	return int32(Nox_mapToGameFlags(int(int32(entry.MapModeFlags))))
}

func firstMapListEntry_4D09B0() *Nox_map_list_item {
	return (*Nox_map_list_item)(unsafe.Pointer(intrusiveListFirstSafe425890(mapListHead_748308)))
}

func nextMapListEntry_4D09C0(entry *Nox_map_list_item) *Nox_map_list_item {
	return (*Nox_map_list_item)(unsafe.Pointer(intrusiveListNextSafe4258A0((*intrusiveListNode425760)(unsafe.Pointer(entry)))))
}

func Nox_common_maplist_add_4D0760(entry *Nox_map_list_item) {
	node := (*intrusiveListNode425760)(unsafe.Pointer(entry))
	name := alloc.GoStringS(entry.Name[:])
	for item := firstMapListEntry_4D09B0(); item != nil; item = nextMapListEntry_4D09C0(item) {
		if name <= alloc.GoStringS(item.Name[:]) {
			intrusiveListBefore4258E0(&item.list, node)
			return
		}
	}
	intrusiveListBefore4258E0(mapListHead_748308, node)
}
