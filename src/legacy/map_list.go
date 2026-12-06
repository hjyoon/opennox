package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE 004D07F7 initializes the map list sentinel at 00748308.
var mapListHead_748308, _ = alloc.New(intrusiveListNode425760{})

type Nox_map_list_item struct {
	listLink              intrusiveListNode425760 // PE32 +0x00.
	Name                  [12]byte                // PE32 +0x0C. The scanner copies up to eight name bytes.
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
	intrusiveListInit425770(&entry.listLink)
}

// AddLoadedMapToCatalog_4D08DF publishes the fields read from the latest MapInfo.
// GAME.EXE PE32 file offset 0xD08DF.
func AddLoadedMapToCatalog_4D08DF(mapName string) {
	entry, _ := alloc.New(Nox_map_list_item{})
	InitMapListEntry_425770(entry)
	alloc.StrCopyZero(entry.Name[:], mapName)
	entry.Available = 1
	entry.MapModeFlags = memmap.Uint32(0x973F18, MapMetadataModeFlagsOffset_974DF0)
	entry.MaxRecommendedPlayers = memmap.Uint8(0x973F18, MapMetadataMaxPlayersOffset_974DF5)
	entry.MinRecommendedPlayers = memmap.Uint8(0x973F18, MapMetadataMinPlayersOffset_974DF4)
	InsertMapListEntry_4D0760(entry)
}

// FreeMapList_4D0970 unlinks each record before releasing its allocation.
// GAME.EXE PE32 file offset 0xD0970.
func FreeMapList_4D0970() {
	for entry := firstMapListEntry_4D09B0(); entry != nil; {
		nextEntry := nextMapListEntry_4D09C0(entry)
		intrusiveListRemove425920(&entry.listLink)
		alloc.FreePtr(unsafe.Pointer(entry))
		entry = nextEntry
	}
	intrusiveListClear425760(mapListHead_748308)
}

func Nox_common_maplist_free_4D0970() {
	FreeMapList_4D0970()
}

// ConsoleMapNames4D09B0 reads the bounded names from the native list.
func ConsoleMapNames4D09B0() []string {
	var names []string
	for entry := firstMapListEntry_4D09B0(); entry != nil; entry = nextMapListEntry_4D09C0(entry) {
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

// firstMapListEntry_4D09B0 reads the first catalog record.
// GAME.EXE PE32 file offset 0xD09B0.
func firstMapListEntry_4D09B0() *Nox_map_list_item {
	return (*Nox_map_list_item)(unsafe.Pointer(intrusiveListFirstSafe425890(mapListHead_748308)))
}

// nextMapListEntry_4D09C0 stops when the next link is the catalog sentinel.
// GAME.EXE PE32 file offset 0xD09C0.
func nextMapListEntry_4D09C0(entry *Nox_map_list_item) *Nox_map_list_item {
	if entry == nil {
		return nil
	}
	return (*Nox_map_list_item)(unsafe.Pointer(intrusiveListNextSafe4258A0(&entry.listLink)))
}

// InsertMapListEntry_4D0760 keeps the catalog ordered by name bytes. A new
// record precedes an existing record with the same name. PE32 offset 0xD0760.
func InsertMapListEntry_4D0760(entry *Nox_map_list_item) {
	name := alloc.GoStringS(entry.Name[:])
	for existing := firstMapListEntry_4D09B0(); existing != nil; existing = nextMapListEntry_4D09C0(existing) {
		if name <= alloc.GoStringS(existing.Name[:]) {
			intrusiveListBefore4258E0(&existing.listLink, &entry.listLink)
			return
		}
	}
	intrusiveListBefore4258E0(mapListHead_748308, &entry.listLink)
}

func Nox_common_maplist_add_4D0760(entry *Nox_map_list_item) {
	InsertMapListEntry_4D0760(entry)
}
