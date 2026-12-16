package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

const (
	monsterGeneratorDamageRecentFrames4E27D0 = uint32(20)
	monsterGeneratorDamageFXPeriod4E27D0     = uint32(30)
	monsterGeneratorDamageFXOpcode4E27D0     = byte(0xf0)
	monsterGeneratorDamageFXSubtype4E27D0    = byte(26)
	monsterGeneratorDamageSound4E27D0        = int32(1001)
	monsterGeneratorDamageStatusMid4E27D0    = uint32(0x100)
	monsterGeneratorDamageStatusLow4E27D0    = uint32(0x200)

	monsterGeneratorDamageEpsilonBits4E27D0  = uint32(0x3c23d70a)
	monsterGeneratorDamageThirdBits4E27D0    = uint32(0x3eaa7efa)
	monsterGeneratorDamageTwoThirdBits4E27D0 = uint32(0x3f2a7efa)
)

// MonsterGeneratorDamageNativeRuntime4E27D0 retains the external services of
// the raw entry. The default damage result keeps its complete signed dword.
type MonsterGeneratorDamageNativeRuntime4E27D0 struct {
	Frame       func() uint32
	PointFX     func(byte, byte, *types.Pointf)
	Audio       func(int32, *Object)
	GetHP       func(*Object) uint16
	Default     func(*Object, *Object, *Object, int32, int32) int32
	Script      func(*ScriptCallback, *Object, *Object, ScriptEventType)
	SetStatus   func(*Object, uint32)
	UnsetStatus func(*Object, uint32)
}

// SendMonsterGeneratorDamagePointFX4E27D0 sends the original six-byte effect
// and uses the source position for visibility filtering.
func (s *Server) SendMonsterGeneratorDamagePointFX4E27D0(op, subtype byte, point *types.Pointf) {
	packet := monsterGeneratorDamagePointFXPacket523150(op, subtype, *point)
	s.QueuePointFXForVisiblePlayers_523030(*point, packet[:])
}

func monsterGeneratorNativeNormalize509F20(point *types.Pointf) {
	y, x := point.Y, point.X
	xSquared := objectForceMul53_52DF80(float64(x), float64(x))
	ySquared := objectForceMul53_52DF80(float64(y), float64(y))
	length := monsterMoveForceSqrtChop53_50D50C(objectForceAdd53_52DF80(ySquared, xSquared))
	length32 := experienceSpill32TowardZero(length)
	point.X = experienceSpill32TowardZero(objectForceDiv53_52DF80(float64(point.X), float64(length32)))
	point.Y = experienceSpill32TowardZero(objectForceDiv53_52DF80(float64(point.Y), float64(length32)))
}

func monsterGeneratorNativeThreshold4E27D0(maximum uint16, factor uint32) int32 {
	value := experienceSpill32TowardZero(objectForceMul53_52DF80(float64(maximum), float64(math.Float32frombits(factor))))
	return int32(value)
}

// MonsterGeneratorDamageNative4E27D0 caches the entry-time update record,
// preserves live health/status reloads across services, and uses gameplay
// PC53/ToZero for each original operation, binary32 spill and conversion.
func MonsterGeneratorDamageNative4E27D0(unit, source, weapon *Object, damage, typ int32, rt MonsterGeneratorDamageNativeRuntime4E27D0) int32 {
	const inactive = object.FlagDead | object.FlagDestroyed
	flags := unit.ObjFlags
	update := (*MonsterGenUpdateData)(unit.UpdateData)
	if flags&inactive != 0 {
		return 0
	}
	frame := rt.Frame()
	if frame-unit.DamageFrame > monsterGeneratorDamageRecentFrames4E27D0 || frame%monsterGeneratorDamageFXPeriod4E27D0 == 0 {
		if weapon == nil {
			rt.PointFX(monsterGeneratorDamageFXOpcode4E27D0, monsterGeneratorDamageFXSubtype4E27D0, &unit.WorldPosition)
		} else {
			epsilon := float64(math.Float32frombits(monsterGeneratorDamageEpsilonBits4E27D0))
			var point types.Pointf
			point.X = experienceSpill32TowardZero(objectForceAdd53_52DF80(
				objectForceSub53_52DF80(float64(weapon.WorldPosition.X), objectForceMemory32_52DF80(unit.WorldPosition.X)), epsilon))
			point.Y = experienceSpill32TowardZero(objectForceAdd53_52DF80(
				objectForceSub53_52DF80(float64(weapon.WorldPosition.Y), objectForceMemory32_52DF80(unit.WorldPosition.Y)), epsilon))
			monsterGeneratorNativeNormalize509F20(&point)
			point.X = experienceSpill32TowardZero(objectForceAdd53_52DF80(
				objectForceMul53_52DF80(float64(point.X), 22), objectForceMemory32_52DF80(unit.WorldPosition.X)))
			point.Y = experienceSpill32TowardZero(objectForceAdd53_52DF80(
				objectForceMul53_52DF80(float64(point.Y), 22), objectForceMemory32_52DF80(unit.WorldPosition.Y)))
			rt.PointFX(monsterGeneratorDamageFXOpcode4E27D0, monsterGeneratorDamageFXSubtype4E27D0, &point)
		}
		rt.Audio(monsterGeneratorDamageSound4E27D0, unit)
	}
	oldHP := rt.GetHP(unit)
	result := rt.Default(unit, source, weapon, damage, typ)
	if rt.GetHP(unit) < oldHP {
		// The original three-argument script service is bound to the existing
		// native event API, which explicitly supplies GeneratorDamage (23).
		rt.Script((*ScriptCallback)(unsafe.Pointer(&update.ScriptDamageFlags)), source, unit, NoxEventGeneratorDamage)
	}
	if unit.ObjFlags&inactive != 0 {
		return result
	}
	health := unit.HealthData
	maximum, current := health.Max, health.Cur
	if int32(current) <= monsterGeneratorNativeThreshold4E27D0(maximum, monsterGeneratorDamageThirdBits4E27D0) {
		if unit.XStatusFlags&monsterGeneratorDamageStatusMid4E27D0 != 0 {
			rt.UnsetStatus(unit, monsterGeneratorDamageStatusMid4E27D0)
		}
		if unit.XStatusFlags&monsterGeneratorDamageStatusLow4E27D0 == 0 {
			rt.SetStatus(unit, monsterGeneratorDamageStatusLow4E27D0)
		}
	} else if int32(current) <= monsterGeneratorNativeThreshold4E27D0(unit.HealthData.Max, monsterGeneratorDamageTwoThirdBits4E27D0) && unit.XStatusFlags&monsterGeneratorDamageStatusMid4E27D0 == 0 {
		rt.SetStatus(unit, monsterGeneratorDamageStatusMid4E27D0)
	}
	return result
}
