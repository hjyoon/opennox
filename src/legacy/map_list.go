package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Keep the native sentinel address stable across scans and list resets.
var mapListHead, _ = alloc.New(intrusiveListNode425760{})

type nativeListItem struct {
	next *nativeListItem
	prev *nativeListItem
	head *nativeListItem
}

type Nox_map_list_item struct {
	list      intrusiveListNode425760 // native list prefix
	Name      [12]byte                // 3, 12
	Field_6   int32                   // 6, 24
	Field_7   uint32                  // 7, 28
	Field_8_0 byte                    // 8, 32
	Field_8_1 byte                    // 8, 33
	Field_8_2 uint16                  // 8, 34
}

func Get_nox_common_maplist() unsafe.Pointer {
	return unsafe.Pointer(mapListHead)
}

func Sub_425770(p *Nox_map_list_item) {
	intrusiveListInit425770((*intrusiveListNode425760)(unsafe.Pointer(p)))
}

func Nox_common_maplist_free_4D0970() {
	head := (*nativeListItem)(unsafe.Pointer(mapListHead))
	for it := head.next; it != nil && it != head; {
		next := it.next
		alloc.FreePtr(unsafe.Pointer(it))
		it = next
	}
	head.next = head
	head.prev = head
	head.head = head
}

// ConsoleMapNames4D09B0 reads the bounded names from the native list.
func ConsoleMapNames4D09B0() []string {
	head := (*nativeListItem)(unsafe.Pointer(mapListHead))
	var names []string
	for it := head.next; it != nil && it != head; it = it.next {
		mp := (*Nox_map_list_item)(unsafe.Pointer(it))
		names = append(names, alloc.GoStringS(mp.Name[:]))
	}
	return names
}

func mapMetadataFlags4CFFA0(record unsafe.Pointer) int32 {
	flags := *(*uint32)(unsafe.Add(record, 1392))
	return int32(Nox_mapToGameFlags(int(int32(flags))))
}

func mapListGameFlags4CFFC0(entry *Nox_map_list_item) int32 {
	return int32(Nox_mapToGameFlags(int(int32(entry.Field_7))))
}

func firstMapListItem() *Nox_map_list_item {
	return (*Nox_map_list_item)(unsafe.Pointer(intrusiveListFirstSafe425890(mapListHead)))
}

func nextMapListItem(entry *Nox_map_list_item) *Nox_map_list_item {
	return (*Nox_map_list_item)(unsafe.Pointer(intrusiveListNextSafe4258A0((*intrusiveListNode425760)(unsafe.Pointer(entry)))))
}

func Nox_common_maplist_add_4D0760(entry *Nox_map_list_item) {
	node := (*intrusiveListNode425760)(unsafe.Pointer(entry))
	name := alloc.GoStringS(entry.Name[:])
	for item := firstMapListItem(); item != nil; item = nextMapListItem(item) {
		if name <= alloc.GoStringS(item.Name[:]) {
			intrusiveListBefore4258E0(&item.list, node)
			return
		}
	}
	intrusiveListBefore4258E0(mapListHead, node)
}
