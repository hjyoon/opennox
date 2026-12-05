package server

// RespawnRemoveHooks4EC6A0 separates the pointer-width-independent GAME.EXE
// contract from the legacy allocator, record, and list storage.
type RespawnRemoveHooks4EC6A0[O comparable, R comparable, A any] struct {
	LoadHead      func() R
	LoadObject    func(R) O
	LoadNext      func(R) R
	LoadPrev      func(R) R
	StoreHead     func(R)
	StoreNext     func(R, R)
	StorePrev     func(R, R)
	LoadAllocator func() A
	FreeFirst     func(A, R)
}

// RespawnRemove4EC6A0 preserves GAME.EXE 004EC6A0 (PE32 offset 0xEC6A0).
// The head object's identity is read before the head is checked for zero.
func RespawnRemove4EC6A0[O comparable, R comparable, A any](worldObject O, hooks RespawnRemoveHooks4EC6A0[O, R, A]) {
	var emptyRecord R
	headRecord := hooks.LoadHead()
	if hooks.LoadObject(headRecord) == worldObject {
		replacementHead := hooks.LoadNext(headRecord)
		hooks.StoreHead(replacementHead)
		nextRecordAfterPublish := hooks.LoadNext(headRecord)
		if nextRecordAfterPublish != emptyRecord {
			hooks.StorePrev(nextRecordAfterPublish, emptyRecord)
		}
		allocator := hooks.LoadAllocator()
		hooks.FreeFirst(allocator, headRecord)
		return
	}
	if headRecord == emptyRecord {
		return
	}

	record := headRecord
	for {
		if hooks.LoadObject(record) == worldObject {
			break
		}
		record = hooks.LoadNext(record)
		if record == emptyRecord {
			return
		}
	}

	previousRecord := hooks.LoadPrev(record)
	if previousRecord != emptyRecord {
		nextRecord := hooks.LoadNext(record)
		hooks.StoreNext(previousRecord, nextRecord)
	}
	nextRecordAfterUnlink := hooks.LoadNext(record)
	if nextRecordAfterUnlink != emptyRecord {
		previousRecordAfterUnlink := hooks.LoadPrev(record)
		hooks.StorePrev(nextRecordAfterUnlink, previousRecordAfterUnlink)
	}
	allocator := hooks.LoadAllocator()
	hooks.FreeFirst(allocator, record)
}
