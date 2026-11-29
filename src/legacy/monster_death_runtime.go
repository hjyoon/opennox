package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func monsterActionDyingRuntime544C40() server.MonsterActionDyingRuntime544C40 {
	srv := GetServer()
	s := srv.S()
	return server.MonsterActionDyingRuntime544C40{
		AudioEvent: func(id uint32, unit *server.Object) {
			s.Audio.EventObj(sound.ID(id), unit, 0, 0)
		},
		ScriptCallback: func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			srv.NoxScriptC().ScriptCallback(block, caller, trigger, event)
		},
		CanDieFunc: func(fnc unsafe.Pointer) bool {
			_, ok := monsterDieCallbackKind54A7D0(fnc)
			return ok
		},
		DieFunc: func(fnc unsafe.Pointer, unit *server.Object) {
			kind, ok := monsterDieCallbackKind54A7D0(fnc)
			if !ok || !server.MonsterDieCallbackNative54A7D0(unit, kind, server.MonsterDieCallbackRuntime54A7D0{
				RandomInt: s.Rand.Logic.IntClamp,
				CoopMode: func() bool {
					return noxflags.HasGame(noxflags.GameModeCoop)
				},
				DropItem: monsterDieDropNative54A390,
			}) {
				if s.Log != nil {
					var unitPtr uintptr
					if unit != nil {
						unitPtr = uintptr(unit.CObj())
					}
					s.Log.Error("Monster DIE_FUNCTION native callback failed", "unit_ptr", unitPtr)
				}
			}
		},
		IsZombie:         s.IsZombie,
		ZombieBurnDelete: zombieBurnDeleteNative544CE0,
		Unsupported: func(reason string, unit *server.Object) {
			if s.Log != nil {
				var unitPtr uintptr
				if unit != nil {
					unitPtr = uintptr(unit.CObj())
				}
				s.Log.Error("Monster ACTION_DYING native branch is not ported", "reason", reason, "unit_ptr", unitPtr)
			}
		},
	}
}

func monsterDieCallbackKind54A7D0(fnc unsafe.Pointer) (server.MonsterDieCallbackKind54A7D0, bool) {
	switch fnc {
	case monsterCallbackIDs.dieSwordsman:
		return server.MonsterDieCallbackSwordsman54A7D0, true
	case monsterCallbackIDs.dieUrchinShaman:
		return server.MonsterDieCallbackUrchinShaman54A850, true
	case monsterCallbackIDs.dieArcher:
		return server.MonsterDieCallbackArcher54A890, true
	case monsterCallbackIDs.dieOgre:
		return server.MonsterDieCallbackOgre54A900, true
	case monsterCallbackIDs.dieOgreWarlord:
		return server.MonsterDieCallbackOgreWarlord54A950, true
	default:
		return 0, false
	}
}

func monsterDieDropNative54A390(unit *server.Object, drop server.MonsterDieDrop54A390) {
	if unit == nil {
		return
	}
	outer := GetServer()
	s := outer.S()
	item := s.NewObjectByTypeID(drop.TypeID)
	if item == nil {
		return
	}
	outer.CreateObjectAt(item, nil, s.RandomReachablePointAround(50, unit.Pos()))

	if uint32(item.ObjClass)&0x13001000 != 0 {
		attrs := new(server.ModifierInitData)
		for i, name := range drop.Modifiers {
			if name == "" {
				continue
			}
			id := s.Modif.Nox_xxx_modifGetIdByName413290(name)
			attrs.Modifiers[i] = s.Modif.Nox_xxx_modifGetDescById413330(id)
		}
		if attrs.HasModifiers() {
			s.ApplyModifierAttrs4E4990(item, attrs)
		}
	}
	if drop.Charge != 0 && item.Class().Has(object.ClassWeapon) && uint32(item.SubClass())&0x82 != 0 && item.UseData.Ptr != nil {
		item.UseData.AsAmmo().Charge1 = drop.Charge
	}

	monsterDieDropAudio54A390(s, item)
}

func monsterDieDropAudio54A390(s *server.Server, item *server.Object) {
	if s == nil || item == nil {
		return
	}
	if id := monsterDieDropSound54A390(item); id != 0 {
		s.Audio.EventObj(id, item, 0, 0)
	}
}

func monsterDieDropSound54A390(item *server.Object) sound.ID {
	if item == nil {
		return 0
	}
	var id sound.ID
	class := item.Class()
	material := object.Material(item.Material)
	switch {
	case class.Has(object.ClassArmor):
		switch {
		case material.Has(object.MaterialMetal):
			id = 805
		case material.Has(object.MaterialWood):
			id = 811
		case material.Has(object.MaterialAnimalHide):
			id = 808
		case material.Has(object.MaterialCloth) && uint32(item.SubClass())&0x20 != 0:
			id = 817
		case material.Has(object.MaterialCloth):
			id = 814
		}
	case class.Has(object.ClassWand):
		id = 831
	case class.Has(object.ClassWeapon) && material.Has(object.MaterialMetal):
		id = 843
	case class.Has(object.ClassWeapon) && material.Has(object.MaterialWood):
		id = 845
	}
	return id
}

func monsterReleasedSoulRuntime544E60() server.MonsterReleasedSoulRuntime544E60 {
	srv := GetServer()
	s := srv.S()
	return server.MonsterReleasedSoulRuntime544E60{
		TypeIndex: memmap.PtrUint32(0x5D4594, 2489456),
		TypeIndexByID: func(id string) uint32 {
			return uint32(s.Types.IndByID(id))
		},
		NewObjectByTypeIndex: func(index uint32) *server.Object {
			return s.NewObjectByTypeInd(int(int32(index)))
		},
		CreateObjectAt: func(obj, owner *server.Object, position types.Pointf) {
			srv.CreateObjectAt(obj, owner, position)
		},
	}
}

func monsterActionDeadRuntime544D80() server.MonsterActionDeadRuntime544D80 {
	srv := GetServer()
	s := srv.S()
	return server.MonsterActionDeadRuntime544D80{
		IsZombie: s.IsZombie,
		CreateReleasedSoul: func(unit *server.Object) {
			server.MonsterCreateReleasedSoul544E60(unit, monsterReleasedSoulRuntime544E60())
		},
		CanDeadFunc: func(fnc unsafe.Pointer) bool {
			_, ok := monsterDeadCallbackKind549D80(fnc)
			return ok
		},
		DeadFunc: func(fnc unsafe.Pointer, unit *server.Object) {
			kind, ok := monsterDeadCallbackKind549D80(fnc)
			if !ok || !server.MonsterDeadCallbackNative549D80(unit, kind, server.MonsterDeadCallbackRuntime549D80{
				CoopMode: func() bool {
					return noxflags.HasGame(noxflags.GameModeCoop)
				},
				RandomInt: s.Rand.Logic.IntClamp,
				RandomFloat: func(minimum, maximum float32) float32 {
					return s.MonsterDeadRandomFloat549D80(minimum, maximum)
				},
				PushUnits: func(position types.Pointf, outer, inner, force float32, _ *server.Object) {
					s.MapPushUnitsAroundPtr52E040(&unit.PosVec, outer, inner, force, server.MapPushUnitsAroundRuntime52E040{
						Wake: Nox_xxx_unitHasCollideOrUpdateFn_537610,
					})
				},
				DamageUnits: func(position types.Pointf, outer, inner float32, damage int, damageType object.DamageType, source *server.Object) {
					srv.Nox_xxx_mapDamageUnitsAround(position, outer, inner, damage, damageType, source, nil, GetDoDamageWalls())
				},
				SparkExplosion: s.Nox_xxx_netSparkExplosionFx_5231B0,
				PointFX:        s.Nox_xxx_netSendPointFx_522FF0,
				Audio: func(id sound.ID, obj *server.Object) {
					s.Audio.EventObj(id, obj, 0, 0)
				},
				DelayedDelete: srv.DelayedDelete,
				BomberDead: func(obj *server.Object) {
					if Nox_bomberDead_54A150 != nil {
						Nox_bomberDead_54A150(obj)
					}
				},
				NewObjectByTypeID:    s.NewObjectByTypeID,
				RandomReachablePoint: s.RandomReachablePointAround,
				CreateObjectAt: func(obj, owner *server.Object, position types.Pointf) {
					srv.CreateObjectAt(obj, owner, position)
				},
				Raise: func(obj *server.Object, height float32) {
					obj.Raise(height)
				},
				ApplyForce: srv.ApplyForce,
				DecaySetTime: func(obj *server.Object, delay uint32) {
					s.DecaySetTime511660(obj, delay)
				},
				TickRate:     s.TickRate,
				BalanceFloat: s.Balance.Float,
				DropItem:     monsterDieDropNative54A390,
				GolemPartIndex: func() uint32 {
					return uint32(legacyAddressableWords.dword_5d4594_2491580)
				},
				SetGolemPartIndex: func(index uint32) {
					legacyAddressableWords.dword_5d4594_2491580 = uint32(index)
				},
				SkeletonPartIndex: func() uint32 {
					return uint32(legacyAddressableWords.dword_5d4594_2491588)
				},
				SetSkeletonPartIndex: func(index uint32) {
					legacyAddressableWords.dword_5d4594_2491588 = uint32(index)
				},
			}) {
				if s.Log != nil {
					var unitPtr uintptr
					if unit != nil {
						unitPtr = uintptr(unit.CObj())
					}
					s.Log.Error("Monster DEAD_FUNCTION native callback failed", "unit_ptr", unitPtr)
				}
			}
		},
		ZombieDeadDuration: func(index int) float32 {
			return float32(s.Balance.FloatInd("ZombieDeadDuration", index))
		},
		RandomInt:        s.Rand.Logic.IntClamp,
		SparkExplosion:   s.Nox_xxx_netSparkExplosionFx_5231B0,
		ZombieBurnDelete: zombieBurnDeleteNative544CE0,
		RaiseZombie: func(unit *server.Object) {
			monsterRaiseZombieNative534AB0(unit)
		},
		RemoveUpdatable: s.Objs.RemoveFromUpdatable,
		DelayedDelete:   srv.DelayedDelete,
		Unsupported: func(reason string, unit *server.Object) {
			if s.Log != nil {
				var unitPtr uintptr
				if unit != nil {
					unitPtr = uintptr(unit.CObj())
				}
				s.Log.Error("Monster ACTION_DEAD native branch is not ported", "reason", reason, "unit_ptr", unitPtr)
			}
		},
	}
}

func monsterRaiseZombieRuntime534AB0() server.MonsterRaiseZombieRuntime534AB0 {
	s := GetServer().S()
	return server.MonsterRaiseZombieRuntime534AB0{
		IsZombie: s.IsZombie,
		AudioEvent: func(id uint32, unit *server.Object) {
			s.Audio.EventObj(sound.ID(id), unit, 0, 0)
		},
		SetHealthToMax: Nox_xxx_unitHPsetOnMax_4EE6F0,
		Unsupported: func(reason string, unit *server.Object) {
			if s.Log != nil {
				var unitPtr uintptr
				if unit != nil {
					unitPtr = uintptr(unit.CObj())
				}
				s.Log.Error("Zombie raise native branch failed", "reason", reason, "unit_ptr", unitPtr)
			}
		},
	}
}

func monsterRaiseZombieNative534AB0(unit *server.Object) bool {
	return GetServer().S().MonsterRaiseZombie534AB0(unit, monsterRaiseZombieRuntime534AB0())
}

func zombieBurnDeleteRuntime544CE0() server.ZombieBurnDeleteRuntime544CE0 {
	srv := GetServer()
	s := srv.S()
	return server.ZombieBurnDeleteRuntime544CE0{
		NetFxShield: func(playerIndex int, unit *server.Object) {
			s.Nox_xxx_netFxShield_0_4D9200(playerIndex, unit)
		},
		UnmarkMinimap: func(playerIndex int, unit *server.Object, flags uint32) {
			s.Players.Nox_xxx_netUnmarkMinimapObj_417300(ntype.PlayerInd(playerIndex), unit, flags)
		},
		SoloMonsterKillReward: soloMonsterKillRewardCall4EE500,
		MakeScorch:            Nox_xxx_sMakeScorch_537AF0,
		DelayedDelete:         srv.DelayedDelete,
		Unsupported: func(reason string, unit *server.Object) {
			if s.Log != nil {
				var unitPtr uintptr
				if unit != nil {
					unitPtr = uintptr(unit.CObj())
				}
				s.Log.Error("Zombie burn-delete native branch failed", "reason", reason, "unit_ptr", unitPtr)
			}
		},
	}
}

func zombieBurnDeleteNative544CE0(unit *server.Object) {
	srv := GetServer()
	if !srv.S().ZombieBurnDelete544CE0(unit, zombieBurnDeleteRuntime544CE0()) && unit != nil {
		srv.DelayedDelete(unit)
	}
}

func monsterDeadCallbackKind549D80(fnc unsafe.Pointer) (server.MonsterDeadCallbackKind549D80, bool) {
	switch fnc {
	case monsterCallbackIDs.deadEmberDemon:
		return server.MonsterDeadCallbackEmberDemon549D80, true
	case monsterCallbackIDs.deadDemon:
		return server.MonsterDeadCallbackDemon549E00, true
	case monsterCallbackIDs.deadImp:
		return server.MonsterDeadCallbackImp549E70, true
	case monsterCallbackIDs.deadMechGolem:
		return server.MonsterDeadCallbackMechGolem549E90, true
	case monsterCallbackIDs.deadGolem:
		return server.MonsterDeadCallbackGolem549FA0, true
	case monsterCallbackIDs.deadBomber:
		return server.MonsterDeadCallbackBomber54A150, true
	case monsterCallbackIDs.deadSpider:
		return server.MonsterDeadCallbackSpider54A250, true
	case monsterCallbackIDs.deadTroll:
		return server.MonsterDeadCallbackTroll54A270, true
	case monsterCallbackIDs.deadSkeleton:
		return server.MonsterDeadCallbackSkeleton54A310, true
	case monsterCallbackIDs.deadSkeletonLord:
		return server.MonsterDeadCallbackSkeletonLord54A750, true
	default:
		return 0, false
	}
}
