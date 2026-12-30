package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	questHecubahMarkerTypeOffset_81B850     = 2388668 // GAME.EXE 0051A23C caches the Hecubah marker type.
	questNecromancerMarkerTypeOffset_81B854 = 2388672 // GAME.EXE 0051A249 caches the Necromancer marker type.
)

func setQuestThemeMinions_51A940(value int32) {
	*memmap.PtrUint32(0x5D4594, questMinionsEnabledOffset_81B844) = uint32(value)
}

func questMinionsEnabled_51A950() uint32 {
	return memmap.Uint32(0x5D4594, questMinionsEnabledOffset_81B844)
}

func ApplyQuestTheme_51A1F0(group int) {
	questThemeCall51A1F0(int32(group))
}

var questThemeCall51A1F0 = func(group int32) {
	outer := GetServer()
	outer.S().QuestTheme51A1F0(group, server.QuestThemeRuntime51A1F0{
		QuestStage:       func() uint32 { return uint32(Nox_game_getQuestStage_4E3CC0()) },
		HecubahType:      func() uint32 { return memmap.Uint32(0x5D4594, questHecubahMarkerTypeOffset_81B850) },
		NecroType:        func() uint32 { return memmap.Uint32(0x5D4594, questNecromancerMarkerTypeOffset_81B854) },
		StoreHecubahType: func(id uint32) { *memmap.PtrUint32(0x5D4594, questHecubahMarkerTypeOffset_81B850) = id },
		StoreNecroType:   func(id uint32) { *memmap.PtrUint32(0x5D4594, questNecromancerMarkerTypeOffset_81B854) = id },
		GeneratorType: func(unit *server.Object) int32 {
			return questGeneratorTypeNative51A500(unit, questGeneratorTypeDepsFactory51A500())
		},
		DelayedDelete: outer.DelayedDelete,
		SetMinions:    setQuestThemeMinions_51A940,
		SpawnHecubah:  questHecubahSpawnCall51A5A0,
		SpawnNecro:    questNecroSpawnCall51A7A0,
	})
}

var questHecubahSpawnCall51A5A0 = func(position *types.Pointf) {
	outer := GetServer()
	outer.S().QuestSpawnHecubah51A5A0(position, server.QuestHecubahSpawnRuntime51A5A0{
		HealthScale: questHealthScale_4E40F0,
		SetHP:       Nox_xxx_unitSetHP_4E4560,
		CreateAt:    func(unit *server.Object, position types.Pointf) { outer.CreateObjectAt(unit, nil, position) },
		Stage:       func() uint32 { return uint32(Nox_game_getQuestStage_4E3CC0()) },
		InventoryPut: func(owner, item *server.Object, report int32) {
			PutInventoryItem_4F3070(owner, item, int(report))
		},
	})
}

var questNecroSpawnCall51A7A0 = func(position *types.Pointf) {
	outer := GetServer()
	outer.S().QuestSpawnNecro51A7A0(position, server.QuestNecroSpawnRuntime51A7A0{
		HealthScale: questHealthScale_4E40F0,
		SetHP:       Nox_xxx_unitSetHP_4E4560,
		CreateAt: func(unit *server.Object, position types.Pointf) {
			outer.CreateObjectAt(unit, nil, position)
		},
		Stage: func() uint32 { return uint32(Nox_game_getQuestStage_4E3CC0()) },
		InventoryPut: func(owner, item *server.Object, report int32) {
			PutInventoryItem_4F3070(owner, item, int(report))
		},
	})
}
