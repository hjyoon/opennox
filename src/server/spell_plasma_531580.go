package server

import (
	"math"

	"github.com/opennox/libs/types"
)

// SpellPlasmaRuntime531580 binds the original Plasma callbacks to game
// services. EffectData0 and PlasmaRayTargetPE32 held PE32 pointers. The
// weapon and previous ray target therefore live in native-width sidecars.
type SpellPlasmaRuntime531580 struct {
	HecubahType, HecubahOrbType *uint32
	LookupType                  func(string) uint32
	Frame, TickRate             func() uint32
	Balance                     func(string) float32
	// Production balance values stay binary64 until the original FSTP spill.
	// Balance remains available for callers already supplying binary32 values.
	Balance64                   func(string) float64
	Selection                   *SpellPlasmaSelection531920
	ObjectsInCircle             func(types.Pointf, float32, func(*Object) bool)
	IsEnemy, CanInteract        func(*Object, *Object) bool
	Facing                      func(*Object, *Object) int
	Distance                    func(*Object, *Object) float64
	PositionDelta               func(*Object, *types.Pointf) int32
	StartRay                    func(*DurSpell)
	StopRay                     func(*DurSpell, *Object)
	PointFX                     func(uint8, types.Pointf)
	Damage                      func(*Object, *Object, int32)
	Audio                       func(uint16, *Object)
	SetPlayerState              func(*Object, PlayerState)
	ReportCharges               func(*PlayerUpdateData, *Object, uint8, uint8)
	LoadWeapon, LoadRayTarget   func(*DurSpell) *Object
	StoreWeapon, StoreRayTarget func(*DurSpell, *Object)
}

// SpellPlasmaSelection531920 replaces the original selected-object DWORD and
// nearest-distance scratch. Keep the pointer native-width and the distance
// live across enumeration and its callbacks, just as in 005316EE/005319B0.
type SpellPlasmaSelection531920 struct {
	Target  *Object
	Nearest float32
}

// SpellPlasmaCreate531580 restores GAME.EXE 00531580 without reading native
// objects through the old +8/+748 offsets or narrowing the equipped weapon.
func SpellPlasmaCreate531580(record *DurSpell, rt SpellPlasmaRuntime531580) int32 {
	record.EffectData0 = 0
	rt.StoreWeapon(record, nil)
	record.EffectData1 = 0
	record.Target = nil
	rt.PointFX(131, record.CastOrigin)
	// The point-effect callback precedes the caster and equipment reads.
	caster := record.Caster
	if caster == nil || uint8(caster.ObjClass)&4 == 0 {
		return 0
	}
	wand := caster.UpdateDataPlayer().EquippedWeapon
	if wand == nil || uint32(wand.ObjSubClass)&0x4000000 == 0 {
		return 1
	}
	if wand.UseData.AsWand().Flags&4 != 0 {
		rt.StoreWeapon(record, wand)
		record.StateFlags |= DurationSpellCastFromWand
	}
	return 0
}

func plasmaBalanceInt531600(value float32) int32 {
	// 00419A77 FISTPL runs in the gameplay x87 round-toward-zero mode.
	// Masked invalid conversions produce the original integer-indefinite word.
	if math.IsNaN(float64(value)) || value >= 2147483648 || value < -2147483648 {
		return math.MinInt32
	}
	return int32(value)
}

func plasmaBalanceRuntime531600(key string, rt SpellPlasmaRuntime531580) int32 {
	if rt.Balance64 != nil {
		return plasmaBalanceInt531600(float32(monsterMoveToRunSpill544440(rt.Balance64(key))))
	}
	return plasmaBalanceInt531600(rt.Balance(key))
}

func selectPlasmaTarget_531731(caster *Object, rt SpellPlasmaRuntime531580) *Object {
	if rt.Selection == nil {
		rt.Selection = new(SpellPlasmaSelection531920)
	}
	rt.Selection.Nearest = 160000 // Original 481C4000 DWORD, 400 squared.
	rt.ObjectsInCircle(caster.WorldPosition, 400, func(target *Object) bool {
		return considerPlasmaTarget_531920(caster, target, &rt)
	})
	return rt.Selection.Target
}

func considerPlasmaTarget_531920(caster, target *Object, rt *SpellPlasmaRuntime531580) bool {
	class := uint32(target.ObjClass)
	if class&0x20006 == 0 || uint32(target.ObjFlags)&0x8020 != 0 || target == caster ||
		class&2 != 0 && uint32(target.ObjSubClass)&0x8000 != 0 || !rt.IsEnemy(caster, target) {
		return true
	}
	// 00531979 AND EAX,1 / OR AL,12 calls the facing service and accepts
	// both outcomes.
	_ = rt.Facing(caster, target)
	if !rt.CanInteract(caster, target) {
		return true
	}
	dx := monsterMoveToRunAddChop53_544434(float64(target.WorldPosition.X), -float64(caster.WorldPosition.X))
	dy := monsterMoveToRunAddChop53_544434(float64(target.WorldPosition.Y), -float64(caster.WorldPosition.Y))
	square := monsterMoveToRunAddChop53_544434(monsterMoveToRunSquareChop53_544434(dy), monsterMoveToRunSquareChop53_544434(dx))
	// FCOM tests C0 only. Compare the live binary64 register with the
	// previous binary32 spill before storing the new score.
	if !(square >= float64(rt.Selection.Nearest)) {
		rt.Selection.Nearest = float32(monsterMoveToRunSpill544440(square))
		rt.Selection.Target = target
	}
	return true
}

// SpellPlasmaUpdate531600 restores the retained-target grace period, ray
// changes, damage and per-hit wand-charge consumption of GAME.EXE 00531600.
func SpellPlasmaUpdate531600(record *DurSpell, rt SpellPlasmaRuntime531580) int32 {
	if rt.Selection == nil {
		rt.Selection = new(SpellPlasmaSelection531920)
	}
	if *rt.HecubahType == 0 {
		*rt.HecubahType = rt.LookupType("Hecubah")
		*rt.HecubahOrbType = rt.LookupType("HecubahWithOrb")
	}
	caster := record.Caster
	if caster == nil || record.stateFlagsLowByte()&durationSpellAbortUpdate != 0 ||
		uint8(caster.ObjClass)&2 != 0 && rt.PositionDelta(caster, &record.CastOrigin) != 0 {
		return 1
	}
	if target := record.Target; target != nil {
		if uint32(target.ObjFlags)&0x8020 != 0 {
			record.Target = nil
		} else {
			if rt.Facing(record.Caster, target)&2 != 0 {
				if uint32(record.EffectData1) == 0 {
					record.EffectData1 = uintptr(3 * rt.TickRate())
				}
			} else {
				record.EffectData1 = 0
			}
			// The original range is collision-surface distance, not centers.
			if rt.Distance(record.Target, record.Caster) > 400 ||
				!rt.CanInteract(record.Caster, record.Target) {
				record.Target = nil
			}
		}
	}
	if record.Target == nil {
		caster = record.Caster
		var cursor *Object
		// +288 is CursorTarget only in PlayerUpdateData; the monster DWORD at
		// the same PE32 offset is not a pointer in the native monster record.
		if uint8(caster.ObjClass)&4 != 0 {
			cursor = caster.UpdateDataPlayer().CursorTarget
		}
		rt.Selection.Target = nil
		// FCOMP tests C0|C3: unordered accepts the cursor, too. The enemy
		// callback precedes the live caster reload for the distance call.
		if cursor != nil && rt.IsEnemy(caster, cursor) && !(rt.Distance(record.Caster, cursor) > 400) {
			rt.Selection.Target = cursor
		}
		if rt.Selection.Target == nil {
			selectPlasmaTarget_531731(record.Caster, rt)
		}
		record.Target = rt.Selection.Target
		record.EffectData1 = 0
	}
	if grace := uint32(record.EffectData1); grace != 0 {
		grace--
		record.EffectData1 = uintptr(grace)
		if grace == 0 {
			record.Target = nil
		}
	}
	target, previous := record.Target, rt.LoadRayTarget(record)
	if target == nil {
		if previous != nil {
			rt.StopRay(record, previous)
			rt.StoreRayTarget(record, nil)
		}
		return 0
	}
	if target != previous {
		if previous != nil {
			rt.StopRay(record, previous)
		}
		rt.StartRay(record)
	}
	key := "PlasmaDamage"
	if typ := uint32(record.Target.TypeInd); typ == *rt.HecubahType || typ == *rt.HecubahOrbType {
		key = "PlasmaDamageHecubah"
	}
	damage := plasmaBalanceRuntime531600(key, rt)
	rt.Damage(record.Target, record.Caster, damage)
	if uint32(record.Target.ObjFlags)&0x8020 != 0 {
		rt.PointFX(131, record.Target.WorldPosition)
	}
	rt.StoreRayTarget(record, record.Target)
	rt.SetPlayerState(record.Caster, PlayerStateChannelWeaponSpell)
	if rt.Frame()%(rt.TickRate()/3) == 0 {
		rt.Audio(98, record.Caster)
		rt.Audio(98, record.Target)
	}
	if uint32(record.EffectData1) == 0 {
		searchTime := plasmaBalanceRuntime531600("PlasmaSearchTime", rt)
		record.ExpirationFrame = rt.Frame() + uint32(searchTime)
	}
	if wand := rt.LoadWeapon(record); wand != nil {
		data := wand.UseData.AsWand()
		if data.Charge == 0 {
			return 1
		}
		data.Charge--
		data.Progress = 100 * uint32(data.Charge) / uint32(data.MaxCharge)
		if caster = record.Caster; caster != nil && uint8(caster.ObjClass)&4 != 0 {
			update := caster.UpdateDataPlayer()
			rt.SetPlayerState(caster, PlayerStateChannelWeaponSpell)
			rt.ReportCharges(update, rt.LoadWeapon(record), data.Charge, data.MaxCharge)
		}
		if data.Charge == 0 {
			return 1
		}
	}
	return 0
}

// SpellPlasmaDestroy5319E0 releases the active wand bit, preserving all
// unrelated DWORD flags. Ray stop delivery remains with the duration engine.
func SpellPlasmaDestroy5319E0(record *DurSpell, rt SpellPlasmaRuntime531580) {
	if wand := rt.LoadWeapon(record); wand != nil {
		wand.UseData.AsWand().Flags &^= 4
	}
	rt.StoreWeapon(record, nil)
}
