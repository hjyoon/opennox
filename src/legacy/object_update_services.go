package legacy

import (
	"encoding/binary"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

var antiSpellProjectileRuntime53BB00 = func() server.AntiSpellProjectileRuntime53BB00 {
	outer := GetServer()
	world := outer.S()
	return server.AntiSpellProjectileRuntime53BB00{
		TargetState:    world.AntiSpellTargetState53BD10(),
		Frame:          world.Frame,
		FPS:            world.TickRate,
		EachMissilePtr: world.Map.EachMissileInCirclePtr518170,
		CanInteract: func(source, target *server.Object) bool {
			return world.CanInteract(source, target, 0)
		},
		DelayedDelete: outer.DelayedDelete,
		Audio: func(missile *server.Object) {
			world.Audio.EventObj(sound.ID(20), missile, 0, 0)
		},
		RandomFloatWide: world.RandomFloat416030,
		RandomInt:       world.Rand.Logic.IntClamp,
		CreateSpark: func(pos types.Pointf, kind, lifetime int, velocity types.Pointf, z float32, owner *server.Object) {
			Nox_xxx_createSpark_54FD80(pos.X, pos.Y, kind, lifetime, velocity.X, velocity.Y, z, owner)
		},
	}
}

func antiSpellProjectileUpdateCall53BB00(missile *server.Object) {
	if missile == nil || missile.UpdateData == nil {
		return
	}
	server.AntiSpellProjectileUpdate53BB00(missile, antiSpellProjectileRuntime53BB00())
}

func blackPowderBarrelUpdateNative53C9A0(source *server.Object) {
	outer := GetServer()
	world := outer.S()
	world.BlackPowderBarrelUpdate53C9A0(source, server.BlackPowderBarrelUpdateRuntime53C9A0{
		DamageUnitsAround: func(position types.Pointf, outerRadius, innerRadius float32, damage int, damageType object.DamageType, got *server.Object, excluded server.Obj) {
			outer.Nox_xxx_mapDamageUnitsAround(
				position, outerRadius, innerRadius, damage, damageType, got, excluded, GetDoDamageWalls(),
			)
		},
		PushUnitsAround: func(position types.Pointf, outerRadius, innerRadius, force float32) {
			world.MapPushUnitsAroundPtr52E040(&source.PosVec, outerRadius, innerRadius, force, server.MapPushUnitsAroundRuntime52E040{
				Wake: QueueObjectCollision_537610,
			})
		},
		RandomInt:   world.Rand.Logic.IntClamp,
		RandomFloat: world.RandomFloat416030,
		TraceRay: func(from, to types.Pointf) bool {
			return world.MapTraceRay(from, to, server.MapTraceIncludeDoors)
		},
		LoadFlameType:        func(index int) int { return int(int32(memmap.Uint32(0x5D4594, 2488684+uintptr(index)*4))) },
		StoreFlameType:       func(index, value int) { *memmap.PtrUint32(0x5D4594, 2488684+uintptr(index)*4) = uint32(value) },
		TypeIndexByID:        world.Types.IndByID,
		NewObjectByTypeIndex: world.NewObjectByTypeInd,
		CreateAt: func(object, owner *server.Object, position types.Pointf) {
			outer.CreateObjectAt(object, owner, position)
		},
		SetDecayTime: func(obj *server.Object, frames uint32) {
			world.DecaySetTime511660(obj, frames)
		},
		DelayedDelete: outer.DelayedDelete,
	})
}

// Keep this indirection dynamic so tests can prove direct Go dispatch while
// preserving the legacy callback address stored in thing.bin objects.
var blackPowderBarrelUpdateCall53C9A0 = blackPowderBarrelUpdateNative53C9A0

func blackPowderBurnUpdateNative53CCB0(source *server.Object) {
	outer := GetServer()
	outer.S().BlackPowderBurnUpdate53CCB0(source, server.BlackPowderBurnUpdateRuntime53CCB0{
		DamageUnitsAround: func(pos types.Pointf, outerRadius, innerRadius float32, damage int, damageType object.DamageType, got *server.Object, excluded server.Obj) {
			outer.Nox_xxx_mapDamageUnitsAround(
				pos, outerRadius, innerRadius, damage, damageType, got, excluded, GetDoDamageWalls(),
			)
		},
		DelayedDelete: outer.DelayedDelete,
	})
}

// Keep this indirection dynamic so tests can prove direct Go dispatch while
// preserving the legacy callback address stored in thing.bin objects.
var blackPowderBurnUpdateCall53CCB0 = blackPowderBurnUpdateNative53CCB0

func blowUpdateNative53C160(source *server.Object) {
	GetServer().S().BlowUpdate53C160(source)
}

// Keep this indirection dynamic so tests can prove direct native-width Go
// dispatch while retaining the legacy callback identity stored in thing.bin.
var blowUpdateCall53C160 = blowUpdateNative53C160

func chakramInMotionUpdateNative53DCC0(source *server.Object) {
	srv := GetServer()
	srv.S().ChakramInMotionUpdate53DCC0(
		source,
		server.ChakramInMotionUpdateRuntime53DCC0{
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var chakramInMotionUpdateCall53DCC0 = chakramInMotionUpdateNative53DCC0

func crownUpdateRuntime53E1D0(s *server.Server) server.CrownUpdateRuntime53E1D0 {
	return server.CrownUpdateRuntime53E1D0{
		Pickup: func(who, crown *server.Object, flag1, flag2 int32) uint32 {
			return crownPickupCall4F3400(s, who, crown, flag1, flag2)
		},
		Move: func(crown *server.Object, destination types.Pointf) {
			Nox_xxx_unitMove_4E7010(crown, destination)
		},
	}
}

func crownUpdateNative53E1D0(crown *server.Object) {
	s := GetServer().S()
	s.CrownUpdate53E1D0(crown, crownUpdateRuntime53E1D0(s))
}

var crownUpdateCall53E1D0 = crownUpdateNative53E1D0

func doorUpdateCall53AC50(door *server.Object) {
	doorUpdateResult53AC50(door)
}

func doorUpdateResult53AC50(door *server.Object) byte {
	world := GetServer().S()
	return world.DoorUpdate53AC50(door, server.DoorUpdateRuntime53AC50{
		AudioEvent: func(id uint32, obj *server.Object) {
			world.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		QueueDoor: game5EnqueueDoor,
		WakeDoor: func(obj *server.Object) byte {
			return byte(pendingCollisionEnqueue537610(obj))
		},
	})
}

func flagPickupBroadcastInform4DA180(s *server.Server, packet []byte) {
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		if player.PlayerUnit != nil {
			s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, packet)
		}
	}
}

func flagPickupInformOne4DA180(s *server.Server, code, value uint32) {
	var packet [6]byte
	packet[0] = byte(netmsg.MSG_INFORM)
	packet[1] = byte(code)
	binary.LittleEndian.PutUint32(packet[2:], value)
	flagPickupBroadcastInform4DA180(s, packet[:])
}

func flagUpdateCall53DDF0(flag *server.Object) int32 {
	s := GetServer().S()
	return s.FlagUpdate53DDF0(flag, server.FlagUpdateRuntime53DDF0{
		AudioEvent: func(id uint32, obj *server.Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		FlagStatus: UpdateTeamFlagStatus_4E82C0,
		Move:       Nox_xxx_unitMove_4E7010,
		InformHome: func(flagIndex uint32) int32 {
			flagPickupInformOne4DA180(s, 8, flagIndex)
			return 0
		},
	})
}

var magicMissileUpdateRuntime53BDA0 = func() server.MagicMissileUpdateRuntime53BDA0 {
	world := GetServer().S()
	return server.MagicMissileUpdateRuntime53BDA0{
		Frame: world.Frame,
		FPS:   world.TickRate,
		SearchTarget: func(missile, owner *server.Object) *server.Object {
			return world.FindSpellProjectileTarget_540610(nil, missile, things.SpellOffensive, 600, 0, owner)
		},
		Collide:       func(missile *server.Object) { missile.CallCollide(0, 0) },
		CollideResult: callRawMagicMissileCollision53BDA0,
		DirectionFloat: func(index int32) float32 {
			return *(*float32)(memmap.Ptr(uintptr(int64(0x5b6658) + int64(index)*4)))
		},
	}
}

func magicMissileUpdateCall53BDA0(missile *server.Object) {
	if missile == nil || missile.UpdateData == nil {
		return
	}
	runtime := magicMissileUpdateRuntime53BDA0()
	// Registered native Go collision handlers keep their existing dispatcher.
	// The raw C entry retains the actual indirect C callback and its result.
	runtime.CollideResult = nil
	server.MagicMissileUpdate53BDA0(missile, runtime)
}

func monsterGeneratorRuntime54E930() server.MonsterGeneratorRuntime54E930 {
	outer := GetServer()
	return server.MonsterGeneratorRuntime54E930{
		QuestStage: func() uint32 {
			return uint32(Nox_game_getQuestStage_4E3CC0())
		},
		QuestGroup:           QuestGeneratorGroup_51A930,
		MapTileAllowTeleport: mapTileAllowTeleport411A90,
		CreateAt: func(object, owner *server.Object, position types.Pointf) {
			outer.CreateObjectAt(object, owner, position)
		},
		ScriptCallback: func(
			callback *server.ScriptCallback,
			caller, trigger *server.Object,
			event server.ScriptEventType,
		) {
			outer.NoxScriptC().ScriptCallback(callback, caller, trigger, event)
		},
		SendSpawnFX: func(values [4]int32, length int16) {
			server.SendGeneratorSpawnFXNative523830(values, uint16(length), pointFXRuntimeForCall522FF0())
		},
		InventoryPut: func(owner, item *server.Object, report int32) {
			inventoryPutImpl4F3070(owner, item, report != 0)
		},
		EquipWeapon:       npcWeaponEquipNative53A2C0,
		EquipArmor:        npcArmorEquipNative53E520,
		QuestHealthFactor: func() float64 { return questParameterFloat(questHealthScale) },
		FloatToInt:        server.X87TruncateSignedDWORD419A70,
	}
}

var monsterGeneratorUpdateCall54E930 = func(object *server.Object) {
	GetServer().S().MonsterGeneratorUpdate54E930(object, monsterGeneratorRuntime54E930())
}

var moverUpdateCall54F740 = func(source *server.Object) {
	GetServer().S().MoverUpdate54F740(source, server.MoverUpdateRuntime54F740{
		Move: Nox_xxx_unitMove_4E7010,
	})
}

func obeliskUpdateRuntime53C580() server.ObeliskUpdateRuntime53C580 {
	return server.ObeliskUpdateRuntime53C580{
		ReplenishmentEffect: obeliskReplenishmentEffectID,
		ProtectMana: func(token uint32, delta int16) {
			addPlayerProtectedStat(token, uint32(delta))
		},
		ProtectPlayerHPMana: func(token uint32, value uint16) {
			setPlayerProtectedStat(token, uint32(value))
		},
		ReportCharges: Nox_xxx_netReportCharges_4D82B0,
	}
}

func obeliskUpdateCall53C580(obelisk *server.Object) {
	GetServer().S().ObeliskUpdate53C580(obelisk, obeliskUpdateRuntime53C580())
}

var lifetimeUpdateCall53B8F0 = func(source *server.Object) {
	outer := GetServer()
	outer.S().LifetimeUpdate53B8F0(source, server.LifetimeUpdateRuntime53B8F0{
		DelayedDelete: outer.DelayedDelete,
	})
}

var oneSecondDieUpdateCall53CB60 = func(source *server.Object) {
	outer := GetServer()
	outer.S().OneSecondDieUpdate53CB60(source, server.OneSecondDieUpdateRuntime53CB60{
		DelayedDelete: outer.DelayedDelete,
	})
}

var expireUpdateCall53DB00 = func(source *server.Object) {
	outer := GetServer()
	outer.S().ExpireUpdate53DB00(source, server.ExpireUpdateRuntime53DB00{
		DelayedDelete: outer.DelayedDelete,
	})
}

func pentagramUpdateRuntime53BEF0() server.PentagramUpdateRuntime53BEF0 {
	return server.PentagramUpdateRuntime53BEF0{
		Teleport: func(obj *server.Object, destination *types.Pointf) {
			teleportToMBObject4E7190(obj, func(got *server.Object) {
				Nox_xxx_unitMove_4E7010(got, *destination)
			})
		},
	}
}

func teleportPentagramUpdateCall53BEF0(pentagram *server.Object) int32 {
	return GetServer().S().TeleportPentagramUpdate53BEF0(
		pentagram,
		pentagramUpdateRuntime53BEF0(),
	)
}

func invisiblePentagramUpdateCall53C0C0(pentagram *server.Object) int32 {
	return GetServer().S().InvisiblePentagramUpdate53C0C0(
		pentagram,
		pentagramUpdateRuntime53BEF0(),
	)
}

func phantomPlayerUpdateNative53B860(source *server.Object) {
	outer := GetServer()
	outer.S().PhantomPlayerUpdate53B860(source, server.PhantomPlayerUpdateRuntime53B860{
		DelayedDelete: outer.DelayedDelete,
	})
}

// Keep the indirection dynamic so tests can prove direct Go dispatch while
// preserving the legacy callback address stored in thing.bin objects.
var phantomPlayerUpdateCall53B860 = phantomPlayerUpdateNative53B860

var spellProjectileUpdateRuntime53B940 = func() server.SpellProjectileUpdateRuntime53B940 {
	world := GetServer().S()
	return server.SpellProjectileUpdateRuntime53B940{
		Frame:    world.Frame,
		TickRate: world.TickRate,
		Lifetime: world.Balance.Float,
		SearchTarget: func(missile, owner *server.Object, spellID uint32) *server.Object {
			flags := world.Spells.Flags(spell.ID(spellID))
			return world.FindSpellProjectileTarget_540610(nil, missile, flags, 600, 0, owner)
		},
		SendPointFX: func(pos types.Pointf) {
			world.SendPointFX_522FF0(netmsg.Op(150), pos)
		},
		Expire: ExpireSpellProjectile_4E71F0,
	}
}

func spellProjectileUpdateCall53B940(missile *server.Object) {
	if missile == nil || missile.UpdateData == nil {
		return
	}
	server.SpellProjectileUpdate53B940(missile, spellProjectileUpdateRuntime53B940())
}

var waterBarrelUpdateCall53CB90 = func(source *server.Object) {
	outer := GetServer()
	outer.S().WaterBarrelUpdate53CB90(source, server.WaterBarrelUpdateRuntime53CB90{
		DelayedDelete: outer.DelayedDelete,
	})
}
