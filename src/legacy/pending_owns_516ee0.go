package legacy

import (
	"sync"

	"github.com/opennox/opennox/v1/server"
)

type pendingMapOwnershipRecord struct {
	ownerScriptID int32 // PE32 +0x00. GAME.EXE 00516FAA.
	ownedScriptID int32 // PE32 +0x04. GAME.EXE 00516FAC.
}

// GAME.EXE 00516EE0 (PE32 file offset 0x116EE0) creates a fixed 512-entry
// allocator for 12-byte records, whose link occupies PE32 +0x08.
const pendingMapOwnershipCapacity_516EE0 = 512

type pendingMapOwnershipQueue struct {
	sync.Mutex
	active  bool                        // Tracks the allocator at GAME.EXE 0081B178.
	entries []pendingMapOwnershipRecord // Tracks the list head at GAME.EXE 0081B17C.
}

func (queue *pendingMapOwnershipQueue) initialize_516EE0() bool {
	queue.Lock()
	defer queue.Unlock()
	queue.entries = nil
	queue.active = true
	return true
}

// GAME.EXE PE32 file offset 0x116F10.
func (queue *pendingMapOwnershipQueue) release_516F10() int32 {
	queue.Lock()
	defer queue.Unlock()
	queue.entries = nil
	queue.active = false
	return 0
}

// GAME.EXE PE32 file offset 0x116F30.
func (queue *pendingMapOwnershipQueue) clear_516F30() {
	queue.Lock()
	defer queue.Unlock()
	queue.entries = nil
}

// GAME.EXE PE32 file offset 0x116F90. The allocator lookup at 00516F96
// returns null when all 512 entries are in use.
func (queue *pendingMapOwnershipQueue) enqueue_516F90(ownerScriptID, ownedScriptID int32) bool {
	queue.Lock()
	defer queue.Unlock()
	if !queue.active || len(queue.entries) >= pendingMapOwnershipCapacity_516EE0 {
		return false
	}
	queue.entries = append(queue.entries, pendingMapOwnershipRecord{
		ownerScriptID: ownerScriptID,
		ownedScriptID: ownedScriptID,
	})
	return true
}

func (queue *pendingMapOwnershipQueue) drain() []pendingMapOwnershipRecord {
	queue.Lock()
	defer queue.Unlock()
	entries := queue.entries
	queue.entries = nil
	return entries
}

// resolvePendingMapOwnership_516FC0 links valid pairs in reverse insertion
// order. GAME.EXE PE32 file offset 0x116FC0.
func resolvePendingMapOwnership_516FC0(entries []pendingMapOwnershipRecord, objectByScriptID func(int32) *server.Object, setOwner func(*server.Object, *server.Object)) {
	for index := len(entries) - 1; index >= 0; index-- {
		record := entries[index]
		owner := objectByScriptID(record.ownerScriptID)
		owned := objectByScriptID(record.ownedScriptID)
		if owner != nil && owned != nil {
			setOwner(owner, owned)
		}
	}
}

var pendingMapOwnership_81B17C pendingMapOwnershipQueue

func restoreMapObjectOwnership_516FC0() {
	server := GetServer().S()
	resolvePendingMapOwnership_516FC0(pendingMapOwnership_81B17C.drain(), server.ObjectByScriptID4ECF10, server.ObjSetOwner)
}
