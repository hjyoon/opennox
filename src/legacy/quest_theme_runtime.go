package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func setQuestThemeMinions(value int32) {
	*memmap.PtrUint32(0x5D4594, 2388656) = uint32(value)
}

func Sub_51A1F0(group int) {
	questThemeCall51A1F0(int32(group))
}

var questThemeCall51A1F0 = func(group int32) {
	outer := GetServer()
	outer.S().QuestTheme51A1F0(group, server.QuestThemeRuntime51A1F0{
		QuestStage:       func() uint32 { return uint32(Nox_game_getQuestStage_4E3CC0()) },
		HecubahType:      func() uint32 { return memmap.Uint32(0x5D4594, 2388668) },
		NecroType:        func() uint32 { return memmap.Uint32(0x5D4594, 2388672) },
		StoreHecubahType: func(id uint32) { *memmap.PtrUint32(0x5D4594, 2388668) = id },
		StoreNecroType:   func(id uint32) { *memmap.PtrUint32(0x5D4594, 2388672) = id },
		GeneratorType: func(unit *server.Object) int32 {
			return questGeneratorTypeNative51A500(unit, questGeneratorTypeDepsFactory51A500())
		},
		DelayedDelete: outer.DelayedDelete,
		SetMinions:    setQuestThemeMinions,
		SpawnHecubah:  questHecubahSpawnCall51A5A0,
		SpawnNecro:    questNecroSpawnCall51A7A0,
	})
}

var questHecubahSpawnCall51A5A0 = func(position *types.Pointf) {
	outer := GetServer()
	outer.S().QuestSpawnHecubah51A5A0(position, server.QuestHecubahSpawnRuntime51A5A0{
		HealthScale: func() float64 { return questParameterFloat(questHealthScale) },
		SetHP:       Nox_xxx_unitSetHP_4E4560,
		CreateAt:    func(unit *server.Object, position types.Pointf) { outer.CreateObjectAt(unit, nil, position) },
		Stage:       func() uint32 { return uint32(Nox_game_getQuestStage_4E3CC0()) },
		InventoryPut: func(owner, item *server.Object, report int32) {
			Nox_xxx_inventoryPutImpl_4F3070(owner, item, int(report))
		},
	})
}

var questNecroSpawnCall51A7A0 = func(position *types.Pointf) {
	outer := GetServer()
	outer.S().QuestSpawnNecro51A7A0(position, server.QuestNecroSpawnRuntime51A7A0{
		HealthScale: func() float64 { return questParameterFloat(questHealthScale) },
		SetHP:       Nox_xxx_unitSetHP_4E4560,
		CreateAt: func(unit *server.Object, position types.Pointf) {
			outer.CreateObjectAt(unit, nil, position)
		},
		Stage: func() uint32 { return uint32(Nox_game_getQuestStage_4E3CC0()) },
		InventoryPut: func(owner, item *server.Object, report int32) {
			Nox_xxx_inventoryPutImpl_4F3070(owner, item, int(report))
		},
	})
}
