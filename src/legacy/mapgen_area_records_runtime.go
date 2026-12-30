package legacy

import (
	"encoding/binary"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenAreaRecordBytes          = 64
	mapgenAreaFlagsOffset_526A54   = 0x3c
	mapgenAttachmentMarkers_5C5438 = 0x5C5438 - 0x587000
)

type mapgenAttachmentFlags uint32

const (
	mapgenAttachNorth mapgenAttachmentFlags = 1 << iota
	mapgenAttachSouth
	mapgenAttachEast
	mapgenAttachWest
	mapgenAttachCenter
)

// The full name slot includes the DWORD at +0x3c. GAME.EXE 00526A54
// ORs the parsed flags into that word after copying the NUL-terminated name.
type mapgenDecorAreaRecord [mapgenAreaRecordBytes]byte

func (r *mapgenDecorAreaRecord) attachmentFlags() mapgenAttachmentFlags {
	return mapgenAttachmentFlags(binary.LittleEndian.Uint32(r[mapgenAreaFlagsOffset_526A54:]))
}

func (r *mapgenDecorAreaRecord) addAttachmentFlags(flags mapgenAttachmentFlags) {
	binary.LittleEndian.PutUint32(r[mapgenAreaFlagsOffset_526A54:], uint32(r.attachmentFlags()|flags))
}

func mapgenAreaRecords() *mapgenDecorAreaRecord {
	return (*mapgenDecorAreaRecord)(resolveMapgenPointer(uintptr(mapArchive.objectRecordHead)))
}

func mapgenAreaRecordAt_526AA0(index int32) *mapgenDecorAreaRecord {
	records := mapgenAreaRecords()
	if records == nil || index < 0 || index > int32(mapArchive.objectRecordCursor) {
		return nil
	}
	return (*mapgenDecorAreaRecord)(unsafe.Add(unsafe.Pointer(records), uintptr(index)*mapgenAreaRecordBytes))
}

func mapgenFindAreaRecord(name string) int32 {
	count, records := int32(mapArchive.objectRecordCursor), mapgenAreaRecords()
	if count <= 0 || records == nil {
		return -1
	}
	entries := unsafe.Slice(records, int(count))
	for i := range entries {
		if alloc.GoStringS(entries[i][:]) == name {
			return int32(i)
		}
	}
	return -1
}

func mapgenAreaRecordAtInWorld(index int32, world *server.Server) *mapgenDecorAreaRecord {
	if world == nil {
		return mapgenAreaRecordAt_526AA0(index)
	}
	records := world.MapgenWorkspace.DecorRecords
	if index < 0 || int(index) >= len(records) {
		return nil
	}
	return (*mapgenDecorAreaRecord)(&records[index])
}

func mapgenFindAreaRecordInWorld(name string, world *server.Server) int32 {
	if world == nil {
		return mapgenFindAreaRecord(name)
	}
	for i := range world.MapgenWorkspace.DecorRecords {
		if alloc.GoStringS(world.MapgenWorkspace.DecorRecords[i][:]) == name {
			return int32(i)
		}
	}
	return -1
}

func mapgenAreaAttachmentFlags(name string) mapgenAttachmentFlags {
	pieces := strings.FieldsFunc(name, func(r rune) bool { return r == '-' })
	if len(pieces) < 3 {
		return 0
	}
	var flags mapgenAttachmentFlags
	for i := uintptr(0); i < 32; i++ {
		key := memmap.Uint8(0x587000, mapgenAttachmentMarkers_5C5438+i)
		if key == 0 {
			break
		}
		if strings.IndexByte(pieces[2], key) >= 0 {
			flags |= 1 << i
		}
	}
	return flags
}

func allocateMapgenAreaRecords_526950() uintptr {
	freeMapgenAreaRecords_526A90()
	count := int32(mapArchive.archiveRecordCount)
	if count < 0 {
		mapArchive.objectRecordCursor = 0
		return 0
	}
	// GAME.EXE 0052695F stores the count before calling calloc.
	mapArchive.objectRecordCursor = uint32(count)
	ptr := allocateMapgenMemory(uintptr(count), mapgenAreaRecordBytes)
	if ptr == nil {
		mapArchive.objectRecordCursor = 0
		return 0
	}
	token := registerMapgenPointer(ptr)
	if token == 0 {
		game4SupportReleaseMemory(ptr)
		mapArchive.objectRecordCursor = 0
		return 0
	}
	records := unsafe.Slice((*mapgenDecorAreaRecord)(ptr), int(count))
	for i := range records {
		entry := mapgenArchiveRecordAt(uint32(i))
		name := alloc.GoStringS(entry.name[:])
		record := &records[i]
		if !writeMapgenDecorAreaRecord(record, name) {
			mapgenReleaseDecorRecord(ptr)
			mapArchive.objectRecordCursor = 0
			return 0
		}
	}
	mapArchive.objectRecordHead = uint32(token)
	if count == 0 {
		return uintptr(ptr)
	}
	return uintptr(count)
}

func writeMapgenDecorAreaRecord(record *mapgenDecorAreaRecord, name string) bool {
	if !copyMapgenName(record[:], name) {
		return false
	}
	record.addAttachmentFlags(mapgenAreaAttachmentFlags(name))
	return true
}

func allocateMapgenAreaRecordsInWorld(world *server.Server) {
	if world == nil {
		allocateMapgenAreaRecords_526950()
		return
	}
	workspace := &world.MapgenWorkspace
	workspace.DecorRecords = nil
	records := make([][mapgenAreaRecordBytes]byte, len(workspace.Archive))
	for i, entry := range workspace.Archive {
		if !writeMapgenDecorAreaRecord((*mapgenDecorAreaRecord)(&records[i]), entry.Name) {
			return
		}
	}
	workspace.DecorRecords = records
}

func mapgenReleaseProcessRecords(slot *uint32, release func(uint32)) {
	release(*slot)
	*slot = 0
}

func freeMapgenAreaRecords_526A90() {
	slot := &mapArchive.objectRecordHead
	mapgenReleaseProcessRecords(slot, func(token uint32) {
		mapgenReleaseDecorRecord(resolveMapgenPointer(uintptr(token)))
	})
}

func freeMapgenAreaRecordsInWorld(world *server.Server) {
	if world == nil {
		freeMapgenAreaRecords_526A90()
		return
	}
	world.MapgenWorkspace.DecorRecords = nil
}
