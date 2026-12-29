package server

import (
	"math"

	"github.com/opennox/libs/types"
)

// SpellEnergyBoltRuntime52E820 keeps the external services used by the
// Lightning duration callbacks separate from their native-width record logic.
type SpellEnergyBoltRuntime52E820 struct {
	Frame          func() uint32
	TickRate       func() uint32
	Balance        func(string) float32
	BalanceLevel   func(string, uint32) float32
	Balance64      func(string) float64
	BalanceLevel64 func(string, uint32) float64
	Distance       func(*Object, *Object) float64
	Selection      *SpellEnergyBoltSelection52EC60
	// The standalone API retains its nearest profile. Production explicitly
	// selects the original gameplay PC53/toward-zero context.
	RoundTowardZero bool
	ObjectsInCircle func(types.Pointf, float32, func(*Object) bool)
	CanInteract     func(*Object, *Object) bool
	IsEnemy         func(*Object, *Object) bool
	InFront         func(*Object, *Object) bool
	PositionDelta   func(*Object, *types.Pointf) int32
	CancelSpell     func(int32, *Object)
	StartRay        func(*DurSpell)
	StopRay         func(*DurSpell, *Object)
	PointFX         func(uint8, types.Pointf)
	Damage          func(receiver, target, source *Object, amount int32)
	Audio           func(uint16, *Object)
	CastSound       func() uint16
	SetPlayerState  func(*Object, PlayerState)
	ManaSub         func(*Object, int32)
	LoadRayTarget   func(*DurSpell) *Object
	StoreRayTarget  func(*DurSpell, *Object)
}

type SpellEnergyBoltSelection52EC60 struct {
	Mode    uint32
	Center  types.Pointf
	Target  *Object
	Nearest float32
}

// SpellEnergyBoltCreate52E820 cancels Chain Lightning for the same caster and
// emits Lightning's initial point effect. The old C callback read PE32 offsets.
func SpellEnergyBoltCreate52E820(record *DurSpell, rt SpellEnergyBoltRuntime52E820) int32 {
	if caster := record.Caster; caster != nil {
		rt.CancelSpell(43, caster)
	}
	rt.PointFX(130, record.CastOrigin)
	return 0
}

func energyBoltSpill52E850(value float64, rt SpellEnergyBoltRuntime52E820) float32 {
	if rt.RoundTowardZero {
		return float32(monsterMoveToRunSpill544440(value))
	}
	return float32(value)
}

//go:noinline
func energyBoltAdd52E850(a, b float64, rt SpellEnergyBoltRuntime52E820) float64 {
	if rt.RoundTowardZero {
		return monsterMoveToRunAddChop53_544434(a, b)
	}
	return a + b
}

//go:noinline
func energyBoltSquare52EC60(v float64, rt SpellEnergyBoltRuntime52E820) float64 {
	if rt.RoundTowardZero {
		return monsterMoveToRunSquareChop53_544434(v)
	}
	return v * v
}

func energyBoltConvert52E850(value float32, rt SpellEnergyBoltRuntime52E820) int32 {
	v := float64(value)
	if !rt.RoundTowardZero {
		v = math.RoundToEven(v)
	}
	if math.IsNaN(v) || v >= 2147483648 || v < -2147483648 {
		return math.MinInt32
	}
	return int32(v)
}

func energyBoltBalance52E850(key string, rt SpellEnergyBoltRuntime52E820) float64 {
	if rt.Balance64 != nil {
		return rt.Balance64(key)
	}
	return float64(rt.Balance(key))
}

func energyBoltBalanceLevel52E850(level uint32, rt SpellEnergyBoltRuntime52E820) float64 {
	if rt.BalanceLevel64 != nil {
		return rt.BalanceLevel64("EnergyBoltDamage", level)
	}
	return float64(rt.BalanceLevel("EnergyBoltDamage", level))
}

func energyBoltDistance52E850(a, b *Object, rt SpellEnergyBoltRuntime52E820) float64 {
	if rt.Distance != nil {
		return rt.Distance(a, b)
	}
	return ObjectDistance4E6C00(a, b)
}

func energyBoltEnumerate52EC60(caster *Object, point types.Pointf, radius float32, rt SpellEnergyBoltRuntime52E820) {
	s := rt.Selection
	rt.ObjectsInCircle(point, radius, func(target *Object) bool {
		class := uint32(target.ObjClass)
		if class&0x20006 == 0 || uint32(target.ObjFlags)&0x8020 != 0 || target == caster || class&2 != 0 && uint32(target.ObjSubClass)&0x8000 != 0 {
			return true
		}
		if caster != nil {
			if !rt.IsEnemy(caster, target) {
				return true
			}
			// Mode is read after enemy testing. Nil source bypasses all three
			// services; glyph mode bypasses only facing and visibility.
			if s.Mode == 0 && (!rt.InFront(caster, target) || !rt.CanInteract(caster, target)) {
				return true
			}
		}
		dx := energyBoltAdd52E850(float64(target.WorldPosition.X), -float64(s.Center.X), rt)
		dy := energyBoltAdd52E850(float64(target.WorldPosition.Y), -float64(s.Center.Y), rt)
		square := energyBoltAdd52E850(energyBoltSquare52EC60(dy, rt), energyBoltSquare52EC60(dx, rt), rt)
		// FCOM's C0 test admits less and unordered before the binary32 spill.
		if !(square >= float64(s.Nearest)) {
			s.Nearest = energyBoltSpill52E850(square, rt)
			s.Target = target
		}
		return true
	})
}

// SpellEnergyBoltUpdate52E850 executes Lightning's original glyph and sustained
// ray paths with native record links. Both original PC53 rounding contexts are
// supported; production supplies the gameplay toward-zero context explicitly.
func SpellEnergyBoltUpdate52E850(record *DurSpell, rt SpellEnergyBoltRuntime52E820) int32 {
	if caster := record.Caster; caster != nil {
		if caster.UnitBuffTest4FF350(8) != 0 {
			return 1
		}
	} else if record.GlyphCastMode == 0 {
		return 1
	}
	if rt.Selection == nil {
		rt.Selection = new(SpellEnergyBoltSelection52EC60)
	}
	radius := energyBoltSpill52E850(energyBoltBalance52E850("LightningRange", rt), rt)
	s := rt.Selection
	if record.GlyphCastMode != 0 {
		point := record.CastOrigin
		s.Center, s.Target, s.Nearest, s.Mode = point, nil, energyBoltSpill52E850(float64(radius)*float64(radius), rt), 1
		energyBoltEnumerate52EC60(record.Caster, point, radius, rt)
		if receiver := s.Target; receiver != nil {
			// 0052E911 saves the receiver's callback field address. The call
			// reads its value and the current target after the balance lookup.
			damage := energyBoltConvert52E850(energyBoltSpill52E850(energyBoltBalance52E850("EnergyBoltGlyphDamage", rt), rt), rt)
			rt.Damage(receiver, s.Target, record.Source, damage)
			// The audio object is cached before cast-sound lookup; FX reloads
			// the shared selected target after the audio callback.
			target := s.Target
			id := rt.CastSound()
			rt.Audio(id, target)
			rt.PointFX(130, s.Target.WorldPosition)
		}
		return 1
	}
	caster := record.Caster
	if caster != nil && uint8(caster.ObjClass)&2 != 0 && rt.PositionDelta(caster, &record.CastOrigin) != 0 {
		return 1
	}
	if rt.Frame()-record.StartFrame > 2 {
		caster = record.Caster
		if caster.HealthData != nil && rt.Frame()-caster.DamageFrame <= 1 {
			return 1
		}
	}
	if target := record.Target; target != nil {
		if uint32(target.ObjFlags)&0x8020 != 0 || !rt.InFront(record.Caster, target) ||
			energyBoltDistance52E850(record.Target, record.Caster, rt) > float64(radius) || !rt.CanInteract(record.Caster, record.Target) {
			record.Target = nil
		}
	}
	if record.Target == nil {
		caster = record.Caster
		if uint8(caster.ObjClass)&4 != 0 {
			if cursor := caster.UpdateDataPlayer().CursorTarget; cursor != nil && rt.IsEnemy(caster, cursor) && !(energyBoltDistance52E850(record.Caster, cursor, rt) > float64(radius)) {
				record.Target = cursor
			}
		}
		if record.Target == nil {
			caster = record.Caster
			s.Mode, s.Target, s.Center, s.Nearest = 0, nil, caster.WorldPosition, energyBoltSpill52E850(float64(radius)*float64(radius), rt)
			energyBoltEnumerate52EC60(caster, caster.WorldPosition, radius, rt)
			record.Target = s.Target
		}
	}
	if record.Target == nil {
		if previous := rt.LoadRayTarget(record); previous != nil {
			rt.StopRay(record, previous)
			rt.StoreRayTarget(record, nil)
		}
		return 0
	}
	// The original saves carry before the table callback, then spills the
	// PC53 sum before both FISTP calls. Keep integer-indefinite deterministic.
	carry := math.Float32frombits(uint32(record.EffectData0))
	value := energyBoltSpill52E850(energyBoltAdd52E850(energyBoltBalanceLevel52E850(record.Level-1, rt), float64(carry), rt), rt)
	carryDamage := energyBoltConvert52E850(value, rt)
	target, previous := record.Target, rt.LoadRayTarget(record)
	record.EffectData0 = int32(math.Float32bits(energyBoltSpill52E850(energyBoltAdd52E850(float64(value), -float64(carryDamage), rt), rt)))
	if target != previous {
		if previous != nil {
			rt.StopRay(record, previous)
		}
		rt.StartRay(record)
	}
	// 0052EB31 saves the receiver before the second conversion. The hit
	// arguments still come from the live target and caster at 0052EB4B.
	receiver := record.Target
	damage := energyBoltConvert52E850(value, rt)
	rt.Damage(receiver, record.Target, record.Caster, damage)
	if uint32(record.Target.ObjFlags)&0x8020 != 0 {
		rt.PointFX(130, record.Target.WorldPosition)
	}
	rt.StoreRayTarget(record, record.Target)
	if caster = record.Caster; uint8(caster.ObjClass)&4 != 0 {
		rt.SetPlayerState(caster, PlayerStateChannelSpell)
	}
	period := rt.TickRate() / 3
	if rt.Frame()%period == 0 {
		rt.Audio(32, record.Caster)
		rt.Audio(32, record.Target)
	}
	search := energyBoltConvert52E850(energyBoltSpill52E850(energyBoltBalance52E850("LightningSearchTime", rt), rt), rt)
	record.ExpirationFrame = rt.Frame() + uint32(search)
	if caster = record.Caster; uint8(caster.ObjClass)&4 != 0 {
		rt.SetPlayerState(caster, PlayerStateChannelSpell)
		rt.ManaSub(record.Caster, 1)
		if UnitCurrentMana_4EEC80(record.Caster) == 0 {
			return 1
		}
	}
	if uint32(record.Target.ObjFlags)&0x8000 != 0 {
		record.ExpirationFrame = rt.Frame() + 1
	}
	return 0
}
