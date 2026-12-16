package server

import (
	"math"

	"github.com/opennox/libs/types"
)

// SpellChainLightningRuntime52F820 supplies the game services used by the
// three duration callbacks. Object and duration references remain native-width.
type SpellChainLightningRuntime52F820 struct {
	Frame              func() uint32
	TickRate           func() uint32
	Balance            func(string) float32
	TargetLimit        func(uint32) uint32
	ObjectsInCircle    func(types.Pointf, float32, func(*Object) bool)
	ObjectsInCirclePtr func(*types.Pointf, float32, func(*Object) bool)
	CanInteract        func(*Object, *Object) bool
	IsEnemy            func(*Object, *Object) bool
	TraceRay           func(types.Pointf, types.Pointf, MapTraceFlags) bool
	PositionDelta      func(*Object, *types.Pointf) int32
	CancelSpell        func(int32, *Object)
	FreeDuration       func(*DurSpell)
	PrependRay         func(*DurSpell, *Object, *Object)
	StartRay           func(*DurSpell)
	StopRay            func(*DurSpell, *Object)
	PointFX            func(uint8, types.Pointf)
	Damage             func(*Object, *Object, int32)
	Audio              func(uint16, *Object)
	CastSound          func() uint16
	SetPlayerState     func(*Object, PlayerState)
	ManaSub            func(*Object, int32)
	ReportCharges      func(*Object, *Object, uint8, uint8)
	LoadWeapon         func(*DurSpell) *Object
	StoreWeapon        func(*DurSpell, *Object)
}

func (rt *SpellChainLightningRuntime52F820) eachObjectInCircle(center *types.Pointf, radius float32, visit func(*Object) bool) {
	if rt.ObjectsInCirclePtr != nil {
		rt.ObjectsInCirclePtr(center, radius, visit)
		return
	}
	rt.ObjectsInCircle(*center, radius, visit)
}

func chainLightningLiveCaster(record *DurSpell, previous *Object) *Object {
	if caster := record.Caster; caster != nil {
		return caster
	}
	// Keep the last available caster if a service clears the reference.
	return previous
}

// EachChainLightningObject52F8A0 uses the same spatial object index as the
// legacy unitsGetInCircle callback, without passing object pointers through C.
func (s *Server) EachChainLightningObject52F8A0(pos types.Pointf, radius float32, visit func(*Object) bool) {
	s.Map.EachObjInCircle(pos, radius, visit)
}

// SpellChainLightningCreate52F820 follows GAME.EXE 0052F820. The equipped
// wand is tracked in the native table for the PE32 slot at EffectData0.
func SpellChainLightningCreate52F820(record *DurSpell, rt SpellChainLightningRuntime52F820) int32 {
	record.EffectData0 = 0
	// Reset the native counterpart of the original wand slot as well. A
	// reused duration must not retain a wand from its previous activation.
	rt.StoreWeapon(record, nil)
	record.EffectData1 = 0
	caster := record.Caster
	if caster != nil {
		rt.CancelSpell(24, caster) // Lightning and Chain Lightning are exclusive.
	}
	// GAME.EXE reloads source+16 after cancellation can run destroy hooks.
	caster = record.Caster
	if record.GlyphCastMode == 0 && caster != nil && uint8(caster.ObjClass)&4 != 0 {
		if update := caster.UpdateDataPlayer(); update != nil {
			if wand := update.EquippedWeapon; wand != nil && uint32(wand.ObjSubClass)&0x40000 != 0 {
				if data := wand.UseData.AsWand(); data != nil && data.Flags&4 != 0 {
					rt.StoreWeapon(record, wand)
					record.StateFlags |= DurationSpellCastFromWand
				}
			}
		}
	}
	rt.PointFX(129, record.CastOrigin)
	return 0
}

func chainLightningFreeList530100(head *DurSpell, rt SpellChainLightningRuntime52F820) {
	for cur := head; cur != nil; {
		next := cur.Next
		rt.FreeDuration(cur)
		cur = next
	}
}

// SpellChainLightningDestroy530100 frees both ray generations and releases
// the wand mode in the native table.
func SpellChainLightningDestroy530100(record *DurSpell, rt SpellChainLightningRuntime52F820) uint8 {
	chainLightningFreeList530100(record.CurrentRayHead, rt)
	record.CurrentRayHead = nil
	chainLightningFreeList530100(record.PreviousRayHead, rt)
	record.PreviousRayHead = nil
	var result uint8
	if wand := rt.LoadWeapon(record); wand != nil {
		if data := wand.UseData.AsWand(); data != nil {
			data.Flags &^= 4
			result = uint8(data.Flags)
		}
	}
	rt.StoreWeapon(record, nil)
	return result
}

func chainLightningClosest52FF10(center *types.Pointf, radius, bestDistanceSquared float32, source, owner *Object, selected []*Object, rt SpellChainLightningRuntime52F820) *Object {
	var best *Object
	rt.eachObjectInCircle(center, radius, func(target *Object) bool {
		if uint32(target.ObjClass)&0x20006 == 0 {
			return true
		}
		if owner != nil && !rt.IsEnemy(owner, target) {
			return true
		}
		if uint8(target.ObjClass)&2 != 0 && uint32(target.ObjSubClass)&0x8000 != 0 ||
			uint32(target.ObjFlags)&0x8020 != 0 || target == source || target == owner {
			return true
		}
		for _, previous := range selected {
			if target == previous {
				return true
			}
		}
		if !rt.CanInteract(source, target) {
			return true
		}
		distanceSquared := pointDistanceSquared53(target.WorldPosition, source.WorldPosition)
		// 0052FFAD compares the wide score against the stored binary32 score.
		// C0 is set on a smaller or unordered result. Only the new score spills.
		if !(distanceSquared >= float64(bestDistanceSquared)) {
			bestDistanceSquared = experienceSpill32TowardZero(distanceSquared)
			best = target
		}
		return true
	})
	return best
}

func chainLightningTrapEffect530020(record *DurSpell, radius float32, rt SpellChainLightningRuntime52F820) {
	owner := record.Caster
	// 0052F8FE saves the trace origin at 00833BA0 before 0052F91C
	// passes the duration's live center to the spatial query.
	traceOrigin := record.CastOrigin
	rt.eachObjectInCircle(&record.CastOrigin, radius, func(target *Object) bool {
		if target == owner || uint32(target.ObjClass)&6 == 0 || uint32(target.ObjFlags)&0x8020 != 0 ||
			uint8(target.ObjClass)&2 != 0 && uint32(target.ObjSubClass)&0x8000 != 0 ||
			owner != nil && !rt.IsEnemy(owner, target) || !rt.TraceRay(traceOrigin, target.WorldPosition, MapTraceIncludeDoors|MapTraceIgnoreNearbyWindows) {
			return true
		}
		damage := netFXTruncateSignedDWORD419A70(rt.Balance("LightningGlyphDamage"))
		rt.Damage(target, nil, damage)
		rt.PointFX(129, target.WorldPosition)
		rt.Audio(rt.CastSound(), target)
		return true
	})
}

func chainLightningBuildTargets52F8A0(record *DurSpell, radius float32, targetLimit int32, rt SpellChainLightningRuntime52F820) [5]*Object {
	owner := record.Caster
	caster := owner
	radiusSquared := experienceSpill32TowardZero(float64(radius) * float64(radius))
	var targets [5]*Object
	if uint8(caster.ObjClass)&4 != 0 {
		if update := caster.UpdateDataPlayer(); update != nil {
			if cursor := update.CursorTarget; cursor != nil {
				enemy := rt.IsEnemy(caster, cursor)
				// 0052FA2F and 0052FA66 use the live caster for distance.
				caster = chainLightningLiveCaster(record, caster)
				// FCOMP at 0052FA39 accepts unordered comparisons.
				if enemy && !(ObjectDistance4E6C00(caster, cursor) > float64(radius)) {
					targets[0] = cursor
				}
			}
		}
	}
	if targets[0] == nil {
		targets[0] = chainLightningClosest52FF10(&record.CastOrigin, radius, radiusSquared, caster, owner, nil, rt)
	}
	if targets[0] == nil {
		return targets
	}
	count := 1
	search := func(source *Object, scale, distanceLimitSquared float32) {
		if source == nil || count >= len(targets) {
			return
		}
		bounceRadius := experienceSpill32TowardZero(float64(radius) * float64(scale))
		if target := chainLightningClosest52FF10(&source.WorldPosition, bounceRadius, distanceLimitSquared, source, owner, targets[:count], rt); target != nil {
			targets[count] = target
			count++
		}
	}
	if targetLimit > 1 {
		search(targets[0], 0.95, radiusSquared)
	}
	if targetLimit > 2 {
		search(targets[0], 0.9, radiusSquared)
	}
	if targetLimit > 3 && targets[1] != nil {
		search(targets[1], 0.85, radiusSquared)
	}
	if targetLimit > 4 && targets[2] != nil {
		// 0052FBB4 squares the stored radius-squared score for the last bounce.
		lastDistanceLimit := experienceSpill32TowardZero(float64(radiusSquared) * float64(radiusSquared))
		search(targets[2], 0.8, lastDistanceLimit)
	}
	return targets
}

func chainLightningSyncRays52F8A0(record *DurSpell, rt SpellChainLightningRuntime52F820) {
	// 0052FCCD spills the accumulated damage before FISTP. 0052FCE8
	// subtracts the converted integer from that same binary32 total.
	baseDamage := rt.Balance("LightningDamage")
	previousCarry := math.Float32frombits(uint32(record.EffectData1))
	damageTotal := experienceSpill32TowardZero(objectForceAdd53_52DF80(float64(baseDamage), objectForceMemory32_52DF80(previousCarry)))
	damage := netFXTruncateSignedDWORD419A70(damageTotal)
	carry := experienceSpill32TowardZero(objectForceSub53_52DF80(float64(damageTotal), float64(damage)))
	record.EffectData1 = uintptr(math.Float32bits(carry))
	old := record.PreviousRayHead
	for ray := record.CurrentRayHead; ray != nil; ray = ray.Next {
		if old != nil {
			if old.Target != ray.Target || old.Caster != ray.Caster {
				if old.Target != nil {
					rt.StopRay(old, old.Target)
				}
				rt.StartRay(ray)
			}
			old = old.Next
		} else {
			rt.StartRay(ray)
		}
		if damage > 0 {
			rt.Damage(ray.Target, record.Caster, damage)
		}
		if uint32(ray.Target.ObjFlags)&0x8020 != 0 {
			rt.PointFX(129, ray.Target.WorldPosition)
		}
	}
	for ; old != nil; old = old.Next {
		if old.Target != nil {
			rt.StopRay(old, old.Target)
		}
	}
}

// SpellChainLightningUpdate52F8A0 follows GAME.EXE 0052F8A0 without the
// decoded C float-argument ABI mismatch or 32-bit object references.
func SpellChainLightningUpdate52F8A0(record *DurSpell, rt SpellChainLightningRuntime52F820) int32 {
	caster := record.Caster
	if caster != nil {
		if caster.UnitBuffTest4FF350(8) != 0 {
			return 1
		}
	} else if record.GlyphCastMode == 0 {
		return 1
	}
	radius := rt.Balance("LightningRange")
	if record.GlyphCastMode != 0 {
		chainLightningTrapEffect530020(record, radius, rt)
		return 1
	}
	caster = chainLightningLiveCaster(record, caster)
	frame := rt.Frame()
	if uint8(caster.ObjClass)&4 != 0 && UnitCurrentMana_4EEC80(caster) == 0 {
		return 1
	}
	if frame-record.StartFrame > 2 && caster.HealthData != nil && frame-caster.DamageFrame <= 1 {
		return 1
	}
	if uint8(caster.ObjClass)&2 != 0 && rt.PositionDelta(caster, &record.CastOrigin) != 0 {
		return 1
	}
	chainLightningFreeList530100(record.PreviousRayHead, rt)
	record.PreviousRayHead = record.CurrentRayHead
	record.CurrentRayHead = nil
	// 0052F9DB indexes by the duration's spell level. 0052FA97 and the
	// subsequent bounce gates compare the resulting DWORD as signed.
	targetLimit := int32(rt.TargetLimit(record.Level))
	targets := chainLightningBuildTargets52F8A0(record, radius, targetLimit, rt)
	if targets[0] == nil {
		for ray := record.PreviousRayHead; ray != nil; ray = ray.Next {
			if ray.Target != nil {
				rt.StopRay(ray, ray.Target)
			}
		}
		chainLightningFreeList530100(record.PreviousRayHead, rt)
		record.PreviousRayHead = nil
		return 0
	}
	caster = chainLightningLiveCaster(record, caster) // GAME.EXE 0052FC0B.
	rt.PrependRay(record, caster, targets[0])
	if targetLimit > 1 && targets[1] != nil {
		rt.PrependRay(record, targets[0], targets[1])
	}
	if targetLimit > 2 && targets[2] != nil {
		rt.PrependRay(record, targets[0], targets[2])
	}
	if targetLimit > 3 && targets[3] != nil {
		from := targets[1]
		if from == nil {
			from = targets[2]
		}
		if from != nil {
			rt.PrependRay(record, from, targets[3])
		}
	}
	if targetLimit > 4 && targets[4] != nil {
		from := targets[2]
		if from == nil {
			from = targets[1]
		}
		if from != nil {
			rt.PrependRay(record, from, targets[4])
		}
	}
	chainLightningSyncRays52F8A0(record, rt)
	caster = chainLightningLiveCaster(record, caster) // GAME.EXE 0052FD90.
	if uint8(caster.ObjClass)&4 != 0 {
		if wand := rt.LoadWeapon(record); wand != nil {
			data := wand.UseData.AsWand()
			if data.Charge == 0 {
				return 1
			}
			data.Charge--
			if data.MaxCharge != 0 {
				data.Progress = 100 * uint32(data.Charge) / uint32(data.MaxCharge)
			}
			rt.SetPlayerState(caster, PlayerStateChannelWeaponSpell)
			rt.ReportCharges(caster, wand, data.Charge, data.MaxCharge)
			if data.Charge == 0 {
				return 1
			}
		} else {
			rt.SetPlayerState(caster, PlayerStateChannelSpell)
			caster = chainLightningLiveCaster(record, caster)
			rt.ManaSub(caster, 1)
			if UnitCurrentMana_4EEC80(chainLightningLiveCaster(record, caster)) == 0 {
				return 1
			}
		}
	}
	if period := rt.TickRate() / 3; period != 0 && rt.Frame()%period == 0 {
		rt.Audio(78, chainLightningLiveCaster(record, caster))
		rt.Audio(78, targets[0])
	}
	searchTime := netFXTruncateSignedDWORD419A70(rt.Balance("LightningSearchTime"))
	record.ExpirationFrame = rt.Frame() + uint32(searchTime)
	return 0
}
