package server

import "github.com/opennox/libs/types"

// SpellForceOfNatureRuntime52EF30 contains the game-owned effects used by the
// three Force of Nature duration callbacks. The charge is deliberately kept
// in the native charge table. The original object pointer occupied EffectData1.
type SpellForceOfNatureRuntime52EF30 struct {
	NewObject      func(string) *Object
	CreateAt       func(*Object, *Object, types.Pointf)
	DelayedDelete  func(*Object)
	LoadCharge     func(*DurSpell) *Object
	StoreCharge    func(*DurSpell, *Object)
	CurrentFrame   func() uint32
	TraceRay       func(types.Pointf, types.Pointf, MapTraceFlags) bool
	SetPlayerState func(*Object, PlayerState)
	EventObj       func(*Object)
}

func forceOfNatureEquippedWand52EF30(caster *Object) *Object {
	if caster == nil || uint8(caster.ObjClass)&4 == 0 {
		return nil
	}
	return caster.UpdateDataPlayer().EquippedWeapon
}

// SpellForceOfNatureCreate52EF30 follows GAME.EXE 0052EF30 without sending a
// duration record or object through the 32-bit C callback ABI.
//
//go:noinline
func SpellForceOfNatureCreate52EF30(record *DurSpell, runtime SpellForceOfNatureRuntime52EF30) int32 {
	var source *Object
	if record.GlyphCastMode != 0 {
		source = record.GlyphAnchor
	} else {
		source = record.Caster
		if wand := forceOfNatureEquippedWand52EF30(source); wand != nil &&
			uint32(wand.ObjSubClass)&0x200000 != 0 && wand.UseData.Ptr != nil && wand.UseData.AsWand().Flags&4 != 0 {
			record.StateFlags |= DurationSpellCastFromWand
		}
	}
	record.EffectData0 = int32(uint32(record.EffectData0)&0xffff0000 | uint32(source.FacingDirection))
	position := source.WorldPosition
	if charge := runtime.NewObject("ForceOfNatureCharge"); charge != nil {
		runtime.CreateAt(charge, nil, position)
		runtime.StoreCharge(record, charge)
	}
	return 0
}

func forceOfNatureLaunchDistance52EFD0(caster *Object) float64 {
	switch caster.Shape.Kind {
	case ShapeKindCenter:
		return 4
	case ShapeKindCircle:
		return objectForceAdd53_52DF80(float64(caster.Shape.Circle.Radius), 4)
	case ShapeKindBox:
		width, height := caster.Shape.Box.Width, caster.Shape.Box.Height
		// FCOMP's unordered/equal/less branch selects height as well.
		if !(width > height) {
			width = height
		}
		return objectForceAdd53_52DF80(float64(width), 4)
	default:
		return 24
	}
}

// SpellForceOfNatureUpdate52EFD0 follows GAME.EXE 0052EFD0. The charge is
// removed seven frames before expiry, then a DeathBall is launched one frame
// before expiry. The duration process cancels the record on a nonzero return.
//
//go:noinline
func SpellForceOfNatureUpdate52EFD0(record *DurSpell, runtime SpellForceOfNatureRuntime52EF30) int32 {
	caster := record.Caster
	if caster != nil && caster.UnitBuffTest4FF350(8) != 0 {
		return 1
	}
	if record.ExpirationFrame-7 == runtime.CurrentFrame() {
		if charge := runtime.LoadCharge(record); charge != nil {
			runtime.DelayedDelete(charge)
			runtime.StoreCharge(record, nil)
		}
	}
	// DelayedDelete may change the deadline, frame or caster link.
	if record.ExpirationFrame-1 == runtime.CurrentFrame() {
		ball := runtime.NewObject("DeathBall")
		if ball != nil {
			var source types.Pointf
			var direction Dir16
			var distance float64
			if record.GlyphCastMode != 0 {
				source = record.CastOrigin
				direction = Dir16(uint16(record.EffectData0))
			} else {
				caster := record.Caster
				source = caster.WorldPosition
				direction = caster.FacingDirection
				distance = forceOfNatureLaunchDistance52EFD0(caster)
			}
			vector := direction.Vec()
			// The distance stays in PC53 through both products and sums.
			// Only the final coordinates spill to binary32 in startup chop.
			position := types.Pointf{
				X: experienceSpill32TowardZero(objectForceAdd53_52DF80(objectForceMul53_52DF80(float64(vector.X), distance), objectForceMemory32_52DF80(source.X))),
				Y: experienceSpill32TowardZero(objectForceAdd53_52DF80(objectForceMul53_52DF80(float64(vector.Y), distance), objectForceMemory32_52DF80(source.Y))),
			}
			if !runtime.TraceRay(source, position, MapTraceIncludeDoors|MapTraceIgnoreWindows) {
				position = source
			}
			runtime.CreateAt(ball, record.Caster, position)
			if record.GlyphCastMode == 1 {
				ball.HorizontalVelocity = types.Pointf{}
			} else {
				ball.HorizontalVelocity = types.Pointf{
					X: experienceSpill32TowardZero(objectForceMul53_52DF80(float64(vector.X), objectForceMemory32_52DF80(ball.MovementSpeed))),
					Y: experienceSpill32TowardZero(objectForceMul53_52DF80(float64(vector.Y), objectForceMemory32_52DF80(ball.MovementSpeed))),
				}
			}
			ball.FacingDirection = direction
			ball.NextFacingDirection = direction
			runtime.EventObj(record.Caster)
		}
		return 1
	}
	if record.GlyphCastMode == 0 {
		caster := record.Caster
		if caster != nil && uint8(caster.ObjClass)&4 != 0 {
			runtime.SetPlayerState(caster, PlayerStateChannelSpell)
		}
	}
	return 0
}

// SpellForceOfNatureDestroy52F1D0 follows GAME.EXE 0052F1D0. Its original
// pointer-valued return was discarded by the duration manager.
//
//go:noinline
func SpellForceOfNatureDestroy52F1D0(record *DurSpell, runtime SpellForceOfNatureRuntime52EF30) {
	if charge := runtime.LoadCharge(record); charge != nil {
		runtime.DelayedDelete(charge)
	}
	runtime.StoreCharge(record, nil)
	if wand := forceOfNatureEquippedWand52EF30(record.Caster); wand != nil &&
		uint32(wand.ObjSubClass)&0x200000 != 0 && wand.UseData.Ptr != nil {
		wand.UseData.AsWand().Flags &^= 4
	}
}
