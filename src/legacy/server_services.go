package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

type Server interface {
	S() *server.Server
	NetUpdateObjectSpecialNative527E50(recipient, unit *server.Object) bool
	ObjectDispatchRuntimeNative519410() server.ObjectDispatchNativeRuntime519410
	PlayerObjectSendRuntimeNative518C30() server.PlayerObjectSendRuntime518C30
	BasicObjectSendRuntimeNative5187E0() server.BasicObjectSendRuntime5187E0
	ObjectSpecialRuntimeNative527E50() server.ObjectSpecialRuntime527E50
	SetUpdateFunc2(fnc func() bool)
	ResetFrameClock_416D40()
	ServerPort() int
	StartMatchCountdownOverride_40A2A0(seconds int, noticeKey strman.ID)
	SwitchMap(name string)
	MatchCountdownOverrideActive_40A300() bool
	SetGameModeTimeLimitMinutes_40A040(modeFlags int, minutes int)
	CreateObjectAt(obj, owner server.Obj, pt types.Pointf)
	Nox_xxx_mapDamageUnitsAround(center types.Pointf, outerRadius, innerRadius float32, damage int, damageType object.DamageType, source *server.Object, excluded server.Obj, damageWalls bool)
	ResetMapStaging_5028E0()
	FreeMapStaging_503F40()
	ObjectDeleteLast(obj *server.Object)
	ObjectsAddPending()
	FinalizeDeletingObjects()
	ResetTeamScores_417D00() int
	TeamsRemoveActive(notifyReset bool) int
	TeamRemove(t *server.Team, netUpd bool)
	DelayedDelete(obj *server.Object)
	PublishStagedMapGroups_504720(deltaX, deltaY uint32) int32
	PublishStagedMapGroupsInWorld_504720(deltaX, deltaY uint32) int32
	ApplyForce(obj *server.Object, vec types.Pointf, force float64)
	PlayerSpell(u *server.Object)
	PlayerIncrementElimDeath4D8D40(obj *server.Object)
	Nox_xxx_orderUnitLocal_500C70(owner ntype.PlayerInd, orderType uint32) int
	PlayerPhonemeBroadcast4FC960(source *server.Object, phoneme int8) int32
	Nox_script_event_playerLeave(pl *server.Player)
	NoxScriptC() NoxScript
	SpellAccept4FD400(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int32) int32
	Nox_xxx_spellAccept4FD400(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) bool
	SpellDurationCreate4FEBA0(spellID int32, source, caster, castingObject *server.Object, arg *server.SpellAcceptArg, level int32, create, update, destroy unsafe.Pointer, durationFrames int32) int32
	SpellSwapCreate530CA0(record *server.DurSpell) int32
	SpellSwapUpdate530D30(record *server.DurSpell) int32
	SpellBlinkCreate530310(record *server.DurSpell) int32
	SpellBlinkUpdate530380(record *server.DurSpell) int32
	SpellTeleportToTargetCreate530A30(record *server.DurSpell) int32
	SpellTeleportToTargetUpdate530B70(record *server.DurSpell) int32
	SpellTeleportPopCreate530820(record *server.DurSpell) int32
	SpellTeleportPopUpdate530880(record *server.DurSpell) int32
	SpellTeleportToMarkCreate5305D0(record *server.DurSpell) int32
	SpellTeleportToMarkUpdate530650(record *server.DurSpell) int32
	SpellMoonglowCreate531A00(record *server.DurSpell) int32
	SpellMoonglowDestroy531AF0(record *server.DurSpell)
	SpellTurnUndeadCreate531310(record *server.DurSpell) int32
	SpellTurnUndeadDestroy531420(record *server.DurSpell)
	SpellOvalShieldCreate531490(record *server.DurSpell) int32
	SpellOvalShieldUpdate5314F0(record *server.DurSpell) int32
	SpellOvalShieldDestroy531560(record *server.DurSpell)
	SpellPlasmaCreate531580(record *server.DurSpell) int32
	SpellPlasmaUpdate531600(record *server.DurSpell) int32
	SpellPlasmaDestroy5319E0(record *server.DurSpell)
	SpellEnergyBoltCreate52E820(record *server.DurSpell) int32
	SpellEnergyBoltUpdate52E850(record *server.DurSpell) int32
	SpellDrainManaUpdate52E210(record *server.DurSpell) int32
	SpellFirewalkUpdate52ED40(record *server.DurSpell) int32
	SpellGreaterHealCreate52F220(record *server.DurSpell) int32
	SpellGreaterHealUpdate52F2E0(record *server.DurSpell) int32
	SpellChannelLifeUpdate52F460(record *server.DurSpell) int32
	SpellForceOfNatureCreate52EF30(record *server.DurSpell) int32
	SpellForceOfNatureUpdate52EFD0(record *server.DurSpell) int32
	SpellForceOfNatureDestroy52F1D0(record *server.DurSpell)
	SpellManaBombCreate530F90(record *server.DurSpell) int32
	SpellManaBombUpdate5310C0(record *server.DurSpell) int32
	SpellManaBombDestroy531290(record *server.DurSpell)
	SpellTeleportCreateWake530560(target *server.Object, origin, destination *types.Pointf)
	SpellChainLightningCreate52F820(record *server.DurSpell) int32
	SpellChainLightningUpdate52F8A0(record *server.DurSpell) int32
	SpellChainLightningDestroy530100(record *server.DurSpell) uint8
	SpellGrantToPlayer4FB550(unit *server.Object, spellID, notify, shop, override int32) int32
	SpellBookInsert4FE340(unit *server.Object, sequence *int32, count, delay, targetMode int32) int32
	SpellGestureCancel4FE680(source *server.Object, radius float32)
	SpellPower4FE7B0(spellID spell.ID, caster *server.Object) int32
	UseSpellReward53F9E0(owner, item *server.Object) int32
	AbilityRewardServ4FB9C0(unit *server.Object, ability, rewardArg int32) int32
	UseAbilityReward53FAE0(owner, item *server.Object) int32
	AwardBeastGuide4FAE80(unit *server.Object, guide, notify int32) int32
	UseFieldGuide53F930(owner, item *server.Object) int32
	BuildRetreatPath_50CA00(path []types.Pointf, creature *server.Object, avoidPoint *types.Pointf) int
	SetDetailedCreaturePath_50D220(creature *server.Object, destination *types.Pointf)
	MonsterPolygonEnterNative421FF0(obj *server.Object)
	FindReachableWaypoint_50CB20(creature *server.Object, origin *types.Pointf) *server.Waypoint
	PathPositionWalkable_50B810(obj *server.Object, pos *types.Pointf) bool
	ShopCancelSessionNative510DC0(session *server.TradeSession) bool
	ClearQuestShopSessionNative510E20(playerIndex int) bool
	ClearMagicWallRecipientBits_4FF990(recipientMask uint32)
	DamageWallsInArea_534FC0(rect image.Rectangle, pos types.Pointf, rad float32, dmg int, dtyp object.DamageType, who *server.Object) bool
	DamageWallsInAreaNative_534FC0(bounds *ntype.MapRegionBounds, origin *types.Pointf, radius float32, damage int32, damageType object.DamageType, source *server.Object) bool
	DamageWallAt_534BC0(gx, gy int, dmg int, dtyp object.DamageType, who *server.Object) int
	SendWallAndDoorState_4DF1E0(recipient int)
}

var (
	GetServer func() Server
)

func serverHostInWorld(world *server.Server) Server {
	if world != nil {
		if host, ok := world.ExtServer.(Server); ok {
			return host
		}
	}
	if GetServer != nil {
		if host := GetServer(); world == nil || host != nil && host.S() == world {
			return host
		}
	}
	return nil
}

type NoxScript interface {
	noxscript.VM
	ActResolveObjs()
	ScriptToObject(scriptHandle int) *server.Object
	ScriptCallback(b *server.ScriptCallback, caller, trigger *server.Object, eventCode server.ScriptEventType) unsafe.Pointer
}

var PlatformTicks func() uint64

var gameFPSHook = func() uint32 { return GetServer().S().TickRate() }
var gameFrameHook = func() uint32 { return GetServer().S().Frame() }

func commonRandomInt(minimum, maximum int32) int32 {
	return GetServer().S().RandomInt415FA0(minimum, maximum)
}

// commonRandomIntMinMax uses the cosmetic table cursor at GAME.EXE 0062EFD4.
// The original range sampler has PE32 file offset 0x015FF0.
func commonRandomIntMinMax(min, max int32) int32 {
	return int32(GetServer().S().Rand.Other.Int(int(min), int(max)))
}
