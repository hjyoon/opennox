package opennox

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	durationObjectTypesOffset_833C00        = 0x833C00 - 0x5D4594
	chainLightningTargetLimitsOffset_5C691C = 0x5C691C - 0x587000
)

type durationObjectTypeCache struct {
	teleportWake      uint32 // PE32 00833C00, cached by 00530576.
	manaBombCharge    uint32 // PE32 00833C04, written at 00530FAF and read at 0053108E.
	turnUndeadCreate  uint32 // PE32 00833C08, read for each projectile at 00531375.
	turnUndeadDestroy uint32 // PE32 00833C0C, read during cleanup at 0053144C.
}

var _ [0x10]byte = [unsafe.Sizeof(durationObjectTypeCache{})]byte{}

func durationObjectTypes_833C00() *durationObjectTypeCache {
	return memmap.PtrT[durationObjectTypeCache](0x5D4594, durationObjectTypesOffset_833C00)
}

// GAME.EXE 0052F9DB indexes the live DWORD table by spell level.
func chainLightningTargetLimit_5C691C(level uint32) uint32 {
	return memmap.Uint32(0x587000, chainLightningTargetLimitsOffset_5C691C+uintptr(4*level))
}

type spellsDuration struct {
	s *Server
	*server.SpellsDuration
	moonglowVisuals       map[*server.DurSpell]*server.Object
	forceOfNatureCharges  map[*server.DurSpell]*server.Object
	manaBombCharges       map[*server.DurSpell]*server.Object
	chainLightningWeapons map[*server.DurSpell]*server.Object
	plasmaWeapons         map[*server.DurSpell]*server.Object
	plasmaSelection       server.SpellPlasmaSelection531920
	energyBoltSelection   server.SpellEnergyBoltSelection52EC60
	drainManaSelection    server.SpellDrainManaSelection52E610
	durationRayTargets    map[*server.DurSpell]*server.Object
	// A projectile may collide and disappear before the next E2E poll.
	forceOfNatureLaunches uint64
}

func (sp *spellsDuration) Init(s *Server) {
	sp.s = s
	sp.SpellsDuration = &s.Server.Spells.Dur
}

func (sp *spellsDuration) Free() {
	sp.moonglowVisuals = nil
	sp.forceOfNatureCharges = nil
	sp.manaBombCharges = nil
	sp.chainLightningWeapons = nil
	sp.plasmaWeapons = nil
	sp.plasmaSelection = server.SpellPlasmaSelection531920{}
	sp.energyBoltSelection = server.SpellEnergyBoltSelection52EC60{}
	sp.drainManaSelection = server.SpellDrainManaSelection52E610{}
	sp.durationRayTargets = nil
	sp.forceOfNatureLaunches = 0
}

func (sp *spellsDuration) destroyDurSpell(spl *server.DurSpell) {
	sp.SpellsDuration.SpellDurationDestroy4FEDA0(spl, server.SpellDurationDestroyRuntime4FEDA0{
		CallDestroy: sp.callDestroy4FEDA0,
		SetPlayerState: func(unit *server.Object, state server.PlayerState) {
			_ = setPlayerState_4FA020(unit, state)
		},
	})
	delete(sp.durationRayTargets, spl)
}

func (sp *spellsDuration) callDestroy4FEDA0(callback unsafe.Pointer, record *server.DurSpell) {
	if run, registered := durationSpells.destroy.Lookup(callback); registered {
		run(sp, record)
		return
	}
	callForeignDurationDestroy(callback, record)
}

func (sp *spellsDuration) process4FEEF0() {
	sp.SpellsDuration.SpellDurationProcess4FEEF0(server.SpellDurationProcessRuntime4FEEF0{
		Destroy:    sp.destroyDurSpell,
		CallUpdate: sp.callUpdate4FEEF0,
	})
}

func (sp *spellsDuration) callUpdate4FEEF0(callback unsafe.Pointer, record *server.DurSpell) int32 {
	if run, registered := durationSpells.update.Lookup(callback); registered {
		return run(sp, record)
	}
	return callForeignDuration("update", callback, record)
}

func (sp *spellsDuration) callCreate4FEBA0(callback unsafe.Pointer, record *server.DurSpell) int32 {
	if run, registered := durationSpells.create.Lookup(callback); registered {
		return run(sp, record)
	}
	return callForeignDuration("create", callback, record)
}

func (sp *spellsDuration) blinkRuntime530310() server.SpellBlinkRuntime530310 {
	world := sp.s.S()
	return server.SpellBlinkRuntime530310{
		QuestMode: func() bool { return noxflags.HasGame(noxflags.GameModeQuest) },
		CoopMode:  func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		Frame:     sp.s.Frame,
		TickRate:  world.TickRate,
		TeleportDelay: func(levelIndex uint32) float64 {
			return sp.s.Balance.FloatInd("TeleportDelay", int(int32(levelIndex)))
		},
		Waypoint:        world.SelectTeleportWaypoint_579F00,
		PlayerStart:     sp.s.findPlayerStartPosition_4F7AB0,
		RandomReachable: world.RandomReachablePointAround,
		NewObject:       world.NewObjectByTypeID,
		WakeType:        &durationObjectTypes_833C00().teleportWake,
		LookupType:      func(name string) uint32 { return uint32(world.Types.IndByID(name)) },
		NewTypedObject:  func(kind uint32) *server.Object { return world.NewObjectByTypeInd(int(int32(kind))) },
		CreateAt: func(object, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(object, owner, point)
		},
		SendPointFX: world.SendPointFX_522FF0,
		CastSound: func(id spell.ID) sound.ID {
			return world.Spells.DefByInd(id).GetCastSound()
		},
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			sp.s.Audio.EventObj(id, obj, kind, code)
		},
		Teleport:    legacy.TeleportToMB4E7190,
		Attribution: legacy.RecordPlayerAttribution_4E7540,
	}
}

func (sp *spellsDuration) swapRuntime530CA0() server.SpellSwapRuntime530CA0 {
	world := sp.s.S()
	return server.SpellSwapRuntime530CA0{
		CoopMode: func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		Frame:    sp.s.Frame,
		TeleportDelay: func(levelIndex uint32) float64 {
			return sp.s.Balance.FloatInd("TeleportDelay", int(int32(levelIndex)))
		},
		CanInteract: func(caster, target *server.Object) bool {
			return world.CanInteract(caster, target, 0)
		},
		InformNoLOS: func(caster *server.Object) {
			world.NetPriMsgToPlayer(caster, "ExecDur.c:NeedClearLOSForSwap", 0)
		},
		SendPointFX: world.SendPointFX_522FF0,
		CastSound: func(id spell.ID) sound.ID {
			return world.Spells.DefByInd(id).GetCastSound()
		},
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			sp.s.Audio.EventObj(id, obj, kind, code)
		},
		Teleport:    legacy.TeleportToMB4E7190,
		Attribution: legacy.RecordPlayerAttribution_4E7540,
	}
}

func (sp *spellsDuration) teleportToTargetRuntime530A30() server.SpellTeleportToTargetRuntime530A30 {
	world := sp.s.S()
	return server.SpellTeleportToTargetRuntime530A30{
		CoopMode: func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		Frame:    sp.s.Frame,
		TickRate: world.TickRate,
		TeleportDelay: func(levelIndex uint32) float64 {
			return sp.s.Balance.FloatInd("TeleportDelay", int(int32(levelIndex)))
		},
		TileBlocksTeleport: legacy.MapTileBlocksTeleport411A90,
		TraceRay9:          world.MapTraceRayThroughNearbyWindows_5374B0,
		LookupUnseenTarget: func() string {
			return world.Strings().GetStringInFile("UnseenTarget", "C:\\NoxPost\\src\\Server\\Magic\\Spell\\ExecDur.c")
		},
		SendUnseenTarget: func(target *server.Object, message string) {
			legacy.Nox_xxx_netSendLineMessage_4D9EB0(target, message)
		},
		InformNoLOS: func(data *server.PlayerUpdateData) {
			if data.Player == nil {
				return
			}
			world.NetInformTextMsg(data.Player.PlayerIndex(), 0, 2)
		},
		Wake:      sp.s.SpellTeleportCreateWake530560,
		NewObject: world.NewObjectByTypeID,
		CreateAt: func(object, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(object, owner, point)
		},
		SendPointFX: world.SendPointFX_522FF0,
		CastSound: func(id spell.ID) sound.ID {
			return world.Spells.DefByInd(id).GetCastSound()
		},
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			sp.s.Audio.EventObj(id, obj, kind, code)
		},
		Teleport:    legacy.TeleportToMB4E7190,
		Attribution: legacy.RecordPlayerAttribution_4E7540,
	}
}

func (sp *spellsDuration) teleportPopRuntime530820() server.SpellTeleportPopRuntime530820 {
	world := sp.s.S()
	return server.SpellTeleportPopRuntime530820{
		CoopMode: func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		Frame:    sp.s.Frame,
		TickRate: world.TickRate,
		TeleportDelay: func(levelIndex uint32) float64 {
			return sp.s.Balance.FloatInd("TeleportDelay", int(int32(levelIndex)))
		},
		RandomIndex: func() int { return world.Rand.Logic.IntClamp(0, 3) },
		NewObject:   world.NewObjectByTypeID,
		CreateAt: func(object, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(object, owner, point)
		},
		Wake:        sp.s.SpellTeleportCreateWake530560,
		SendPointFX: world.SendPointFX_522FF0,
		CastSound: func(id spell.ID) sound.ID {
			return world.Spells.DefByInd(id).GetCastSound()
		},
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			sp.s.Audio.EventObj(id, obj, kind, code)
		},
		Teleport:      legacy.TeleportToMBPoint4E7190,
		DelayedDelete: sp.s.DelayedDelete,
		Attribution:   legacy.RecordPlayerAttribution_4E7540,
	}
}

func (sp *spellsDuration) teleportToMarkRuntime5305D0() server.SpellTeleportToMarkRuntime5305D0 {
	world := sp.s.S()
	return server.SpellTeleportToMarkRuntime5305D0{
		CoopMode: func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		Frame:    sp.s.Frame,
		TickRate: world.TickRate,
		TeleportDelay: func(levelIndex uint32) float64 {
			return sp.s.Balance.FloatInd("TeleportDelay", int(int32(levelIndex)))
		},
		NewObject: world.NewObjectByTypeID,
		CreateAt: func(object, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(object, owner, point)
		},
		Wake:        sp.s.SpellTeleportCreateWake530560,
		SendPointFX: world.SendPointFX_522FF0,
		OnSound: func(id spell.ID) sound.ID {
			return world.Spells.DefByInd(id).GetOnSound()
		},
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			sp.s.Audio.EventObj(id, obj, kind, code)
		},
		Teleport:      legacy.TeleportToMBPoint4E7190,
		DelayedDelete: sp.s.DelayedDelete,
		Attribution:   legacy.RecordPlayerAttribution_4E7540,
	}
}

func (sp *spellsDuration) turnUndeadRuntime531310() server.SpellTurnUndeadRuntime531310 {
	world := sp.s.S()
	objectTypes := durationObjectTypes_833C00()
	return server.SpellTurnUndeadRuntime531310{
		KillPoints: func(levelIndex uint32) float64 {
			return sp.s.Balance.FloatInd("TurnUndeadKillPoints", int(int32(levelIndex)))
		},
		CreateType:  &objectTypes.turnUndeadCreate,
		DestroyType: &objectTypes.turnUndeadDestroy,
		NewObject: func(kind uint32) *server.Object {
			return world.NewObjectByTypeInd(int(int32(kind)))
		},
		CreateAt: func(object, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(object, owner, point)
		},
		SendPointFX: func(effect netmsg.Op, point types.Pointf) {
			world.SendPointFX_522FF0(effect, point)
		},
		FirstObject:   world.Objs.First,
		TypeInd:       world.Types.IndByID,
		DelayedDelete: sp.s.DelayedDelete,
	}
}

func (sp *spellsDuration) forceOfNatureRuntime52EF30() server.SpellForceOfNatureRuntime52EF30 {
	return server.SpellForceOfNatureRuntime52EF30{
		NewObject: sp.s.S().NewObjectByTypeID,
		CreateAt: func(object, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(object, owner, point)
			if int(object.TypeInd) == sp.s.S().Types.DeathBallID() {
				sp.forceOfNatureLaunches++
			}
		},
		DelayedDelete: sp.s.DelayedDelete,
		LoadCharge: func(record *server.DurSpell) *server.Object {
			return sp.forceOfNatureCharges[record]
		},
		StoreCharge: func(record *server.DurSpell, charge *server.Object) {
			if charge == nil {
				delete(sp.forceOfNatureCharges, record)
				return
			}
			if sp.forceOfNatureCharges == nil {
				sp.forceOfNatureCharges = make(map[*server.DurSpell]*server.Object)
			}
			sp.forceOfNatureCharges[record] = charge
		},
		CurrentFrame: sp.s.Frame,
		TraceRay:     sp.s.S().MapTraceRay,
		SetPlayerState: func(unit *server.Object, state server.PlayerState) {
			_ = setPlayerState_4FA020(unit, state)
		},
		EventObj: func(unit *server.Object) {
			sp.s.Audio.EventObj(sound.ID(38), unit, 0, 0)
		},
	}
}

func (sp *spellsDuration) moonglowRuntime531A00() server.SpellMoonglowRuntime531A00 {
	return server.SpellMoonglowRuntime531A00{
		EnchantmentDuration: func() float64 {
			return sp.s.Balance.Float("MoonglowEnchantmentDuration")
		},
		NewObject: sp.s.S().NewObjectByTypeID,
		CreateAt: func(visual, target *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(visual, target, point)
		},
		ApplyBuff: func(target *server.Object, buff server.EnchantID, duration int16, power int8) {
			legacy.Nox_xxx_buffApplyTo_4FF380(target, buff, int(duration), int(power))
		},
		BuffOff:       legacy.Nox_xxx_spellBuffOff_4FF5B0,
		DelayedDelete: sp.s.DelayedDelete,
		LoadVisual: func(record *server.DurSpell) *server.Object {
			return sp.moonglowVisuals[record]
		},
		StoreVisual: func(record *server.DurSpell, visual *server.Object) {
			if visual == nil {
				delete(sp.moonglowVisuals, record)
				return
			}
			if sp.moonglowVisuals == nil {
				sp.moonglowVisuals = make(map[*server.DurSpell]*server.Object)
			}
			sp.moonglowVisuals[record] = visual
		},
	}
}

func (sp *spellsDuration) manaBombRuntime530F90() server.SpellManaBombRuntime530F90 {
	world := sp.s.S()
	return server.SpellManaBombRuntime530F90{
		LoadTypeID: func() uint32 {
			return durationObjectTypes_833C00().manaBombCharge
		},
		StoreTypeID: func(id uint32) {
			durationObjectTypes_833C00().manaBombCharge = id
		},
		NameID: func(name string) uint32 { return uint32(world.Types.IndByID(name)) },
		AllocateCharge: func(id uint32) *server.Object {
			return world.NewObjectByTypeInd(int(int32(id)))
		},
		Frame:    sp.s.Frame,
		TickRate: world.TickRate,
		Balance: func(key string) float32 {
			return float32(sp.s.Balance.Float(key))
		},
		BalanceLevel: func(key string, level uint32) float32 {
			return float32(sp.s.Balance.FloatInd(key, int(int32(level))))
		},
		CreateAt: func(charge, owner *server.Object, point types.Pointf) {
			sp.s.CreateObjectAt(charge, owner, point)
		},
		LoadCharge: func(record *server.DurSpell) *server.Object {
			return sp.manaBombCharges[record]
		},
		StoreCharge: func(record *server.DurSpell, charge *server.Object) {
			if charge == nil {
				delete(sp.manaBombCharges, record)
				return
			}
			if sp.manaBombCharges == nil {
				sp.manaBombCharges = make(map[*server.DurSpell]*server.Object)
			}
			sp.manaBombCharges[record] = charge
		},
		DelayedDelete: sp.s.DelayedDelete,
		ApplyBuff: func(caster *server.Object, buff server.EnchantID, duration int16, power int8) {
			legacy.Nox_xxx_buffApplyTo_4FF380(caster, buff, int(duration), int(power))
		},
		BuffOff: legacy.Nox_xxx_spellBuffOff_4FF5B0,
		BeginDamage: func() {
			setWallDamageEnabled_4E25A0(1)
		},
		DamageAround: func(pos types.Pointf, outer, inner float32, damage int, caster *server.Object) {
			sp.s.MapDamageUnitsAroundNative4E25B0(&pos, outer, inner, int32(damage), object.DamageType(15), caster, nil)
		},
		Earthquake: world.Nox_xxx_earthquakeSend_4D9110,
		PointFX:    world.SendPointFX_522FF0,
		Audio: func(caster *server.Object) {
			sp.s.Audio.EventObj(sound.ID(81), caster, 0, 0)
		},
		ManaSub: func(caster *server.Object, amount int32) {
			legacy.Nox_xxx_playerManaSub_4EEBF0(caster, int(amount))
		},
	}
}

func (sp *spellsDuration) chainLightningRuntime52F820() server.SpellChainLightningRuntime52F820 {
	world := sp.s.S()
	return server.SpellChainLightningRuntime52F820{
		Frame:    sp.s.Frame,
		TickRate: world.TickRate,
		Balance: func(key string) float32 {
			return float32(sp.s.Balance.Float(key))
		},
		TargetLimit:        chainLightningTargetLimit_5C691C,
		ObjectsInCirclePtr: world.Map.EachObjInCirclePtr517F90,
		CanInteract: func(source, target *server.Object) bool {
			return world.CanInteract(source, target, 0)
		},
		IsEnemy:       world.IsEnemyTo,
		TraceRay:      world.MapTraceRay,
		PositionDelta: world.PositionDelta4FEA70,
		CancelSpell: func(id int32, caster *server.Object) {
			world.Spells.Dur.SpellCancelDurSpell4FEB10(id, caster)
		},
		FreeDuration: world.Spells.Dur.FreeRecursive,
		PrependRay:   world.Spells.Dur.PrependChainLightningRay_52FFD0,
		StartRay:     world.NetStartDurationRaySpell,
		StopRay:      world.NetStopRaySpell,
		PointFX: func(code uint8, pos types.Pointf) {
			world.SendPointFX_522FF0(netmsg.Op(code), pos)
		},
		Damage: func(target, caster *server.Object, amount int32) {
			target.CallDamage(caster, nil, int(amount), object.DamageAirborneElectric)
		},
		Audio: func(id uint16, target *server.Object) {
			sp.s.Audio.EventObj(sound.ID(id), target, 0, 0)
		},
		CastSound: func() uint16 {
			return uint16(world.Spells.DefByInd(spell.SPELL_CHAIN_LIGHTNING).GetCastSound())
		},
		SetPlayerState: func(caster *server.Object, state server.PlayerState) {
			_ = setPlayerState_4FA020(caster, state)
		},
		ManaSub: func(caster *server.Object, amount int32) {
			legacy.Nox_xxx_playerManaSub_4EEBF0(caster, int(amount))
		},
		ReportCharges: func(caster, wand *server.Object, charge, maxCharge uint8) {
			legacy.Nox_xxx_netReportCharges_4D82B0(caster.UpdateDataPlayer().Player.PlayerInd, wand, charge, maxCharge)
		},
		LoadWeapon: func(record *server.DurSpell) *server.Object {
			return sp.chainLightningWeapons[record]
		},
		StoreWeapon: func(record *server.DurSpell, wand *server.Object) {
			if wand == nil {
				delete(sp.chainLightningWeapons, record)
				return
			}
			if sp.chainLightningWeapons == nil {
				sp.chainLightningWeapons = make(map[*server.DurSpell]*server.Object)
			}
			sp.chainLightningWeapons[record] = wand
		},
	}
}

func (sp *spellsDuration) energyBoltRuntime52E820() server.SpellEnergyBoltRuntime52E820 {
	world := sp.s.S()
	return server.SpellEnergyBoltRuntime52E820{
		Frame:     sp.s.Frame,
		TickRate:  world.TickRate,
		Balance64: sp.s.Balance.Float,
		Balance: func(key string) float32 {
			return float32(sp.s.Balance.Float(key))
		},
		BalanceLevel: func(key string, level uint32) float32 {
			return float32(sp.s.Balance.FloatInd(key, int(int32(level))))
		},
		BalanceLevel64: func(key string, level uint32) float64 {
			return sp.s.Balance.FloatInd(key, int(int32(level)))
		},
		RoundTowardZero: true,
		Selection:       &sp.energyBoltSelection,
		Distance:        server.ObjectDistance4E6C00,
		ObjectsInCircle: world.EachChainLightningObject52F8A0,
		CanInteract: func(source, target *server.Object) bool {
			return world.CanInteract(source, target, 0)
		},
		IsEnemy: world.IsEnemyTo,
		InFront: func(source, target *server.Object) bool {
			return legacy.Nox_server_testTwoPointsAndDirection_4E6E50(source.WorldPosition, int16(source.FacingDirection), target.WorldPosition)&1 != 0
		},
		PositionDelta: world.PositionDelta4FEA70,
		CancelSpell: func(id int32, caster *server.Object) {
			world.Spells.Dur.SpellCancelDurSpell4FEB10(id, caster)
		},
		StartRay: world.NetStartDurationRaySpell,
		StopRay:  world.NetStopRaySpell,
		PointFX: func(code uint8, pos types.Pointf) {
			world.SendPointFX_522FF0(netmsg.Op(code), pos)
		},
		Damage: func(target, caster *server.Object, amount int32) {
			target.CallDamage(caster, nil, int(amount), object.DamageAirborneElectric)
		},
		Audio: func(id uint16, target *server.Object) {
			sp.s.Audio.EventObj(sound.ID(id), target, 0, 0)
		},
		CastSound: func() uint16 {
			return uint16(world.Spells.DefByInd(spell.SPELL_LIGHTNING).GetCastSound())
		},
		SetPlayerState: func(caster *server.Object, state server.PlayerState) {
			_ = setPlayerState_4FA020(caster, state)
		},
		ManaSub: func(caster *server.Object, amount int32) {
			legacy.Nox_xxx_playerManaSub_4EEBF0(caster, int(amount))
		},
		LoadRayTarget: func(record *server.DurSpell) *server.Object {
			return sp.durationRayTargets[record]
		},
		StoreRayTarget: func(record *server.DurSpell, target *server.Object) {
			if target == nil {
				delete(sp.durationRayTargets, record)
				return
			}
			if sp.durationRayTargets == nil {
				sp.durationRayTargets = make(map[*server.DurSpell]*server.Object)
			}
			sp.durationRayTargets[record] = target
		},
	}
}

func (sp *spellsDuration) drainManaRuntime52E210() server.SpellDrainManaRuntime52E210 {
	world := sp.s.S()
	return server.SpellDrainManaRuntime52E210{
		Frame:     sp.s.Frame,
		TickRate:  world.TickRate,
		Balance64: sp.s.Balance.Float,
		Balance: func(key string) float32 {
			return float32(sp.s.Balance.Float(key))
		},
		BalanceLevel: func(key string, level uint32) float32 {
			return float32(sp.s.Balance.FloatInd(key, int(int32(level))))
		},
		BalanceLevel64: func(key string, level uint32) float64 {
			return sp.s.Balance.FloatInd(key, int(int32(level)))
		},
		Selection:       &sp.drainManaSelection,
		RoundTowardZero: true,
		ObjectsInCircle: world.EachChainLightningObject52F8A0,
		IsEnemy:         world.IsEnemyTo,
		SameTeam:        server.UnitsHaveSameTeam4EC520,
		TraceRay:        world.MapTraceRay,
		PositionDelta:   world.PositionDelta4FEA70,
		QuestMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		QuestManaScale: func(caster *server.Object) float32 {
			return world.Players.ClassStatsMult(caster.UpdateDataPlayer().Player.PlayerClass()).Mana
		},
		AddMana: func(caster *server.Object, amount int16) {
			legacy.Nox_xxx_playerManaAdd_4EEB80(caster, int(amount))
		},
		AddMana32: func(caster *server.Object, amount int32) {
			legacy.Nox_xxx_playerManaAddFull4EEB80(caster, amount)
		},
		SubMana: func(target *server.Object, amount int32) {
			legacy.Nox_xxx_playerManaSub_4EEBF0(target, int(amount))
		},
		StartRay: world.NetStartDurationRaySpell,
		StopRay:  world.NetStopRaySpell,
		Audio: func(id uint16, target *server.Object) {
			sp.s.Audio.EventObj(sound.ID(id), target, 0, 0)
		},
		LoadRayTarget: func(record *server.DurSpell) *server.Object {
			return sp.durationRayTargets[record]
		},
		StoreRayTarget: func(record *server.DurSpell, target *server.Object) {
			if target == nil {
				delete(sp.durationRayTargets, record)
				return
			}
			if sp.durationRayTargets == nil {
				sp.durationRayTargets = make(map[*server.DurSpell]*server.Object)
			}
			sp.durationRayTargets[record] = target
		},
	}
}

func ovalShieldRuntime531490() server.SpellOvalShieldRuntime531490 {
	return server.SpellOvalShieldRuntime531490{
		ApplyBuff: func(target *server.Object, buff int32, duration int16, power int8) {
			legacy.Nox_xxx_buffApplyTo_4FF380(target, server.EnchantID(buff), int(duration), int(power))
		},
		BuffOff: func(target *server.Object, buff int32) {
			legacy.Nox_xxx_spellBuffOff_4FF5B0(target, server.EnchantID(buff))
		},
	}
}

func (sp *spellsDuration) New(spellID spell.ID, source, caster, castingObject *server.Object, arg *server.SpellAcceptArg, level int, create, update, destroy unsafe.Pointer, durationFrames uint32) bool {
	return sp.SpellsDuration.SpellDurationCreate4FEBA0(
		int32(spellID),
		source,
		caster,
		castingObject,
		arg,
		int32(level),
		create,
		update,
		destroy,
		durationFrames,
		server.SpellDurationCreateRuntime4FEBA0{
			DestroySpell: sp.destroyDurSpell,
			CallCreate:   sp.callCreate4FEBA0,
			AudioEvent: func(id sound.ID, object *server.Object, kind int, code uint32) {
				sp.s.Audio.EventObj(id, object, kind, code)
			},
		},
	) != 0
}

// SpellDurationCreate4FEBA0 is the legacy C ABI bridge for GAME.EXE
// 004FEBA0. Pointer arguments remain native-width, while the duration is converted
// from its signed C dword by bit pattern before the original wrapping frame
// addition is performed by the server model.
func (s *Server) SpellDurationCreate4FEBA0(
	spellID int32,
	source, caster, castingObject *server.Object,
	arg *server.SpellAcceptArg,
	level int32,
	create, update, destroy unsafe.Pointer,
	durationFrames int32,
) int32 {
	return spellAcceptBool4FD400(s.spells.duration.New(
		spell.ID(spellID),
		source,
		caster,
		castingObject,
		arg,
		int(level),
		create,
		update,
		destroy,
		uint32(durationFrames),
	))
}
