package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

// Callbacks and fixtures retain addresses in this storage. Each word has PE32 width.
type legacyAddressableWordState struct {
	dword_587000_122956                     uint32
	dword_587000_292488                     uint32
	dword_587000_292492                     uint32
	inventoryAutoMapThingIndex_6D7C30       uint32 // GAME.EXE 0x466138 caches the AutoMap type.
	inventoryGoldThingIndex_6D7C34          uint32 // GAME.EXE 0x4660AF caches the Gold type.
	inventoryIdentifyThingIndex_6D7C38      uint32 // GAME.EXE 0x466104 caches the Identify type.
	sentryRayCount_7170DC                   uint32
	dword_5d4594_1548476                    uint32
	dword_5d4594_1548480                    uint32
	importantQueueHeadSlot_7528DC           uint32
	importantQueueTailSlot_7528E0           uint32
	dword_5d4594_2487564                    uint32
	dword_5d4594_2487568                    uint32
	dword_5d4594_2487620                    uint32
	dword_5d4594_2487624                    uint32
	dword_5d4594_2487628                    uint32
	dword_5d4594_2487632                    uint32
	dword_5d4594_2487712                    uint32
	dword_5d4594_2487804                    uint32
	dword_5d4594_2491580                    uint32
	dword_5d4594_2491588                    uint32
	dword_5d4594_2491676                    uint32
	dword_5d4594_2491704                    uint32
	startupCDNotificationPending_611CD0     uint32
	startupCDOpenNotification_611CD4        uint32
	startupWasUnpaused_611CD8               uint32
	startupMusicPaused_611CDC               uint32
	timedPauseDeadline_611CF4               uint32
	importantRecipientMask_85B404           uint32
	dword_5d4594_371692                     uint32
	dword_5d4594_3804684                    uint32
	dword_5d4594_3835388                    uint32
	dword_5d4594_3835392                    uint32
	dword_5d4594_741356                     uint32
	dword_5d4594_741364                     uint32
	dword_5d4594_741648                     uint32
	dword_5d4594_741652                     uint32
	dword_5d4594_815096                     uint32
	dword_5d4594_815100                     uint32
	dword_5d4594_831276                     uint32
	dword_5d4594_832476                     uint32
	dword_5d4594_832480                     uint32
	nox_client_fadeObjects_80836            uint32
	nox_client_highResFloors_154952         uint32
	nox_client_highResFrontWalls_80820      uint32
	nox_client_translucentFrontWalls_805844 uint32
	nox_wol_servers_sorting_166704          uint32
	nox_xxx_aSpellphoneme_3_587000_123008   uint32
	nox_xxx_minimap_587000_149232           uint32
	floorStampPass_5ACD44                   uint32
}

var legacyAddressableWords = func() *legacyAddressableWordState {
	state, _ := alloc.New(legacyAddressableWordState{})
	*state = legacyAddressableWordState{
		dword_587000_122956:                   0x1,
		dword_587000_292488:                   0x42200000,
		dword_587000_292492:                   0x42c80000,
		nox_client_fadeObjects_80836:          1,
		nox_client_highResFloors_154952:       1,
		nox_client_highResFrontWalls_80820:    0x1,
		nox_wol_servers_sorting_166704:        0x6,
		nox_xxx_aSpellphoneme_3_587000_123008: 0x1,
		nox_xxx_minimap_587000_149232:         0x456,
		floorStampPass_5ACD44:                 0xffffffff,
	}
	return state
}()

// Glyph casts share the live glyph type word.
func Get_dword_5d4594_2487712_ptr() *uint32 {
	return &legacyAddressableWords.dword_5d4594_2487712
}

// Meteor casts share the live meteor type word.
func Get_dword_5d4594_2487804_ptr() *uint32 {
	return &legacyAddressableWords.dword_5d4594_2487804
}
