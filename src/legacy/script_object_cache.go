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

// ScriptObjectCache keeps the original 16-entry LRU for one script world.
// Its zero value represents GAME.EXE's initial needs-init DWORD at 005C0DEC.
type ScriptObjectCache struct {
	entries         *[scriptObjectCacheCapacity]scriptObjectCacheEntry // GAME.EXE 0081B058 holds 16 PE32 entries.
	retainedObjects [scriptObjectCacheCapacity]*server.Object          // Go-owned references for the corresponding slots.
	freeEntries     scriptObjectCacheList                              // GAME.EXE 0081B050 holds the free head and tail.
	recentEntries   scriptObjectCacheList                              // GAME.EXE 0081B118 holds the used head and tail.
	releaseEntries  func()
}

var unboundScriptObjectCache ScriptObjectCache

func scriptObjectCacheForActiveServer() *ScriptObjectCache {
	if GetServer != nil {
		if owner, ok := GetServer().(interface{ ScriptObjectCache() *ScriptObjectCache }); ok {
			return owner.ScriptObjectCache()
		}
	}
	return &unboundScriptObjectCache
}

func (cache *ScriptObjectCache) Find_511C50(scriptID int32) *server.Object {
	if entry := cache.findScriptObjectCacheEntry_511C50(scriptID, false); entry != nil {
		return *cache.retainedScriptObjectSlot(entry)
	}
	return nil
}

func (cache *ScriptObjectCache) Remember_511D70(foundObject *server.Object) {
	cache.rememberScriptObject_511D70(foundObject, nil)
}

func (cache *ScriptObjectCache) Forget_511DE0(departingObject *server.Object) {
	cache.forgetCachedScriptObject_511DE0(departingObject)
}

func (cache *ScriptObjectCache) Clear_511E20() {
	cache.clearScriptObjectCache_511E20()
}

// Release frees the native entries when their world closes.
func (cache *ScriptObjectCache) Release() {
	if cache.releaseEntries != nil {
		cache.releaseEntries()
		*cache = ScriptObjectCache{}
	}
}

// retainedScriptObjectSlot keeps Go object references visible to the collector
// while the corresponding ABI entries live in foreign memory.
func (cache *ScriptObjectCache) retainedScriptObjectSlot(entry *scriptObjectCacheEntry) **server.Object {
	entryBase := uintptr(unsafe.Pointer(cache.entries))
	slotIndex := (uintptr(unsafe.Pointer(entry)) - entryBase) / unsafe.Sizeof(*entry)
	return &cache.retainedObjects[slotIndex]
}

// initializeScriptObjectCache_511D20 restores the original descending free list.
func (cache *ScriptObjectCache) initializeScriptObjectCache_511D20() {
	// Keep returned entry addresses stable until the world closes.
	cache.entries, cache.releaseEntries = alloc.New([scriptObjectCacheCapacity]scriptObjectCacheEntry{})
	for slotIndex := range cache.entries {
		cache.freeEntries.prepend_511CB0(&cache.entries[slotIndex])
	}
}

// popFreeScriptObjectEntry_511DC0 advances only the free list head.
func (cache *ScriptObjectCache) popFreeScriptObjectEntry_511DC0() *scriptObjectCacheEntry {
	entry := cache.freeEntries.head
	if entry != nil {
		cache.freeEntries.head = entry.nextEntry
	}
	return entry
}

// findScriptObjectCacheEntry_511C50 promotes a live matching entry to the head.
func (cache *ScriptObjectCache) findScriptObjectCacheEntry_511C50(scriptID int32, requireNativePointer bool) *scriptObjectCacheEntry {
	if cache.entries == nil {
		cache.initializeScriptObjectCache_511D20()
	}
	for entry := cache.recentEntries.head; entry != nil; entry = entry.nextEntry {
		if requireNativePointer && entry.nativeObject == nil {
			continue
		}
		cachedObject := *cache.retainedScriptObjectSlot(entry)
		if cachedObject != nil && !cachedObject.Flags().Has(object.FlagDestroyed) && cachedObject.ScriptIDVal == scriptID {
			cache.recentEntries.detach_511CE0(entry)
			cache.recentEntries.prepend_511CB0(entry)
			return entry
		}
	}
	return nil
}

// rememberScriptObject_511D70 reuses a free entry or evicts the least recent entry.
func (cache *ScriptObjectCache) rememberScriptObject_511D70(foundObject *server.Object, nativeObject unsafe.Pointer) *scriptObjectCacheEntry {
	if foundObject == nil {
		return nil
	}
	if cache.entries == nil {
		cache.initializeScriptObjectCache_511D20()
	}
	entry := cache.popFreeScriptObjectEntry_511DC0()
	if entry == nil {
		entry = cache.recentEntries.tail
		cache.recentEntries.detach_511CE0(entry)
	}
	// Go callers can own objects on the Go heap. The pointer exported to C
	// belongs to the native ABI, while the Go slot retains the object lifetime.
	*cache.retainedScriptObjectSlot(entry) = foundObject
	storeForeignPointer(unsafe.Pointer(&entry.nativeObject), nativeObject)
	cache.recentEntries.prepend_511CB0(entry)
	return entry
}

// forgetCachedScriptObject_511DE0 returns the first matching entry to the free list.
func (cache *ScriptObjectCache) forgetCachedScriptObject_511DE0(departingObject *server.Object) uintptr {
	if cache.entries == nil {
		return 1
	}
	if cache.recentEntries.head == nil {
		return 0
	}
	for entry := cache.recentEntries.head; entry != nil; entry = entry.nextEntry {
		if slot := cache.retainedScriptObjectSlot(entry); *slot == departingObject {
			cache.recentEntries.detach_511CE0(entry)
			*slot = nil
			cache.freeEntries.prepend_511CB0(entry)
			return uintptr(unsafe.Pointer(entry))
		}
	}
	return uintptr(unsafe.Pointer(departingObject))
}

// clearScriptObjectCache_511E20 returns each active entry to the free list.
func (cache *ScriptObjectCache) clearScriptObjectCache_511E20() uintptr {
	if cache.entries == nil {
		return 1
	}
	var lastReleasedEntry *scriptObjectCacheEntry
	for entry := cache.recentEntries.head; entry != nil; entry = cache.recentEntries.head {
		cache.recentEntries.detach_511CE0(entry)
		*cache.retainedScriptObjectSlot(entry) = nil
		cache.freeEntries.prepend_511CB0(entry)
		lastReleasedEntry = entry
	}
	return uintptr(unsafe.Pointer(lastReleasedEntry))
}
