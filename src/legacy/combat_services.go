package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

// GolemDeathIndex549E90 returns the shared Golem debris index.
func GolemDeathIndex549E90() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.golemDebrisIndex_834A50))
}

var objectFallRuntime51B870 = server.ObjectFallRuntime51B870{
	Raise: (*server.Object).Raise,
	Move: func(obj *server.Object, pos types.Pointf) {
		unitMovePoint4E7010(obj, &pos)
	},
	Enqueue: QueueObjectCollision_537610,
	LandingSound: func(obj *server.Object) {
		GetServer().S().Audio.EventObj(sound.SoundPlayerFallThud, obj, 0, 0)
	},
}

func IntegrateObjectMotion_51B810(obj *server.Object) {
	server.IntegrateObjectMotion51B810(obj)
}

func Nox_xxx_updateFallLogic_51B870(obj *server.Object) {
	server.UpdateObjectFall51B870(obj, objectFallRuntime51B870)
}

func ReleaseHeldGameBall_4F7DF0(carrier *server.Object) int {
	return int(releaseHeldGameBallCall4F7DF0(carrier))
}

func playerScheduledSpellRuntime4FB0E0(s *server.Server) server.PlayerScheduledSpellRuntime4FB0E0 {
	return server.PlayerScheduledSpellRuntime4FB0E0{
		InformText: func(index ntype.PlayerInd, code byte, value int) {
			s.NetInformTextMsg(index, code, value)
		},
		AudioEvent: func(id sound.ID, unit *server.Object, kind int, code uint32) {
			s.Audio.EventObj(id, unit, kind, code)
		},
		CastSpell: func(id spell.ID, unit *server.Object, arg *server.SpellAcceptArg) {
			Nox_xxx_castSpellByUser_4FDD20(int32(id), unit, arg)
		},
	}
}

func castOldestPreparedSpellLegacy4FB0E0(unit, target *server.Object) int32 {
	s := GetServer().S()
	return s.CastOldestPreparedSpell4FB0E0(unit, target, playerScheduledSpellRuntime4FB0E0(s))
}

func castNewestPreparedSpellLegacy4FB1D0(unit, target *server.Object) int32 {
	s := GetServer().S()
	return s.CastNewestPreparedSpell4FB1D0(unit, target, playerScheduledSpellRuntime4FB0E0(s))
}

func CastOldestPreparedSpell_4FB0E0(unit, target *server.Object) {
	castOldestPreparedSpellLegacy4FB0E0(unit, target)
}

func CastNewestPreparedSpell_4FB1D0(unit, target *server.Object) {
	castNewestPreparedSpellLegacy4FB1D0(unit, target)
}

func RemoveQuestPlayerState_4D79C0(unit *server.Object) {
	questPlayerStateRemove4D79C0(unit)
}

// PlayWeaponPickupSound_53A6C0 retains the material/class-specific pickup
// audio that AmmoPickup emits after scheduling deletion of the merged item.
func PlayWeaponPickupSound_53A6C0(owner, item *server.Object) {
	if owner != nil && item != nil {
		GetServer().S().WeaponPickupSound53A6C0(owner, item)
	}
}

var pixieCastRuntime540440 = func(srv Server) server.PixieCastRuntime540440 {
	s := srv.S()
	return server.PixieCastRuntime540440{
		PixieType: s.Types.PixieID,
		CountOwned: func(owner *server.Object, typeID int32) int32 {
			return int32(owner.CountSubOfType(typeID))
		},
		Desired: func(level int) float64 {
			return s.Balance.FloatInd("PixieCount", level)
		},
		RandomInt: s.Rand.Logic.IntClamp,
		Direction: func(direction uint8) types.Pointf {
			offset := 8 * uintptr(direction)
			return types.Ptf(memmap.Float32(0x587000, 194136+offset), memmap.Float32(0x587000, 194140+offset))
		},
		TraceRay: func(from, to types.Pointf) bool {
			return s.MapTraceRay(from, to, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows)
		},
		NewPixie: func() *server.Object {
			return s.NewObjectByTypeID("Pixie")
		},
		CreateAt: func(pixie, owner *server.Object, position types.Pointf) {
			srv.CreateObjectAt(pixie, owner, position)
		},
		FindTarget: func(pixie, owner *server.Object) *server.Object {
			return s.FindSpellProjectileTarget_540610(nil, pixie, things.SpellOffensive, 600, 0, owner)
		},
		Frame: s.Frame, TickRate: s.TickRate,
		PlayCastAudio: func(id spell.ID, caster *server.Object) {
			s.Audio.EventObj(s.Spells.DefByInd(id).GetCastSound(), caster, 0, 0)
		},
	}
}

func CastPixies540440(srv Server, id spell.ID, owner, caster *server.Object, level int) int {
	if owner == nil || caster == nil {
		return 0
	}
	return server.CastPixiesNative540440(id, owner, caster, level, pixieCastRuntime540440(srv))
}

func Nox_xxx_plrReadVals_4EEDC0(playerUnit *server.Object, rewardArg int) {
	playerReadValuesCall4EEDC0(playerUnit, int32(rewardArg))
}

func dropCarriedFlagsCall4EDD70() int32 {
	DropCarriedFlagsInWorld_4EDD70(GetServer())
	return 0
}

// DropCarriedFlags_4EDD70 dispatches drops for carried CTF flags.
func DropCarriedFlags_4EDD70() {
	_ = dropCarriedFlagsCall4EDD70()
}

// DropCarriedFlagsInWorld_4EDD70 drops flags carried in the outgoing world.
func DropCarriedFlagsInWorld_4EDD70(host Server) {
	host.S().DropCarriedFlags4EDD70(server.DropCarriedFlagsRuntime4EDD70{
		Dispatch: func(owner, item *server.Object, point *types.Pointf) int32 {
			return objectDropDispatchInServer4ED790(host, owner, item, point)
		},
	})
}

func ReportPlayerVitalsThrottled528030(s *server.Server, unit *server.Object) int16 {
	return s.ReportPlayerVitalsThrottled528030(unit, func(recipient byte) {
		s.ReportPlayerHealthToTeam4D86E0(int(recipient))
	}, func(recipient byte, unit *server.Object) {
		NetReportManaNative4D8930(s, recipient, unit)
	})
}

// SkeletonDeathIndex54A310 returns the shared Skeleton debris index.
func SkeletonDeathIndex54A310() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.skeletonDebrisIndex_834A58))
}

// BoulderDeathIndex54E4B0 returns the shared Boulder debris index.
func BoulderDeathIndex54E4B0() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.boulderDebrisIndex_834ACC))
}

func releaseHeldGameBallCall4F7DF0(player *server.Object) int32 {
	srv := GetServer()
	s := srv.S()
	return s.ReleaseHeldGameBall4F7DF0(
		player,
		server.ReleaseHeldGameBallRuntime4F7DF0{
			ApplyForce: srv.ApplyForce,
			BallStatus: gameBallStatusPublisher_4E8290(s),
		},
	)
}
