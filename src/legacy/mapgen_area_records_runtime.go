package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const mapgenAreaRecordBytes = 64

var _ [mapgenAreaRecordBytes]byte = [unsafe.Sizeof(mapGenDecorAreaFlags{})]byte{}
var _ [60]byte = [unsafe.Offsetof(mapGenDecorAreaFlags{}.flags)]byte{}

func mapgenAreaRecords() *mapGenDecorAreaFlags {
	return (*mapGenDecorAreaFlags)(resolveMapgenPointer(uintptr(mapArchive.objectRecordHead)))
}

func mapgenAreaRecordName(record *mapGenDecorAreaFlags) []byte {
	// The archive copies the whole 64-byte name slot. Its last word is
	// also where the generator stores attachment flags.
	return unsafe.Slice((*byte)(unsafe.Pointer(record)), mapgenAreaRecordBytes)
}

func mapgenAreaRecordAt(index int32) *mapGenDecorAreaFlags {
	records := mapgenAreaRecords()
	if records == nil || index < 0 || index > int32(mapArchive.objectRecordCursor) {
		return nil
	}
	return (*mapGenDecorAreaFlags)(unsafe.Add(unsafe.Pointer(records), uintptr(index)*mapgenAreaRecordBytes))
}

func mapgenFindAreaRecord(name string) int32 {
	count, records := int32(mapArchive.objectRecordCursor), mapgenAreaRecords()
	if count <= 0 || records == nil {
		return -1
	}
	entries := unsafe.Slice(records, int(count))
	for i := range entries {
		if alloc.GoStringS(mapgenAreaRecordName(&entries[i])) == name {
			return int32(i)
		}
	}
	return -1
}

func mapgenAreaAttachmentFlags(name string) uint32 {
	pieces := strings.FieldsFunc(name, func(r rune) bool { return r == '-' })
	if len(pieces) < 3 {
		return 0
	}
	var flags uint32
	for i := uintptr(0); i < 32; i++ {
		key := *memmap.PtrUint8(0x587000, 255032+i)
		if key == 0 {
			break
		}
		if strings.IndexByte(pieces[2], key) >= 0 {
			flags |= 1 << i
		}
	}
	return flags
}

func allocateMapgenAreaRecords() uintptr {
	freeMapgenAreaRecords()
	count := int32(mapArchive.archiveRecordCount)
	if count < 0 {
		mapArchive.objectRecordCursor = 0
		return 0
	}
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
	records := unsafe.Slice((*mapGenDecorAreaFlags)(ptr), int(count))
	for i := range records {
		entry := mapgenArchiveRecordAt(uint32(i))
		name := alloc.GoString((*byte)(unsafe.Pointer(entry)))
		record := &records[i]
		if !copyMapgenName(mapgenAreaRecordName(record), name) {
			mapgenReleaseDecorRecord(ptr)
			mapArchive.objectRecordCursor = 0
			return 0
		}
		record.flags |= mapgenAreaAttachmentFlags(name)
	}
	mapArchive.objectRecordHead = uint32(token)
	mapArchive.objectRecordCursor = uint32(count)
	if count == 0 {
		return uintptr(ptr)
	}
	return uintptr(count)
}

type mapGenDecorAreaFlags struct {
	_     [60]byte
	flags uint32
}

func mapgenReleaseProcessRecords(slot *uint32, release func(uint32)) {
	release(*slot)
	*slot = 0
}

func freeMapgenAreaRecords() {
	slot := &mapArchive.objectRecordHead
	mapgenReleaseProcessRecords(slot, func(token uint32) {
		records := resolveMapgenPointer(uintptr(token))
		forgetMapgenPointer(records)
		game4SupportReleaseMemory(records)
	})
}
