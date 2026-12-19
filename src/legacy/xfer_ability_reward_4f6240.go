package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

const abilityRewardXferCurrentVersion4F6240 = uint16(61)

// abilityRewardXferDeps4F6240 exposes every observable object, use-data,
// stream, ability-table, mode, and inventory access in GAME.EXE 004F6240.
// Object and use-data identities remain generic so the contract cannot
// inherit PE32 pointer truncation.
type abilityRewardXferDeps4F6240[O, D any] struct {
	mapObjectTransferDeps[O]
	loadUseData  func(O) D
	loadAbility  func(D) uint8
	abilityName  func(uint8) string
	rwByte       func(uint8) uint8
	rwBytes      func([]byte)
	abilityID    func(string) int32
	storeAbility func(D, uint8)
}

// abilityRewardXfer4F6240 transfers and resolves the ability name in both modes.
// It uses the ability data cached before the common object record.
func abilityRewardXfer4F6240[O, D any](
	object O,
	deps abilityRewardXferDeps4F6240[O, D],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	data := deps.loadUseData(object)

	version, ok := deps.transferObject(object, abilityRewardXferCurrentVersion4F6240)
	if !ok {
		return 0
	}

	name := deps.abilityName(deps.loadAbility(data))
	if len(name) >= mapRewardNameCapacity {
		panic("AbilityRewardXfer ability name exceeds the PE32 stack buffer")
	}
	var buf [mapRewardNameCapacity]byte
	copy(buf[:], name)
	size := deps.rwByte(uint8(len(name)))
	if size >= mapRewardNameCapacity {
		return 0
	}
	deps.rwBytes(buf[:int(size)])
	buf[size] = 0
	deps.storeAbility(data, uint8(deps.abilityID(alloc.GoStringS(buf[:size]))))
	return deps.finish(object, version, savedStateFrame)
}
