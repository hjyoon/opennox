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

// GolemDeathIndex549E90 is the actual extracted C cache shared by ordinary
// Golem callbacks. The old blob address is separate, retired scalar storage.
func GolemDeathIndex549E90() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.dword_5d4594_2491580))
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

func Sub_51B810(obj *server.Object) {
	server.IntegrateObjectMotion51B810(obj)
}

func Nox_xxx_updateFallLogic_51B870(obj *server.Object) {
	server.UpdateObjectFall51B870(obj, objectFallRuntime51B870)
}

func Nox_xxx_checkWinkFlags_4F7DF0(a1 *server.Object) int {
	return int(winkGameBallReleaseCall4F7DF0(a1))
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

func playerDoScheduledSpellLegacy4FB0E0(unit, target *server.Object) int32 {
	s := GetServer().S()
	return s.PlayerDoScheduledSpell4FB0E0(unit, target, playerScheduledSpellRuntime4FB0E0(s))
}

func playerDoScheduledSpellQueueLegacy4FB1D0(unit, target *server.Object) int32 {
	s := GetServer().S()
	return s.PlayerDoScheduledSpellQueue4FB1D0(unit, target, playerScheduledSpellRuntime4FB0E0(s))
}

func Nox_xxx_playerDoSchedSpell_4FB0E0(a1 *server.Object, a2 *server.Object) {
	playerDoScheduledSpellLegacy4FB0E0(a1, a2)
}

func Nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1 *server.Object, a2 *server.Object) {
	playerDoScheduledSpellQueueLegacy4FB1D0(a1, a2)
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
			return s.MapTraceRay(from, to, server.MapTraceFlag1|server.MapTraceFlag3)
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

func Nox_xxx_plrReadVals_4EEDC0(obj *server.Object, a2 int) {
	playerReadValuesCall4EEDC0(obj, int32(a2))
}

func dropPlayerInventoryClassCall4EDD70() int32 {
	GetServer().S().DropPlayerInventoryClass4EDD70(
		server.DropPlayerInventoryClassRuntime4EDD70{
			Dispatch: objectDropDispatchCall4ED790,
		},
	)
	return 0
}

// Sub_4EDD70 preserves the existing Go call surface while bypassing the raw
// ABI32 C implementation.
func Sub_4EDD70() {
	_ = dropPlayerInventoryClassCall4EDD70()
}

func ReportPlayerVitalsThrottled528030(s *server.Server, unit *server.Object) int16 {
	return s.ReportPlayerVitalsThrottled528030(unit, func(recipient byte) {
		s.ReportPlayerHealthToTeam4D86E0(int(recipient))
	}, func(recipient byte, unit *server.Object) {
		NetReportManaNative4D8930(s, recipient, unit)
	})
}

// SkeletonDeathIndex54A310 is the extracted C DWORD shared with the ordinary
// monster callback. Its former blob slot is separate storage.
func SkeletonDeathIndex54A310() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.dword_5d4594_2491588))
}

// BoulderDeathIndex54E4B0 is the actual extracted C cache also shared by the
// ordinary Boulder dispatcher. It is distinct from the Golem debris cache.
func BoulderDeathIndex54E4B0() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.dword_5d4594_2491704))
}

func winkGameBallReleaseCall4F7DF0(player *server.Object) int32 {
	srv := GetServer()
	return srv.S().WinkGameBallRelease4F7DF0(
		player,
		server.WinkGameBallReleaseRuntime4F7DF0{
			ApplyForce: srv.ApplyForce,
			BallStatus: Sub_4E8290,
		},
	)
}
