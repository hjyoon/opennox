package opennox

import (
	"fmt"
	"image"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	nsp "github.com/opennox/noxscript/ns/v4/spell"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func e2eCleansingFlameMode(level int, mode string) bool {
	return mode == "red-player" && level >= 1 && level <= 5 ||
		(mode == "red-npc" || mode == "blue-npc") && level == 0
}

func e2eCleansingFlameType(name string) bool {
	switch name {
	case "SmallFlameCleanse", "MediumFlameCleanse", "FlameCleanse", "LargeFlameCleanse",
		"SmallBlueFlameCleanse", "MediumBlueFlameCleanse", "BlueFlameCleanse", "LargeBlueFlameCleanse":
		return true
	}
	return false
}

type e2eCleansingFlameRecord struct {
	obj                                    *server.Object
	wire, deadline, last                   uint32
	script                                 int32
	kind                                   uint16
	direction                              server.Dir16
	position, velocity                     types.Pointf
	clientPosition                         image.Point
	predicted, moved, clientMoved, removed bool
	input                                  e2eCleansingFlameUpdateInput
	termination                            string
}

type e2eCleansingFlameUpdateInput struct {
	frame, created    uint32
	current, previous types.Pointf
	rayClear          bool
}

func e2eCleansingFlameInput(obj *server.Object, frame uint32) e2eCleansingFlameUpdateInput {
	// server_E increments Frame before the deferred TickHook runs. Label
	// these post-physics values with the completed update frame, so the
	// next original 0053D510 call and DeletionMarkedFrame are exactly frame+1.
	return e2eCleansingFlameUpdateInput{
		frame: frame - 1, created: obj.LifetimeStartFrame, current: obj.WorldPosition, previous: obj.PreviousPosition,
		rayClear: noxServer.MapTraceRay(obj.ReferencePos, obj.WorldPosition, server.MapTraceIncludeDoors|server.MapTraceSightBlockingWallsOnly),
	}
}

// Read-only snapshots are taken after physics, before the next ordinary
// flame update. Require its actual delayed-delete frame and one of the
// three original 0053D510 conditions, not merely disappearance. A wall can
// stop every random ray in a stock room; a deadline survivor is not assured.
func e2eCleansingFlameTermination(input e2eCleansingFlameUpdateInput, deadline, deletedAt uint32) string {
	if input.frame+1 != deletedAt {
		return ""
	}
	if deletedAt >= deadline {
		return "deadline"
	}
	if !input.rayClear {
		return "blocked-ray"
	}
	equal := func(a, b float32) bool {
		return a == b || math.IsNaN(float64(a)) || math.IsNaN(float64(b))
	}
	if deletedAt-input.created > 3 && equal(input.previous.X, input.current.X) && equal(input.previous.Y, input.current.Y) {
		return "stationary"
	}
	return ""
}

func e2eCleansingFlameTerminationsComplete(flames []e2eCleansingFlameRecord, expired, early int) bool {
	if len(flames) == 0 {
		return false
	}
	deadlines, stops := 0, 0
	for _, p := range flames {
		if !p.removed {
			return false
		}
		switch p.termination {
		case "deadline":
			deadlines++
		case "blocked-ray", "stationary":
			stops++
		default:
			return false
		}
	}
	return deadlines == expired && stops == early
}

type e2eCleansingFlameFixture struct {
	level, castAudio, expired, early int
	mode                             string
	id                               spell.ID
	host, caster, target             *server.Object
	original                         types.Pointf
	hostHP, hostMax, hostMana        uint16
	health, mana, previousMana       uint16
	frame                            uint32
	flames                           []e2eCleansingFlameRecord
	active, natural, hit, verified   bool
}

func (f *e2eCleansingFlameFixture) ownedFlames() []*server.Object {
	var out []*server.Object
	for obj, remaining := f.caster.OwnedFirst, 4096; obj != nil; obj, remaining = obj.OwnedNext, remaining-1 {
		if remaining == 0 {
			e2eError(fmt.Errorf("Cleansing Flame owned list did not terminate"))
			return nil
		}
		if typ := obj.ObjectTypeC(); typ != nil && e2eCleansingFlameType(typ.ID()) {
			out = append(out, obj)
		}
	}
	return out
}

func (f *e2eCleansingFlameFixture) prepare() {
	f.host = noxServer.Players.HostUnit()
	if f.host == nil || f.host.ControllingPlayer() == nil || f.host.HealthData == nil ||
		f.host.HealthData.Cur == 0 || f.host.Buffs != 0 ||
		f.host.Flags().HasAny(object.FlagDead|object.FlagDestroyed|object.FlagNoUpdate) {
		e2eError(fmt.Errorf("Cleansing Flame requires a live unenchanted Wizard host"))
		return
	}
	e2eQueueInput(&seat.MouseMoveEvent{Pos: noxClient.Inp.GetMousePos()})
	f.original, f.hostHP, f.hostMax = f.host.WorldPosition, f.host.HealthData.Cur, f.host.HealthData.Max
	f.hostMana = f.host.UpdateDataPlayer().ManaCur
	// Stock large flames have radius 12 and spawn four units beyond the
	// caster's radius. This clearance covers that ring and the target lane;
	// a wider Warrior charge arena needlessly rejects the stock spawn room.
	origin, direction, err := e2eWarriorAbilityArena(f.original, f.host.Shape.Circle.Radius+24,
		func(from, to types.Pointf) bool { return e2eWarriorLaneClear(f.host, from, to) })
	if err != nil {
		e2eError(err)
		return
	}
	asObjectS(f.host).SetPos(origin)
	f.host.HorizontalVelocity, f.host.MovementForce, f.host.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
	f.id = spell.SPELL_CLEANSING_FLAME
	f.caster = f.host
	if f.mode != "red-player" {
		f.caster, f.target = noxServer.NewObjectByTypeID("NPC"), f.host
		if f.caster == nil || f.caster.UpdateData == nil {
			e2eError(fmt.Errorf("Cleansing Flame requires the stock NPC caster"))
			return
		}
		// The unowned stock NPC is hostile to the host. Placement and WAIT
		// reserve the normal animation; no cast-frame or enemy result is set.
		noxServer.CreateObjectAt(f.caster, nil, origin.Add(direction.Mul(64)))
		f.caster.UpdateDataMonster().SetAggression(0)
		f.caster.ClearActionStack()
		f.caster.MonsterPushAction(ai.ACTION_WAIT, noxServer.Frame()+250000)
	} else {
		f.target = noxServer.NewObjectByTypeID("Wolf")
		if f.target == nil || f.target.UpdateData == nil || f.target.SubClass().Has(0x400) {
			e2eError(fmt.Errorf("Cleansing Flame requires the stock fire-susceptible Wolf"))
			return
		}
		noxServer.CreateObjectAt(f.target, nil, origin.Add(direction.Mul(64)))
		f.target.UpdateDataMonster().SetAggression(0)
		f.target.ClearActionStack()
		f.target.MonsterPushAction(ai.ACTION_WAIT, noxServer.Frame()+250000)
	}
	if f.mode == "blue-npc" {
		f.id = spell.SPELL_CLEANSING_MANA_FLAME
		if f.hostMana == 0 {
			e2eError(fmt.Errorf("blue flame requires actual stock Wizard mana"))
			return
		}
	} else {
		// Durability is setup only, not an injected damage outcome.
		asObjectS(f.target).SetMaxHealth(2000)
	}
	noxServer.ObjectsAddPending()
	if !noxServer.S().IsEnemyTo(f.target, f.caster.FindOwnerChainPlayer()) || len(f.ownedFlames()) != 0 {
		e2eError(fmt.Errorf("Cleansing Flame requires enemy units without a prior owned flame"))
		return
	}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, ptr := range []unsafe.Pointer{unsafe.Pointer(f.caster), unsafe.Pointer(f.target),
			f.caster.UpdateData, f.target.UpdateData, unsafe.Pointer(f.target.HealthData)} {
			if uintptr(ptr) <= math.MaxUint32 {
				e2eError(fmt.Errorf("Cleansing Flame unit/update/health below 4 GiB: %p", ptr))
				return
			}
		}
	}
	noxServer.Audio.OnSound(f.observeSound)
	noxServer.TickHook(f.observeTick)
}

func (f *e2eCleansingFlameFixture) beginCast() {
	if !e2eObjectInWorld(f.target) || noxClient.Objs.ByNetCode(uint16(noxServer.GetUnitNetCode(f.target))) == nil {
		e2eError(fmt.Errorf("Cleansing Flame target was not network-published"))
		return
	}
	f.health, f.frame, f.active = f.target.HealthData.Cur, noxServer.Frame(), true
	if f.target == f.host {
		f.mana = f.host.UpdateDataPlayer().ManaCur
		f.previousMana = f.mana
	}
	if f.mode != "red-player" {
		f.caster.SetDir(server.DirFromVec(f.target.WorldPosition.Sub(f.caster.WorldPosition)))
		f.caster.MonsterPushAction(ai.ACTION_CAST_SPELL_ON_OBJECT, uint32(f.id), 0, f.target)
		return
	}
	// E2E steps run before the server tick clears Kind1. Use its normal
	// callback queue so the real cast packet survives that reset and is
	// consumed by the host's following client update. Do not replay or
	// synthesize a prediction packet, or change the production reset.
	noxServer.TickCallback(func() {
		api := noxServer.noxScriptP()
		api.CastSpellLvl(nsp.Spell("SPELL_CLEANSING_FLAME"), f.level, api.toObj(f.caster), api.toObj(f.target))
		noxServer.ObjectsAddPending()
	})
}

func (f *e2eCleansingFlameFixture) observeSound(id sound.ID, kind int, source *server.Object, _ types.Pointf) {
	if !f.active {
		return
	}
	if id == sound.ID(228) && f.mode == "blue-npc" {
		for i := range f.flames {
			p := &f.flames[i]
			if source == p.obj && e2eFistInWorld(p.obj, p.wire, p.script) &&
				f.host.UpdateDataPlayer().ManaCur < f.previousMana {
				if kind != 0 || f.host.HealthData.Cur != f.health {
					e2eError(fmt.Errorf("blue flame changed HP or used non-object drain audio"))
					return
				}
				f.hit = true
				e2eLog.Printf("CLEANSING FLAME MANA HIT: flame=%p mana=%d->%d HP=%d elapsed=%d",
					source, f.previousMana, f.host.UpdateDataPlayer().ManaCur, f.health, noxServer.Frame()-f.frame)
				return
			}
		}
		return
	}
	if id != sound.SoundCleansingFlameCast || source != f.caster {
		return
	}
	f.castAudio++
	if kind != 0 || f.castAudio != 1 {
		e2eError(fmt.Errorf("Cleansing Flame cast audio mismatch"))
		return
	}
	if f.mode != "red-player" {
		ud := f.caster.UpdateDataMonster()
		head := ud.AIStackHead()
		if head == nil || head.Type() != ai.ACTION_CAST_SPELL_ON_OBJECT || head.ArgObj(2) != f.target ||
			head.ArgU32(0) != uint32(f.id) || ud.AnimationFrameTicks != 0 || uint32(ud.AnimationFrame) != ud.MonsterDef.MissileAttackFrame {
			e2eError(fmt.Errorf("Cleansing Flame NPC bypassed natural animation/cast-frame"))
			return
		}
		f.natural = true
	}
	owned := f.ownedFlames()
	if len(owned) == 0 || len(owned) > 48 || len(f.flames) != 0 {
		e2eError(fmt.Errorf("Cleansing Flame produced %d owned objects", len(owned)))
		return
	}
	now, fps := noxServer.Frame(), noxServer.TickRate()
	for _, obj := range owned {
		blue := strings.Contains(obj.ObjectTypeC().ID(), "Blue")
		if blue != (f.mode == "blue-npc") || obj.ObjOwner != f.caster ||
			obj.Update != legacy.Get_nox_xxx_updateFlameCleanse_53D510() || obj.InUpdateList == 0 ||
			!obj.Class().Has(object.ClassClientPredict) || obj.LinearDrag != 0 ||
			obj.FacingDirection != obj.NextFacingDirection || obj.StateFrame-now < 3*fps || obj.StateFrame-now > 6*fps {
			e2eError(fmt.Errorf("Cleansing Flame lost stock type/owner/update/prediction/lifetime contract"))
			return
		}
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(obj)) <= math.MaxUint32 {
			e2eError(fmt.Errorf("Cleansing Flame object below 4 GiB"))
			return
		}
		f.flames = append(f.flames, e2eCleansingFlameRecord{
			obj: obj, wire: obj.NetCode, script: obj.ScriptIDVal, kind: obj.TypeInd,
			deadline: obj.StateFrame, last: now, direction: obj.FacingDirection,
			position: obj.WorldPosition, velocity: obj.HorizontalVelocity,
			input: e2eCleansingFlameInput(obj, now),
		})
	}
	e2eLog.Printf("CLEANSING FLAME CAST: mode=%s requested=%d caster=%p target=%p flames=%d HP=%d mana=%d natural-NPC=%t",
		f.mode, f.level, f.caster, f.target, len(f.flames), f.health, f.mana, f.natural)
}

func (f *e2eCleansingFlameFixture) observeTick() {
	if !f.active || len(f.flames) == 0 {
		return
	}
	now := noxServer.Frame()
	for i := range f.flames {
		p := &f.flames[i]
		if p.removed {
			continue
		}
		if e2eFistInWorld(p.obj, p.wire, p.script) {
			if p.obj.Flags().Has(object.FlagDestroyed) {
				if p.termination == "" {
					p.termination = e2eCleansingFlameTermination(p.input, p.deadline, p.obj.DeletionMarkedFrame)
					if p.termination == "" {
						e2eError(fmt.Errorf("Cleansing Flame unexplained deletion: wire=%d deleted=%d deadline=%d snapshot=%+v", p.wire, p.obj.DeletionMarkedFrame, p.deadline, p.input))
						return
					}
					e2eLog.Printf("CLEANSING FLAME TERMINATION: mode=%s requested=%d wire=%d cause=%s deleted=%d deadline=%d previous-snapshot=%d",
						f.mode, f.level, p.wire, p.termination, p.obj.DeletionMarkedFrame, p.deadline, p.input.frame)
				}
				continue
			}
			p.last = now
			p.moved = p.moved || p.obj.WorldPosition != p.position
			if p.obj.StateFrame != p.deadline || p.obj.ObjOwner != f.caster {
				e2eError(fmt.Errorf("Cleansing Flame update altered deadline/owner"))
				return
			}
			dr := noxClient.Objs.ByNetCode(uint16(p.wire))
			if !p.clientMoved && i < 3 && (now == f.frame+1 || now == f.frame+6 || now == f.frame+12 || now == f.frame+30) {
				// Read-only witnesses distinguish an absent real packet from
				// a replaced secondary callback or a stalled client update.
				e2eLog.Printf("CLEANSING FLAME PREDICTION STATE: mode=%s age=%d flame=%p wire=%d published=%d class=%x server=%v initial=%v velocity=%v drawable=%p",
					f.mode, now-f.frame, p.obj, p.wire, noxServer.GetUnitNetCode(p.obj), uint32(p.obj.Class()), p.obj.WorldPosition, p.position, p.velocity, dr)
				if dr != nil {
					e2eLog.Printf("CLEANSING FLAME DRAWABLE STATE: wire=%d class=%x secondary=%p expected=%p listed=%d client=%v initial=%d,%d velocity=%x,%x damping=%x frame=%d start=%d",
						p.wire, uint32(dr.Class()), dr.SecondaryClientUpdateFuncPtr, legacy.Get_nox_xxx_sprite_4CA540(), dr.InClientUpdateList, dr.WorldPosition,
						dr.EffectReferenceX, dr.EffectReferenceY, dr.PredictionVelocityXBits, dr.PredictionVelocityYBits, dr.PredictionDampingBits, now, dr.AnimationStartFrame)
				}
			}
			if dr != nil && dr.SecondaryClientUpdateFuncPtr == legacy.Get_nox_xxx_sprite_4CA540() && dr.InClientUpdateList != 0 {
				if dr.TypeIDVal != uint32(p.kind) || uint16(dr.EffectDirectionWord) != uint16(p.direction) ||
					dr.EffectReferenceX != uint32(uint16(p.position.X)) || dr.EffectReferenceY != uint32(uint16(p.position.Y)) ||
					dr.PredictionDampingBits != 0 ||
					dr.PredictionVelocityXBits != math.Float32bits(float32(int8(int32(p.velocity.X*16)))*0.0625) ||
					dr.PredictionVelocityYBits != math.Float32bits(float32(int8(int32(p.velocity.Y*16)))*0.0625) {
					e2eError(fmt.Errorf("Cleansing Flame real prediction packet/drawable mismatch"))
					return
				}
				if !p.predicted {
					p.clientPosition, p.predicted = dr.WorldPosition, true
				} else if !p.clientMoved && dr.WorldPosition != p.clientPosition && p.moved {
					// Both server movement and a real client prediction update
					// must be observed; a synthesized packet cannot satisfy this.
					e2eLog.Printf("CLEANSING FLAME PREDICTED: mode=%s flame=%p wire=%d client=%v->%v",
						f.mode, p.obj, p.wire, p.clientPosition, dr.WorldPosition)
					p.clientPosition = dr.WorldPosition
					p.clientMoved = true
				}
			}
			p.input = e2eCleansingFlameInput(p.obj, now)
		} else {
			if p.termination == "" {
				e2eError(fmt.Errorf("Cleansing Flame disappeared without an original delayed-delete witness: wire=%d", p.wire))
				return
			}
			p.removed = true
			if p.termination == "deadline" {
				f.expired++
			} else {
				f.early++
			}
		}
	}
	if f.mode == "blue-npc" {
		f.previousMana = f.host.UpdateDataPlayer().ManaCur
		return
	}
	if !f.hit && f.target.HealthData.Cur < f.health {
		for i := range f.flames {
			p := &f.flames[i]
			if f.target.DamageSource == p.obj && e2eFistInWorld(p.obj, p.wire, p.script) &&
				f.target.DamageType == uint32(object.DamageFlame) && f.target.HealthData.Cur != 0 {
				f.hit = true
				e2eLog.Printf("CLEANSING FLAME HP HIT: mode=%s flame=%p HP=%d->%d elapsed=%d",
					f.mode, p.obj, f.health, f.target.HealthData.Cur, now-f.frame)
				return
			}
		}
	}
}

func (f *e2eCleansingFlameFixture) predicted() bool {
	for _, p := range f.flames {
		if p.predicted && p.moved && p.clientMoved {
			return true
		}
	}
	return false
}

func (f *e2eCleansingFlameFixture) clientHit() bool {
	if !f.hit {
		return false
	}
	if f.mode == "red-player" {
		dr := noxClient.Objs.ByNetCode(uint16(noxServer.GetUnitNetCode(f.target)))
		if dr == nil {
			return false
		}
		delta, ok := legacy.HealthChangeForDrawable(dr.NetCode32)
		return ok && delta < 0
	}
	slot := 0
	if f.mode == "blue-npc" {
		slot = 1
	}
	meter, ready := e2eClientHUDMeter(slot)
	baseline := f.health
	if slot == 1 {
		baseline = f.mana
	}
	return ready && meter.Current < uint32(baseline)
}

func (f *e2eCleansingFlameFixture) complete() bool {
	if age := noxServer.Frame() - f.frame; age == 100 || age == 200 || age == 360 || age == 500 || age == 660 {
		world, client := 0, 0
		for _, p := range f.flames {
			if e2eFistInWorld(p.obj, p.wire, p.script) {
				world++
			}
			if noxClient.Objs.ByNetCode(uint16(p.wire)) != nil {
				client++
			}
		}
		castAction := false
		if f.mode != "red-player" {
			castAction = f.caster.MonsterActionIsScheduled(ai.ACTION_CAST_SPELL_ON_OBJECT)
		}
		e2eLog.Printf("CLEANSING FLAME REMOVAL STATE: mode=%s requested=%d age=%d spawned=%d expired=%d early=%d owned=%d world=%d client=%d hit=%t predicted=%t natural-NPC=%t cast-action=%t",
			f.mode, f.level, age, len(f.flames), f.expired, f.early, len(f.ownedFlames()), world, client,
			f.hit, f.predicted(), f.natural, castAction)
	}
	if !f.hit || !f.predicted() || f.castAudio != 1 || f.expired+f.early != len(f.flames) ||
		!e2eCleansingFlameTerminationsComplete(f.flames, f.expired, f.early) || len(f.ownedFlames()) != 0 ||
		f.mode != "red-player" && (!f.natural || f.caster.MonsterActionIsScheduled(ai.ACTION_CAST_SPELL_ON_OBJECT)) {
		return false
	}
	for _, p := range f.flames {
		if !p.removed || e2eFistInWorld(p.obj, p.wire, p.script) || noxClient.Objs.ByNetCode(uint16(p.wire)) != nil {
			return false
		}
	}
	f.verified = true
	e2eLog.Printf("CLEANSING FLAME COMPLETE: mode=%s requested=%d spawned=%d expired=%d early=%d HP=%d->%d owner/world/drawable=removed natural-NPC=%t",
		f.mode, f.level, len(f.flames), f.expired, f.early, f.health, f.target.HealthData.Cur, f.natural)
	return true
}

func (f *e2eCleansingFlameFixture) cleanup() {
	if !f.verified {
		e2eError(fmt.Errorf("Cleansing Flame cleanup requires verified natural results"))
		return
	}
	f.active = false
	if f.caster != f.host {
		noxServer.DelayedDelete(f.caster)
	} else {
		noxServer.DelayedDelete(f.target)
	}
	asObjectS(f.host).SetPos(f.original)
	f.host.HorizontalVelocity, f.host.MovementForce, f.host.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
	if f.mode == "red-npc" {
		asObjectS(f.host).SetMaxHealth(int(f.hostMax))
		asObjectS(f.host).SetHealth(int(f.hostHP))
	}
	if f.mode == "blue-npc" {
		asObjectS(f.host).SetMana(int(f.hostMana))
	}
}

// Script acceptance and normal NPC CAST_ON_OBJECT animation use stock
// objects, RNG, physics, collision, prediction and expiry. This does not
// simulate player incantation/mana spending or autonomous AI spell choice.
func (sc *e2eScenario) CheckCleansingFlameSpell(level int, mode, name string) {
	if !e2eCleansingFlameMode(level, mode) {
		e2eError(fmt.Errorf("invalid Cleansing Flame mode/level %s/%d", mode, level))
		return
	}
	f := &e2eCleansingFlameFixture{level: level, mode: mode}
	sc.addWhen(0, name+" prepare", 1200, func() bool {
		host := noxServer.Players.HostUnit()
		return host != nil && host.Buffs == 0 && noxClient.ClientPlayerUnit() != nil && nox_client_isConnected()
	}, f.prepare)
	sc.Wait(12, name+" publish units")
	sc.add(0, name+" cast", f.beginCast)
	sc.addWhen(1, name+" real moving prediction", 180, f.predicted, func() {})
	sc.CaptureMagicFrame(name + " actual flame frame")
	sc.addWhen(1, name+" actual collision and client replay", 300, f.clientHit, func() {})
	sc.CaptureMagicFrame(name + " actual collision frame")
	sc.addWhen(1, name+" natural expiry", 600, f.complete, func() {})
	sc.add(0, name+" cleanup", f.cleanup)
	sc.Wait(3, name+" cleanup complete")
}
