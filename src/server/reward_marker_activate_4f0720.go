package server

const (
	rewardMarkerPlusTypeName4F0720 = "RewardMarkerPlus"
	rewardMarkerFixedPlacement     = uint8(0x01) // GAME.EXE 004F22C7.
	rewardMarkerPlacementSelected  = uint8(0x80) // Set at 004F2363 and tested at 004F2056.
)

// RewardMarkerInitData is the 220-byte PE32 record registered by RewardMarkerInit.
// 004F74D0 round-trips the reserved map fields with the rest of the reward record.
type RewardMarkerInitData struct {
	CategoryMask        uint32     // PE32 +0x00. 004F07F7 reads the allowed categories.
	RewardFlags         uint8      // PE32 +0x04. Explicit reward list flags.
	ReservedRewardFlags [3]byte    // PE32 +0x05. 004F7544 transfers all four bytes starting at RewardFlags.
	Spells              [137]uint8 // PE32 +0x08. 004F09F0 reads explicit spell selections.
	Abilities           [6]uint8   // PE32 +0x91. 004F0C70 reads explicit ability selections.
	Guides              [41]uint8  // PE32 +0x97. 004F0D20 reads explicit field guide selections.
	ReservedMapWordC0   uint32     // PE32 +0xC0. Transferred at 004F781C.
	ReservedMapWordC4   uint32     // PE32 +0xC4. Transferred at 004F780E.
	ReservedMapWordC8   uint32     // PE32 +0xC8. Transferred at 004F782A.
	ReservedMapWordCC   uint32     // PE32 +0xCC. Transferred at 004F7838.
	ReservedMapWordD0   uint32     // PE32 +0xD0. Transferred at 004F7846.
	ChanceMode          uint32     // PE32 +0xD4. 004F0758 selects the chance threshold.
	PlacementFlags      uint32     // PE32 +0xD8. 004F7877 transfers the low byte with the placement bits.
}

type rewardMarkerCategory4F0720 struct {
	Weight        uint8
	FollowingWord uint32
}

// rewardMarkerCategories4F0720 follows the weight addresses read at 004F0810
// and 004F0858, starting at 005B98C4. Each weight follows its category mask in
// the original table at 005B98C0. The snapshot retains the word after each
// weight, including the first word of the next table at 005B9900.
var rewardMarkerCategories4F0720 = [...]rewardMarkerCategory4F0720{
	{Weight: 16, FollowingWord: 2},
	{Weight: 2, FollowingWord: 4},
	{Weight: 2, FollowingWord: 8},
	{Weight: 24, FollowingWord: 16},
	{Weight: 16, FollowingWord: 32},
	{Weight: 23, FollowingWord: 64},
	{Weight: 16, FollowingWord: 128},
	{Weight: 1, FollowingWord: 4},
}

type rewardMarkerDispatch4F0720 uint8

const (
	rewardMarkerDispatchSpellBook4F0720 rewardMarkerDispatch4F0720 = iota
	rewardMarkerDispatchAbilityBook4F0720
	rewardMarkerDispatchFieldGuide4F0720
	rewardMarkerDispatchWeapon4F0720
	rewardMarkerDispatchArmor4F0720
	rewardMarkerDispatchGem4F0720
	rewardMarkerDispatchPotion4F0720
	rewardMarkerDispatchGem2_4F0720
	rewardMarkerDispatchDefaultGem4F0720
)

// rewardMarkerDispatchIndex4F0720 is the meaning of the original selector
// byte table at 004F0970. Only exact one-hot values select the first eight
// entries; zero, non-powers of two, and values above 128 select entry eight,
// which reaches the same gem creator as entry five.
func rewardMarkerDispatchIndex4F0720(selector uint32) rewardMarkerDispatch4F0720 {
	switch selector {
	case 1:
		return rewardMarkerDispatchSpellBook4F0720
	case 2:
		return rewardMarkerDispatchAbilityBook4F0720
	case 4:
		return rewardMarkerDispatchFieldGuide4F0720
	case 8:
		return rewardMarkerDispatchWeapon4F0720
	case 16:
		return rewardMarkerDispatchArmor4F0720
	case 32:
		return rewardMarkerDispatchGem4F0720
	case 64:
		return rewardMarkerDispatchPotion4F0720
	case 128:
		return rewardMarkerDispatchGem2_4F0720
	default:
		return rewardMarkerDispatchDefaultGem4F0720
	}
}

type rewardMarkerActivateHooks4F0720[O, D, R any] struct {
	loadCachedPlusType  func() uint32
	loadInitData        func(O) D
	lookupType          func(string) uint32
	storeCachedPlusType func(uint32)
	loadTypeInd         func(O) uint16
	loadChanceMode      func(D) uint32
	randomInt           func(int32, int32) int32
	loadCategoryMask    func(D) uint32
	dispatch            func(rewardMarkerDispatch4F0720, O, uint32) R
}

// rewardMarkerActivate4F0720 preserves GAME.EXE 004F0720's observable order.
// The RewardMarkerPlus cache is loaded before the marker's InitData pointer;
// a missing cache is resolved only after that pointer has been cached. The
// type comparison may add two to stage with uint32 wrapping semantics.
//
// Chance modes one through four perform one inclusive 0..100 logic-RNG draw
// and reject values above 75, 50, 25, and 5 respectively. Other modes skip
// that draw. The category mask is loaded once for the total-weight pass and
// loaded again after the inclusive 1..total draw for the selection pass. The
// cumulative comparison is unsigned. If the second pass does not select a
// category, the possibly adjusted stage is sent through the original selector
// mapping. There are deliberately no nil, callback, or lookup-result guards.
func rewardMarkerActivate4F0720[O, D, R any](
	marker O,
	stage uint32,
	hooks rewardMarkerActivateHooks4F0720[O, D, R],
) R {
	cachedPlusType := hooks.loadCachedPlusType()
	initData := hooks.loadInitData(marker)
	if cachedPlusType == 0 {
		cachedPlusType = hooks.lookupType(rewardMarkerPlusTypeName4F0720)
		hooks.storeCachedPlusType(cachedPlusType)
	}
	if uint32(hooks.loadTypeInd(marker)) == cachedPlusType {
		stage += 2
	}

	var chanceThreshold int32
	switch hooks.loadChanceMode(initData) {
	case 1:
		chanceThreshold = 75
	case 2:
		chanceThreshold = 50
	case 3:
		chanceThreshold = 25
	case 4:
		chanceThreshold = 5
	default:
		chanceThreshold = -1
	}
	if chanceThreshold >= 0 && hooks.randomInt(0, 100) > chanceThreshold {
		var zero R
		return zero
	}

	firstMask := hooks.loadCategoryMask(initData)
	var total uint32
	for index, row := range rewardMarkerCategories4F0720 {
		categoryMask := uint32(1) << index
		if firstMask&categoryMask != 0 {
			total += uint32(row.Weight)
		}
	}
	if total == 0 {
		var zero R
		return zero
	}

	draw := uint32(hooks.randomInt(1, int32(total)))
	secondMask := hooks.loadCategoryMask(initData)
	selector := stage
	var cumulative uint32
	for index, row := range rewardMarkerCategories4F0720 {
		categoryMask := uint32(1) << index
		if secondMask&categoryMask == 0 {
			continue
		}
		cumulative += uint32(row.Weight)
		if cumulative >= draw {
			selector = categoryMask
			break
		}
	}
	return hooks.dispatch(rewardMarkerDispatchIndex4F0720(selector), marker, stage)
}
