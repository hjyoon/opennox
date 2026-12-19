package legacy

import "bytes"

const (
	rewardMarkerXferCurrentVersion4F74D0 = uint16(63)
	rewardMarkerXferSpellCount4F74D0     = 137
	rewardMarkerXferAbilityCount4F74D0   = 6
	rewardMarkerXferGuideCount4F74D0     = 41
)

type rewardMarkerXferHeader4F74D0 uint8

const (
	rewardMarkerXferCategoryMask4F74D0 rewardMarkerXferHeader4F74D0 = iota
	rewardMarkerXferRewardFlagWord4F74D0
)

type rewardMarkerXferList4F74D0 uint8

const (
	rewardMarkerXferSpells4F74D0 rewardMarkerXferList4F74D0 = iota
	rewardMarkerXferAbilities4F74D0
	rewardMarkerXferGuides4F74D0
)

type rewardMarkerXferField4F74D0 uint8

const (
	// GAME.EXE transfers these records in wire order 196, 192, 200,
	// 204, 208, followed by the version-gated 212 and low byte of 216.
	rewardMarkerXferReservedMapWordC4_4F74D0 rewardMarkerXferField4F74D0 = iota
	rewardMarkerXferReservedMapWordC0_4F74D0
	rewardMarkerXferReservedMapWordC8_4F74D0
	rewardMarkerXferReservedMapWordCC_4F74D0
	rewardMarkerXferReservedMapWordD0_4F74D0
	rewardMarkerXferChanceMode_4F74D0
	rewardMarkerXferPlacementFlagsByte_4F74D0
)

func rewardMarkerXferListSize4F74D0(list rewardMarkerXferList4F74D0) int {
	switch list {
	case rewardMarkerXferSpells4F74D0:
		return rewardMarkerXferSpellCount4F74D0
	case rewardMarkerXferAbilities4F74D0:
		return rewardMarkerXferAbilityCount4F74D0
	case rewardMarkerXferGuides4F74D0:
		return rewardMarkerXferGuideCount4F74D0
	default:
		panic("invalid RewardMarkerXfer list")
	}
}

// rewardMarkerXferDeps4F74D0 exposes every observable object, InitData,
// stream, name-table, mode, and inventory access in GAME.EXE 004F74D0.
// Object and InitData identities stay generic so the semantic contract cannot
// inherit PE32 pointer truncation.
type rewardMarkerXferDeps4F74D0[O, D any] struct {
	mapObjectTransferDeps[O]
	loadInitData func(O) D

	rwHeader func(D, rewardMarkerXferHeader4F74D0)

	loadListValue  func(D, rewardMarkerXferList4F74D0, int) uint8
	storeListValue func(D, rewardMarkerXferList4F74D0, int, uint8)
	rwCount        func(uint16) uint16
	rwNameLength   func(uint8) uint8
	rwNameBytes    func([]byte)
	resolveName    func(rewardMarkerXferList4F74D0, []byte) int
	loadName       func(rewardMarkerXferList4F74D0, int) []byte

	rwField func(D, rewardMarkerXferField4F74D0)
}

func rewardMarkerXferNames4F74D0[O, D any](
	data D,
	list rewardMarkerXferList4F74D0,
	deps rewardMarkerXferDeps4F74D0[O, D],
) bool {
	size := rewardMarkerXferListSize4F74D0(list)
	var exactOneCount uint16
	for index := 0; index < size; index++ {
		if deps.loadListValue(data, list, index) == 1 {
			exactOneCount++
		}
	}
	count := deps.rwCount(exactOneCount)

	// Each list queries the stream mode independently. Any nonzero value is
	// the read branch here; the suffix inventory check is deliberately stricter.
	if deps.readMode() != 0 {
		for index := uint16(0); index < count; index++ {
			length := deps.rwNameLength(0)
			var name [256]byte
			deps.rwNameBytes(name[:length])
			cname := name[:length]
			if end := bytes.IndexByte(cname, 0); end >= 0 {
				cname = cname[:end]
			}
			id := deps.resolveName(list, cname)
			if id == 0 {
				return false
			}
			// GAME.EXE does not clear the list and does not validate the
			// resolved ID against the nominal list extent.
			deps.storeListValue(data, list, id, 1)
		}
		return true
	}

	for index := 0; index < size; index++ {
		if deps.loadListValue(data, list, index) == 0 {
			continue
		}
		// The name getter is called twice. Only the low byte of the first
		// name's length is serialized; the second pointer supplies bytes.
		firstName := deps.loadName(list, index)
		length := deps.rwNameLength(uint8(len(firstName)))
		secondName := deps.loadName(list, index)
		deps.rwNameBytes(secondName[:length])
	}
	return true
}

// rewardMarkerXfer4F74D0 transfers marker flags followed by the spell, ability,
// and field guide lists.
func rewardMarkerXfer4F74D0[O, D any](
	object O,
	deps rewardMarkerXferDeps4F74D0[O, D],
) int32 {
	data := deps.loadInitData(object)
	savedStateFrame := deps.loadStateFrame(object)

	versionWord, ok := deps.transferObjectFromVersion(object, 1, rewardMarkerXferCurrentVersion4F74D0)
	if !ok {
		return 0
	}
	version := int16(versionWord)

	deps.rwHeader(data, rewardMarkerXferCategoryMask4F74D0)
	deps.rwHeader(data, rewardMarkerXferRewardFlagWord4F74D0)
	for _, list := range [...]rewardMarkerXferList4F74D0{
		rewardMarkerXferSpells4F74D0,
		rewardMarkerXferAbilities4F74D0,
		rewardMarkerXferGuides4F74D0,
	} {
		if !rewardMarkerXferNames4F74D0(data, list, deps) {
			return 0
		}
	}

	for _, field := range [...]rewardMarkerXferField4F74D0{
		rewardMarkerXferReservedMapWordC4_4F74D0,
		rewardMarkerXferReservedMapWordC0_4F74D0,
		rewardMarkerXferReservedMapWordC8_4F74D0,
		rewardMarkerXferReservedMapWordCC_4F74D0,
		rewardMarkerXferReservedMapWordD0_4F74D0,
	} {
		deps.rwField(data, field)
	}
	if version >= 62 {
		deps.rwField(data, rewardMarkerXferChanceMode_4F74D0)
	}
	if version >= 63 {
		deps.rwField(data, rewardMarkerXferPlacementFlagsByte_4F74D0)
	}

	return deps.finish(object, versionWord, savedStateFrame)
}
