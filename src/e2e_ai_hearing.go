package opennox

import (
	"context"
	"fmt"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// The source event is a diagnostic stimulus through the real audio binding.
// SightRange=0 is an ordinary diagnostic map property. Auditory admission and
// reaction must precede any visual enemy; no hearing fields, AI actions,
// sound flags or clocks are set.
type e2eAIHearingFixture struct {
	kind, mode                   string
	host, unit                   *server.Object
	original, sourcePosition     types.Pointf
	sound                        sound.ID
	flags, score, kindCode       int
	armed, emittedFrame          uint32
	hostHP, unitHP               uint16
	faceAtEmit                   server.Dir16
	requested, emitted, queued   bool
	scheduled                    bool
	heard, reacted, visual, done bool
	audioEvents                  int
}

func init() {
	if e2ePlay == "" {
		return
	}
	var current *e2eAIHearingFixture
	installed := false
	noxConsole.Register(&console.Command{Token: "e2e-ai-hearing", HelpID: "nohelp", Flags: console.Server | console.NoHelp, Func: func(_ context.Context, _ *console.Console, args []string) bool {
		if len(args) == 1 && args[0] == "finish" {
			if current == nil {
				e2eError(fmt.Errorf("hearing diagnostic was not started"))
			} else {
				current.finish()
			}
			return true
		}
		if len(args) != 3 || args[0] != "start" || (args[1] != "NPC" && args[1] != "Troll") {
			return false
		}
		switch args[2] {
		case "run", "walk", "spell", "private", "friendly-run":
		default:
			return false
		}
		if current != nil && !current.done {
			e2eError(fmt.Errorf("one hearing diagnostic at a time"))
			return true
		}
		current = &e2eAIHearingFixture{kind: args[1], mode: args[2], armed: noxServer.Frame()}
		if !installed {
			installed = true
			noxServer.Audio.OnSound(func(id sound.ID, kind int, source *server.Object, pos types.Pointf) {
				if current != nil && !current.done {
					current.observeAudio(id, kind, source, pos)
				}
			})
			noxServer.TickHook(func() {
				if current != nil && !current.done {
					current.tick()
				}
			})
		}
		return true
	}})
}

func (f *e2eAIHearingFixture) prepare() {
	f.host = noxServer.Players.HostUnit()
	if f.host == nil || f.host.HealthData == nil || f.host.HealthData.Cur == 0 || f.host.Buffs != 0 {
		e2eError(fmt.Errorf("hearing diagnostic needs a living unenchanted host"))
		return
	}
	f.original, f.hostHP = f.host.WorldPosition, f.host.HealthData.Cur
	f.unit = noxServer.NewObjectByTypeID(f.kind)
	if f.unit == nil || f.unit.UpdateData == nil || f.unit.HealthData == nil {
		e2eError(fmt.Errorf("missing stock hearing body %s", f.kind))
		return
	}
	from, to, err := e2eAIFirstAttackArena(f.host, max(f.host.Shape.Circle.Radius, f.unit.Shape.Circle.Radius)+12, false)
	if err != nil {
		e2eError(err)
		return
	}
	asObjectS(f.host).SetPos(to)
	f.host.HorizontalVelocity, f.host.MovementForce, f.host.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
	var owner server.Obj
	if f.mode == "friendly-run" {
		owner = f.host
	}
	noxServer.CreateObjectAt(f.unit, owner, from)
	noxServer.ObjectsAddPending()
	asObjectS(f.unit).SetAggression(0.83)
	d := f.unit.UpdateDataMonster()
	stockSight := d.SightRange
	d.SightRange = 0
	f.unit.SetDir(server.DirFromVec(from.Sub(to)))
	f.unitHP = f.unit.HealthData.Cur
	if d.CurrentEnemy != nil || d.PreferredEnemy != nil || d.HeardSoundID != 0 || d.HeardSoundFrame != 0 || !legacy.ObjectIsAliveForAI_528190(f.unit) {
		e2eError(fmt.Errorf("stock hearing body not initially clean/killable: %s/%s", f.kind, f.mode))
		return
	}
	for _, pointer := range []unsafe.Pointer{unsafe.Pointer(f.unit), f.unit.UpdateData, unsafe.Pointer(f.host)} {
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
			e2eError(fmt.Errorf("hearing body/data must have native pointers above4GiB"))
			return
		}
	}
	walk := f.mode == "walk"
	candidates := []sound.ID{sound.SoundRunOnDirt, sound.SoundRunOnStone, sound.SoundRunOnWood, sound.SoundRunOnSnow, sound.SoundRunOnMud, sound.SoundRunOnWater}
	if walk {
		candidates = []sound.ID{sound.SoundWalkOnDirt, sound.SoundWalkOnStone, sound.SoundWalkOnWood, sound.SoundWalkOnSnow, sound.SoundWalkOnMud, sound.SoundWalkOnWater}
	} else if f.mode == "spell" {
		candidates = []sound.ID{sound.SoundCleansingFlameCast}
	}
	for _, id := range candidates {
		flags := noxServer.Audio.HearingFlags_501900(id)
		if noxServer.Audio.SampleReferenceCount_501940(id) <= 0 || flags&sound.HearingFromFriendlySources != 0 || (flags&sound.HearingRequireHighAudibility != 0) != walk || (!walk && flags&sound.HearingAllowLowAudibility == 0) {
			continue
		}
		score := noxServer.ai.soundAudibilityPercent_501AF0(id, f.host.WorldPosition, f.unit.WorldPosition)
		if score < 60 || score >= 89 {
			continue
		}
		f.sound, f.flags, f.score = id, flags, score
		break
	}
	if f.sound == 0 || noxServer.S().IsEnemyTo(f.unit, f.host) == (f.mode == "friendly-run") {
		e2eError(fmt.Errorf("stock run/walk descriptor or ordinary hostility unavailable: %s/%s", f.kind, f.mode))
		return
	}
	if f.mode == "run" {
		if err := f.checkLoadedWallHearing(); err != nil {
			e2eError(err)
			return
		}
	}
	if f.mode == "private" {
		f.kindCode = 2
	}
	f.armed = noxServer.Frame()
	e2eLog.Printf("AI HEARING PREPARED: body=%s mode=%s unit=%p update=%p source=%p from=%v to=%v stock-sight=%g diagnostic-sight=0 aggression=%g sound=%d/%s flags=%#x max-distance=%d score=%d hostile=%t stack=%v heard-fields=untouched", f.kind, f.mode, f.unit, d, f.host, from, to, stockSight, d.Aggression, f.sound, f.sound, f.flags, noxServer.Audio.MaxDist(f.sound), f.score, noxServer.S().IsEnemyTo(f.unit, f.host), d.GetAIStack())
}

// Check audible and inaudible results after attenuation by stock map walls.
func (f *e2eAIHearingFixture) checkLoadedWallHearing() error {
	const flags = server.MapTraceIncludeDoors | server.MapTraceIgnoreWindows
	const threshold = 20 // GAME.EXE 0050D0C0 for HearingAllowLowAudibility.
	world := noxServer
	origin := f.unit.Pos()
	event := MonsterSoundEvent{soundID: f.sound, position: f.host.Pos()}
	if got := world.ai.monsterSoundAudibility_50D000(f.unit, &event); got != f.score {
		return fmt.Errorf("%s open hearing ray returned %d, want %d", f.kind, got, f.score)
	}
	maxDistance := float32(world.Audio.MaxDist(f.sound))
	for _, ratio := range []float32{0.4, 0.7} {
		found := false
		for i := range 16 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 8)
			event.position = origin.Add(types.Ptf(float32(cos)*maxDistance*ratio, float32(sin)*maxDistance*ratio))
			cell := image.Pt(-1, -1)
			if world.MapTraceRayAt(origin, event.position, nil, &cell, flags) {
				continue
			}
			wall := world.Walls.GetWallAtGrid(cell)
			if wall == nil {
				continue
			}
			clear := world.ai.soundAudibilityPercent_501AF0(f.sound, event.position, origin)
			if clear < threshold {
				continue
			}
			want := clear / 2
			if want < threshold {
				want = -1
			}
			if got := world.ai.monsterSoundAudibility_50D000(f.unit, &event); got != want {
				return fmt.Errorf("%s hearing across wall %v returned %d, want %d (open score %d)", f.kind, cell, got, want, clear)
			}
			e2eLog.Printf("AI HEARING WALL: body=%s cell=%v direction=%d tile=%d flags=%#x material-flags=%#x source=%v listener=%v score=%d attenuated=%d result=%d",
				f.kind, cell, wall.Direction, wall.TileIndex, uint32(wall.WallFlags), world.Walls.DefinitionSlot_410D40(int(wall.TileIndex)).Flags,
				event.position, origin, clear, clear/2, want)
			found = true
			break
		}
		if !found {
			return fmt.Errorf("%s hearing fixture found no map wall at %.1f of the sound range", f.kind, ratio)
		}
	}
	return nil
}

func (f *e2eAIHearingFixture) observeAudio(id sound.ID, kind int, source *server.Object, pos types.Pointf) {
	if !f.requested || id != f.sound || source != f.host || kind != f.kindCode {
		return
	}
	f.audioEvents++
	f.emitted, f.emittedFrame, f.sourcePosition = true, noxServer.Frame(), pos
	for event := noxServer.ai.soundEventHead; event != nil; event = event.nextEvent {
		if event.soundID == id && event.source == source && event.position == pos && event.eventFrame == f.emittedFrame {
			f.queued = true
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(event)) <= math.MaxUint32 {
				e2eError(fmt.Errorf("hearing queue record must preserve native pointers"))
				return
			}
		}
	}
	e2eLog.Printf("AI HEARING AUDIO: body=%s mode=%s id=%d flags=%#x kind=%d actual-event=true actual-listen-queue=%t frame=%d source=%p pos=%v", f.kind, f.mode, id, f.flags, kind, f.queued, f.emittedFrame, source, pos)
}

func (f *e2eAIHearingFixture) tick() {
	if f.unit == nil {
		host := noxServer.Players.HostUnit()
		if host != nil && host.HealthData != nil && host.HealthData.Cur != 0 && host.Buffs == 0 {
			f.prepare()
		} else if noxServer.Frame()-f.armed >= 30 && (noxServer.Frame()-f.armed)%30 == 0 {
			var hp uint16
			var buffs uint32
			if host != nil {
				buffs = host.Buffs
				if host.HealthData != nil {
					hp = host.HealthData.Cur
				}
			}
			e2eLog.Printf("AI HEARING WAIT: body=%s mode=%s host=%p HP=%d buffs=%#x elapsed=%d", f.kind, f.mode, host, hp, buffs, noxServer.Frame()-f.armed)
		}
		return
	}
	if f.host == nil || f.unit.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
		return
	}
	if !f.requested && noxServer.Frame()-f.armed >= 8 {
		f.requested = true
		f.faceAtEmit = f.unit.FacingDirection
		noxServer.Audio.EventObj(f.sound, f.host, f.kindCode, f.host.NetCode)
	}
	d := f.unit.UpdateDataMonster()
	if f.emitted && f.mode != "run" && f.mode != "spell" && noxServer.Frame()-f.emittedFrame > 2 {
		// The original event is no longer eligible after two frames. Observe
		// that complete window before a later visual encounter can interfere.
		defer f.finish()
	}
	if !f.scheduled {
		f.visual = f.visual || d.CurrentEnemy != nil || d.PreferredEnemy != nil
	}
	if !f.emitted || d.HeardSoundFrame < f.emittedFrame || d.HeardSoundFrame-f.emittedFrame > 2 || d.HeardSourceNetCode != f.host.NetCode || d.HeardSoundX != f.sourcePosition.X || d.HeardSoundY != f.sourcePosition.Y {
		return
	}
	if !f.heard {
		f.heard = true
		e2eLog.Printf("AI HEARING DETECTED: body=%s mode=%s sound=%d native-heard=%d source-netcode=%#x score=%d position=%v frame=%d stack=%v", f.kind, f.mode, f.sound, d.HeardSoundID, d.HeardSourceNetCode, d.HeardSoundScore, f.sourcePosition, d.HeardSoundFrame, d.GetAIStack())
	}
	for _, action := range d.GetAIStack() {
		if (action.Type() == ai.ACTION_FACE_LOCATION || action.Type() == ai.ACTION_MOVE_TO) && action.ArgPos(0) == f.sourcePosition {
			if !f.scheduled {
				f.scheduled = true
				e2eLog.Printf("AI HEARING SCHEDULED: body=%s mode=%s action=%s position=%v natural=true current-enemy=%p", f.kind, f.mode, action.Type(), action.ArgPos(0), d.CurrentEnemy)
			}
		}
	}
	target := server.DirFromVec(f.sourcePosition.Sub(f.unit.WorldPosition))
	errorToTarget := func(direction server.Dir16) int {
		delta := (int(byte(direction)) - int(byte(target)) + 256) % 256
		return min(delta, 256-delta)
	}
	if f.scheduled && !f.reacted && d.CurrentEnemy == nil && f.unit.FacingDirection != f.faceAtEmit && errorToTarget(f.unit.FacingDirection) < errorToTarget(f.faceAtEmit) {
		f.reacted = true
		e2eLog.Printf("AI HEARING REACTION: body=%s mode=%s physical-turn=true facing=%d->%d target=%d position=%v natural=true current-enemy=%p", f.kind, f.mode, f.faceAtEmit, f.unit.FacingDirection, target, f.sourcePosition, d.CurrentEnemy)
	}
	if (f.mode == "run" || f.mode == "spell") && f.reacted {
		// Later visual acquisition after turning is a separate natural stage.
		f.finish()
	}
}

func (f *e2eAIHearingFixture) finish() {
	if f.done {
		return
	}
	want := f.mode == "run" || f.mode == "spell"
	if f.unit == nil || f.host == nil || !f.emitted || f.audioEvents != 1 || f.queued != (f.mode != "private") || f.heard != want || f.reacted != want || f.visual || f.host.HealthData.Cur != f.hostHP || f.unit.HealthData.Cur != f.unitHP {
		e2eError(fmt.Errorf("hearing %s/%s failed: emitted=%t events=%d queued=%t heard=%t reacted=%t want=%t visual=%t", f.kind, f.mode, f.emitted, f.audioEvents, f.queued, f.heard, f.reacted, want, f.visual))
		return
	}
	frame := noxServer.Frame()
	path, err := e2eWriteMagicFrame("", noxClient.r.CopyPixBuffer())
	if err != nil {
		e2eError(err)
		return
	}
	e2eLog.Printf("AI HEARING PASS: body=%s mode=%s emitted=true queued=%t heard=%t reaction=%t sight-enemy=false HP=unchanged sound=%d flags=%#x original-score=%d frame=%d path=%s prepared-stock=true earned-campaign-credit=false", f.kind, f.mode, f.queued, f.heard, f.reacted, f.sound, f.flags, f.score, frame, path)
	f.done = true
	noxServer.DelayedDelete(f.unit)
	asObjectS(f.host).SetPos(f.original)
}
