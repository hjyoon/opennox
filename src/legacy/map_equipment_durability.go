package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type mapEquipmentDurabilityDeps[O, H any, T comparable] struct {
	unitGetHP                func(O) uint16
	rwDurability             func(uint16) uint16
	loadHealthData           func(O) H
	loadHealthMaximum        func(H) uint16
	restoreSoloMapPending    func() int32
	useSoloSaveMap           func() int32
	questMode                func() bool
	anyPlayerSaveLoading     func() int32
	unitSetHP                func(O, uint16)
	loadTypeIndex            func(O) uint16
	definitionByType         func(uint16) T
	loadDefinitionDurability func(T) uint16
	storeHealthMaximum       func(H, uint16)
	storeHealthBaseline      func(H, uint16)
}

// transferDurability follows the weapon and armor paths at 004F6737 and 004F69F3.
func (d mapEquipmentDurabilityDeps[O, H, T]) transferDurability(object O, readMode func() int32) {
	savedDurability := d.rwDurability(d.unitGetHP(object))
	health := d.loadHealthData(object)
	savedDurability = min(savedDurability, d.loadHealthMaximum(health))
	if readMode() != 1 {
		return
	}

	if d.restoreSoloMapPending() == 1 || d.useSoloSaveMap() == 1 ||
		(d.questMode() && d.anyPlayerSaveLoading() != 0) {
		d.unitSetHP(object, savedDurability)
		return
	}

	definition := d.definitionByType(d.loadTypeIndex(object))
	var missing T
	if definition == missing {
		return
	}
	// Each store uses the current health pointer and the definition's current
	// durability. The original writes the maximum, baseline, then current HP.
	health = d.loadHealthData(object)
	d.storeHealthMaximum(health, d.loadDefinitionDurability(definition))
	health = d.loadHealthData(object)
	d.storeHealthBaseline(health, d.loadDefinitionDurability(definition))
	d.unitSetHP(object, d.loadDefinitionDurability(definition))
}

type mapEquipmentNativeDeps struct {
	modifierIDByName      func(string) int32
	modifierByID          func(int32) *server.ModifierEff
	applyModifiers        func(*server.Object, *server.ModifierInitData)
	questMode             func() bool
	unitSetHP             func(*server.Object, uint16)
	restoreSoloMapPending func() int32
	useSoloSaveMap        func() int32
	anyPlayerSaveLoading  func() int32
	definitionByType      func(uint16) *server.Modifier
	transferInventory     func(uint16, *server.Object, int32) int32
}

func mapEquipmentRuntimeDeps(srv *server.Server, definitionByType func(int) *server.Modifier) mapEquipmentNativeDeps {
	return mapEquipmentNativeDeps{
		modifierIDByName: func(name string) int32 {
			return int32(srv.Modif.ModifierEffectIndexByName_413290(name))
		},
		modifierByID: func(id int32) *server.ModifierEff {
			return srv.Modif.ModifierEffectByIndex_413330(int(id))
		},
		applyModifiers: func(object *server.Object, attrs *server.ModifierInitData) {
			srv.ApplyModifierAttrs4E4990(object, attrs)
		},
		questMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		unitSetHP: Nox_xxx_unitSetHP_4E4560,
		restoreSoloMapPending: func() int32 {
			return int32(bool2int(RestoreSoloMapPending_4DB240()))
		},
		useSoloSaveMap: func() int32 {
			return int32(bool2int(UseSoloSaveMap_4DB250()))
		},
		anyPlayerSaveLoading: func() int32 {
			return int32(bool2int(srv.Players.AnyPlayerSaveLoading_419EA0()))
		},
		definitionByType: func(typeIndex uint16) *server.Modifier {
			return definitionByType(int(typeIndex))
		},
		transferInventory: transferMapObjectInventory,
	}
}

func (d mapEquipmentNativeDeps) durabilityDeps(cf *cryptfile.CryptFile) mapEquipmentDurabilityDeps[*server.Object, *server.HealthData, *server.Modifier] {
	return mapEquipmentDurabilityDeps[*server.Object, *server.HealthData, *server.Modifier]{
		unitGetHP: server.UnitGetHP4EE780,
		rwDurability: func(value uint16) uint16 {
			return transferMapUint16_426AC0(cf, value)
		},
		loadHealthData: func(object *server.Object) *server.HealthData {
			return object.HealthData
		},
		loadHealthMaximum: func(health *server.HealthData) uint16 {
			return health.Max
		},
		restoreSoloMapPending: d.restoreSoloMapPending,
		useSoloSaveMap:        d.useSoloSaveMap,
		questMode:             d.questMode,
		anyPlayerSaveLoading:  d.anyPlayerSaveLoading,
		unitSetHP:             d.unitSetHP,
		loadTypeIndex: func(object *server.Object) uint16 {
			return object.TypeInd
		},
		definitionByType: d.definitionByType,
		loadDefinitionDurability: func(definition *server.Modifier) uint16 {
			return uint16(definition.Durability)
		},
		storeHealthMaximum: func(health *server.HealthData, value uint16) {
			health.Max = value
		},
		storeHealthBaseline: func(health *server.HealthData, value uint16) {
			health.Baseline = value
		},
	}
}
