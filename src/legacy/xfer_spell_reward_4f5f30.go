package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

const (
	mapRewardNameCapacity               = 128
	spellRewardXferCurrentVersion4F5F30 = uint16(60)
	spellRewardXferOldIDLimit4F5F30     = uint8(0x89)
)

// spellRewardXferDeps4F5F30 exposes every observable object, use-data,
// stream, mode, spell-table, and inventory access in GAME.EXE 004F5F30.
// Object and use-data identities remain generic so the contract cannot
// inherit PE32 pointer truncation.
type spellRewardXferDeps4F5F30[O, D any] struct {
	mapObjectTransferDeps[O]
	loadUseData func(O) D
	rwByte      func(uint8) uint8
	rwBytes     func([]byte)
	loadSpell   func(D) uint8
	storeSpell  func(D, uint8)
	spellName   func(uint8) string
	spellID     func(string) uint8
}

// spellRewardXferReadName4F5F30 reproduces the exact one-byte length gate.
// The original passes the bytes up to the first NUL to the spell name table.
// It calls the byte transfer and lookup even for an empty name.
func spellRewardXferReadName4F5F30[O, D any](
	deps spellRewardXferDeps4F5F30[O, D],
) (uint8, bool) {
	size := deps.rwByte(0)
	if size >= mapRewardNameCapacity {
		return 0, false
	}
	buf := make([]byte, int(size))
	deps.rwBytes(buf)
	return deps.spellID(alloc.GoStringS(buf)), true
}

// spellRewardXferWriteName4F5F30 models the original 128-byte stack buffer.
// Registered spell names always fit. A longer runtime name crossed an
// undefined strcpy boundary in PE32, so the native contract faults instead
// of inventing a successful wire encoding or a rollback result.
func spellRewardXferWriteName4F5F30[O, D any](
	data D,
	deps spellRewardXferDeps4F5F30[O, D],
) {
	name := deps.spellName(deps.loadSpell(data))
	if len(name) >= mapRewardNameCapacity {
		panic("SpellRewardXfer spell name exceeds the PE32 stack buffer")
	}
	var buf [mapRewardNameCapacity]byte
	copy(buf[:], name)
	size := deps.rwByte(uint8(len(name)))
	deps.rwBytes(buf[:int(size)])
}

// spellRewardXfer4F5F30 reads numeric IDs before version 31, three names through
// version 40, and one name from version 41 onward. Cache use data before the
// base record and wait for all three names before updating a version 31–40 spell.
func spellRewardXfer4F5F30[O, D any](
	object O,
	deps spellRewardXferDeps4F5F30[O, D],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	data := deps.loadUseData(object)

	versionWord, ok := deps.transferObject(object, spellRewardXferCurrentVersion4F5F30)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	if deps.readMode() != 1 {
		spellRewardXferWriteName4F5F30(data, deps)
	} else if version < 31 {
		deps.rwByte(0) // First historical spell byte was intentionally ignored.
		second := deps.rwByte(0)
		third := deps.rwByte(0)
		if second >= spellRewardXferOldIDLimit4F5F30 {
			second = 0
		}
		if third >= spellRewardXferOldIDLimit4F5F30 {
			third = 0
		}
		deps.storeSpell(data, second)
		if third != 0 {
			deps.storeSpell(data, third)
		}
		if versionWord == 10 {
			deps.rwByte(0)
		}
	} else if version < 41 {
		if _, ok := spellRewardXferReadName4F5F30(deps); !ok {
			return 0
		}
		second, ok := spellRewardXferReadName4F5F30(deps)
		if !ok {
			return 0
		}
		third, ok := spellRewardXferReadName4F5F30(deps)
		if !ok {
			return 0
		}
		deps.storeSpell(data, second)
		if third != 0 {
			deps.storeSpell(data, third)
		}
	} else {
		value, ok := spellRewardXferReadName4F5F30(deps)
		if !ok {
			return 0
		}
		deps.storeSpell(data, value)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
