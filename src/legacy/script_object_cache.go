package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const scriptObjectCacheCapacity = 16

type scriptObjectCacheEntry struct {
	nativeObject  unsafe.Pointer          // PE32 +0x00. Object pointer written at 00511DAB.
	previousEntry *scriptObjectCacheEntry // PE32 +0x04. Previous entry linked at 00511CCA.
	nextEntry     *scriptObjectCacheEntry // PE32 +0x08. Next entry linked at 00511CC1.
}

type scriptObjectCacheList struct {
	head *scriptObjectCacheEntry // PE32 +0x00. Most recently used entry on the active list.
	tail *scriptObjectCacheEntry // PE32 +0x04. Eviction candidate on the active list.
}

// prepend_511CB0 links an entry at the front of the supplied list.
func (list *scriptObjectCacheList) prepend_511CB0(entry *scriptObjectCacheEntry) {
	entry.previousEntry, entry.nextEntry = nil, list.head
	if list.head != nil {
		list.head.previousEntry = entry
	} else {
		list.tail = entry
	}
	list.head = entry
}

// detach_511CE0 relinks the list around the entry while retaining its words.
func (list *scriptObjectCacheList) detach_511CE0(entry *scriptObjectCacheEntry) {
	if entry.nextEntry != nil {
		entry.nextEntry.previousEntry = entry.previousEntry
	} else {
		list.tail = entry.previousEntry
	}
	if entry.previousEntry != nil {
		entry.previousEntry.nextEntry = entry.nextEntry
	} else {
		list.head = entry.nextEntry
	}
}

var scriptObjectCache struct {
	entries         *[scriptObjectCacheCapacity]scriptObjectCacheEntry // GAME.EXE 0081B058 holds 16 PE32 entries.
	retainedObjects [scriptObjectCacheCapacity]*server.Object          // Go-owned references for the corresponding slots.
	freeEntries     scriptObjectCacheList                              // GAME.EXE 0081B050 holds the free head and tail.
	recentEntries   scriptObjectCacheList                              // GAME.EXE 0081B118 holds the used head and tail.
}

// retainedScriptObjectSlot keeps Go object references visible to the collector
// while the corresponding ABI entries live in foreign memory.
func retainedScriptObjectSlot(entry *scriptObjectCacheEntry) **server.Object {
	entryBase := uintptr(unsafe.Pointer(scriptObjectCache.entries))
	slotIndex := (uintptr(unsafe.Pointer(entry)) - entryBase) / unsafe.Sizeof(*entry)
	return &scriptObjectCache.retainedObjects[slotIndex]
}

// initializeScriptObjectCache_511D20 restores the original descending free list.
func initializeScriptObjectCache_511D20() {
	if scriptObjectCache.entries == nil {
		// Returned entry addresses remain valid for the lifetime of the legacy runtime.
		scriptObjectCache.entries, _ = alloc.New([scriptObjectCacheCapacity]scriptObjectCacheEntry{})
	}
	clear(scriptObjectCache.retainedObjects[:])
	scriptObjectCache.freeEntries = scriptObjectCacheList{}
	scriptObjectCache.recentEntries = scriptObjectCacheList{}
	for slotIndex := range scriptObjectCache.entries {
		scriptObjectCache.freeEntries.prepend_511CB0(&scriptObjectCache.entries[slotIndex])
	}
	legacyWords.scriptObjectCacheNeedsInit_5C0DEC = 0
}

// popFreeScriptObjectEntry_511DC0 advances only the free list head.
func popFreeScriptObjectEntry_511DC0() *scriptObjectCacheEntry {
	entry := scriptObjectCache.freeEntries.head
	if entry != nil {
		scriptObjectCache.freeEntries.head = entry.nextEntry
	}
	return entry
}

// findScriptObjectCacheEntry_511C50 promotes a live matching entry to the head.
func findScriptObjectCacheEntry_511C50(scriptID int32, requireNativePointer bool) *scriptObjectCacheEntry {
	if legacyWords.scriptObjectCacheNeedsInit_5C0DEC != 0 {
		initializeScriptObjectCache_511D20()
	}
	for entry := scriptObjectCache.recentEntries.head; entry != nil; entry = entry.nextEntry {
		if requireNativePointer && entry.nativeObject == nil {
			continue
		}
		cachedObject := *retainedScriptObjectSlot(entry)
		if cachedObject != nil && !cachedObject.Flags().Has(object.FlagDestroyed) && cachedObject.ScriptIDVal == scriptID {
			scriptObjectCache.recentEntries.detach_511CE0(entry)
			scriptObjectCache.recentEntries.prepend_511CB0(entry)
			return entry
		}
	}
	return nil
}

// rememberScriptObject_511D70 reuses a free entry or evicts the least recent entry.
func rememberScriptObject_511D70(foundObject *server.Object, nativeObject unsafe.Pointer) *scriptObjectCacheEntry {
	if foundObject == nil {
		return nil
	}
	if legacyWords.scriptObjectCacheNeedsInit_5C0DEC != 0 || scriptObjectCache.entries == nil {
		initializeScriptObjectCache_511D20()
	}
	entry := popFreeScriptObjectEntry_511DC0()
	if entry == nil {
		entry = scriptObjectCache.recentEntries.tail
		scriptObjectCache.recentEntries.detach_511CE0(entry)
	}
	// Go callers can own objects on the Go heap. The pointer exported to C
	// belongs to the native ABI, while the Go slot retains the object lifetime.
	*retainedScriptObjectSlot(entry) = foundObject
	storeForeignPointer(unsafe.Pointer(&entry.nativeObject), nativeObject)
	scriptObjectCache.recentEntries.prepend_511CB0(entry)
	return entry
}

// forgetCachedScriptObject_511DE0 returns the first matching entry to the free list.
func forgetCachedScriptObject_511DE0(departingObject *server.Object) uintptr {
	if flag := legacyWords.scriptObjectCacheNeedsInit_5C0DEC; flag != 0 {
		return uintptr(flag)
	}
	if scriptObjectCache.recentEntries.head == nil {
		return 0
	}
	for entry := scriptObjectCache.recentEntries.head; entry != nil; entry = entry.nextEntry {
		if slot := retainedScriptObjectSlot(entry); *slot == departingObject {
			scriptObjectCache.recentEntries.detach_511CE0(entry)
			*slot = nil
			scriptObjectCache.freeEntries.prepend_511CB0(entry)
			return uintptr(unsafe.Pointer(entry))
		}
	}
	return uintptr(unsafe.Pointer(departingObject))
}

// clearScriptObjectCache_511E20 returns each active entry to the free list.
func clearScriptObjectCache_511E20() uintptr {
	if flag := legacyWords.scriptObjectCacheNeedsInit_5C0DEC; flag != 0 {
		return uintptr(flag)
	}
	var lastReleasedEntry *scriptObjectCacheEntry
	for entry := scriptObjectCache.recentEntries.head; entry != nil; entry = scriptObjectCache.recentEntries.head {
		scriptObjectCache.recentEntries.detach_511CE0(entry)
		*retainedScriptObjectSlot(entry) = nil
		scriptObjectCache.freeEntries.prepend_511CB0(entry)
		lastReleasedEntry = entry
	}
	return uintptr(unsafe.Pointer(lastReleasedEntry))
}
