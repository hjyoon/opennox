package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func pauseFXTestRuntime57AF30() pauseFXRuntime57AF30 {
	return pauseFXRuntime57AF30{
		isPaused:         func() bool { return false },
		newObject:        func(string) *server.Object { return nil },
		createAt:         func(*server.Object, *server.Object, types.Pointf) {},
		freeObject:       func(*server.Object) {},
		pointFX:          func(netmsg.Op, types.Pointf) {},
		audio:            func(sound.ID, *server.Object, int, uint32) {},
		loadString:       func(strman.ID, string, int) string { return "" },
		sendLine:         func(*server.Object, string) {},
		setPlayerState:   func(*server.Object, server.PlayerState) bool { return false },
		setPause:         func(bool) {},
		ticks:            func() uint64 { return 0 },
		delayedDelete:    func(*server.Object) {},
		bookRewardActive: func() bool { return false },
	}
}

func TestPauseFXStart57AF30LevelUpPreservesNativeObjectsAndOrder(t *testing.T) {
	unit := &server.Object{WorldPosition: types.Pointf{X: 12.5, Y: 34.5}, NetCode: 0xfedcba98}
	var update server.PlayerUpdateData
	unit.UpdateData = unsafe.Pointer(&update)
	effect := new(server.Object)
	state := pauseFXState57AF30{}
	runtime := pauseFXTestRuntime57AF30()
	var events []string
	runtime.isPaused = func() bool {
		events = append(events, "paused")
		return false
	}
	runtime.newObject = func(id string) *server.Object {
		events = append(events, "new")
		if id != pauseFXLevelUpObject57AF30 {
			t.Fatalf("object ID = %q", id)
		}
		return effect
	}
	runtime.createAt = func(gotEffect, owner *server.Object, pos types.Pointf) {
		events = append(events, "create")
		if gotEffect != effect || owner != nil || pos != unit.Pos() {
			t.Fatalf("create = %p/%p/%v, want %p/nil/%v", gotEffect, owner, pos, effect, unit.Pos())
		}
	}
	runtime.pointFX = func(op netmsg.Op, pos types.Pointf) {
		events = append(events, "point")
		if op != pauseFXPointOpcode57AF30 || pos != unit.Pos() {
			t.Fatalf("point FX = %d/%v", op, pos)
		}
	}
	runtime.audio = func(id sound.ID, got *server.Object, kind int, code uint32) {
		events = append(events, "audio")
		if id != pauseFXLevelUpSound57AF30 || got != unit || kind != 2 || code != unit.NetCode {
			t.Fatalf("audio = %d/%p/%d/%08x", id, got, kind, code)
		}
	}
	runtime.loadString = func(id strman.ID, path string, line int) string {
		events = append(events, "string")
		if id != pauseFXLevelUpMessage57AF30 || path != pauseFXLevelUpMessagePath57AF30 || line != pauseFXLevelUpMessageLine57AF30 {
			t.Fatalf("string = %q/%q/%d", id, path, line)
		}
		return "level-up"
	}
	runtime.sendLine = func(got *server.Object, message string) {
		events = append(events, "line")
		if got != unit || message != "level-up" {
			t.Fatalf("line = %p/%q", got, message)
		}
	}
	runtime.setPlayerState = func(got *server.Object, playerState server.PlayerState) bool {
		events = append(events, "state")
		if got != unit || playerState != server.PlayerStateRecoil {
			t.Fatalf("player state = %p/%d", got, playerState)
		}
		return true
	}
	runtime.setPause = func(value bool) {
		events = append(events, "pause")
		if !value || !state.active {
			t.Fatalf("pause = %t while active = %t", value, state.active)
		}
		if update.AnimationFrame != 4 {
			t.Fatalf("animation frame at pause = %d, want 4", update.AnimationFrame)
		}
	}
	runtime.ticks = func() uint64 {
		events = append(events, "ticks")
		return 0x123456789abcdef0
	}

	pauseFXStart57AF30(&state, unit, 0, runtime)

	wantEvents := []string{"paused", "new", "create", "point", "audio", "string", "line", "state", "pause", "ticks"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %q, want %q", events, wantEvents)
	}
	if !state.active || !state.timed || state.mode != 0 || state.started != 0x123456789abcdef0 || state.unit != unit || state.effect != effect {
		t.Fatalf("state = %+v, want active timed level-up state", state)
	}
}

func TestPauseFXStart57AF30ReadsLiveUnitAndKeepsAnimationTarget(t *testing.T) {
	var units [7]server.Object
	var updates [8]server.PlayerUpdateData
	for i := range units {
		units[i].WorldPosition = types.Pointf{X: float32(10 + i), Y: float32(20 + i)}
		units[i].NetCode = uint32(1000 + i)
		units[i].UpdateData = unsafe.Pointer(&updates[i])
	}
	state := pauseFXState57AF30{}
	effect := new(server.Object)
	runtime := pauseFXTestRuntime57AF30()
	runtime.newObject = func(id string) *server.Object {
		state.unit = &units[1]
		return effect
	}
	runtime.createAt = func(_ *server.Object, _ *server.Object, pos types.Pointf) {
		if want := units[1].Pos(); pos != want {
			t.Errorf("effect position = %v, want %v", pos, want)
		}
		state.unit = &units[2]
	}
	runtime.pointFX = func(_ netmsg.Op, pos types.Pointf) {
		if want := units[2].Pos(); pos != want {
			t.Errorf("point effect position = %v, want %v", pos, want)
		}
		state.unit = &units[3]
	}
	runtime.audio = func(_ sound.ID, unit *server.Object, _ int, netCode uint32) {
		if unit != &units[3] || netCode != units[3].NetCode {
			t.Errorf("audio unit and net code = %p/%d, want %p/%d", unit, netCode, &units[3], units[3].NetCode)
		}
		state.unit = &units[4]
	}
	runtime.loadString = func(_ strman.ID, _ string, _ int) string {
		state.unit = &units[5]
		return "level-up"
	}
	runtime.sendLine = func(unit *server.Object, _ string) {
		if unit != &units[5] {
			t.Errorf("message unit = %p, want %p", unit, &units[5])
		}
		state.unit = &units[6]
	}
	runtime.setPlayerState = func(unit *server.Object, state server.PlayerState) bool {
		if unit != &units[6] || state != server.PlayerStateRecoil {
			t.Errorf("recoil requested for unit and state %p/%d, want %p/%d", unit, state, &units[6], server.PlayerStateRecoil)
		}
		unit.UpdateData = unsafe.Pointer(&updates[7])
		return true
	}
	pauseFXStart57AF30(&state, &units[0], 0, runtime)
	if got, replacement := updates[6].AnimationFrame, updates[7].AnimationFrame; got != 4 || replacement != 0 {
		t.Errorf("animation frames = %d and %d, want 4 on the original update record and 0 on the replacement", got, replacement)
	}
}

func TestPauseFXStart57AF30ModesAndMissingUnit(t *testing.T) {
	t.Run("oblivion", func(t *testing.T) {
		unit := &server.Object{WorldPosition: types.Pointf{X: 1, Y: 2}}
		effect := new(server.Object)
		state := pauseFXState57AF30{}
		runtime := pauseFXTestRuntime57AF30()
		pointCalls := 0
		runtime.newObject = func(id string) *server.Object {
			if id != pauseFXOblivionObject57AF30 {
				t.Fatalf("object ID = %q", id)
			}
			return effect
		}
		runtime.pointFX = func(op netmsg.Op, pos types.Pointf) {
			pointCalls++
			if op != pauseFXPointOpcode57AF30 || pos != unit.Pos() {
				t.Fatalf("point FX = %d/%v", op, pos)
			}
		}
		runtime.audio = func(sound.ID, *server.Object, int, uint32) { t.Fatal("audio called") }
		runtime.loadString = func(strman.ID, string, int) string { t.Fatal("string loaded"); return "" }
		runtime.sendLine = func(*server.Object, string) { t.Fatal("line sent") }
		pauseFXStart57AF30(&state, unit, 1, runtime)
		if pointCalls != 1 || !state.active || !state.timed || state.mode != 1 || state.effect != effect {
			t.Fatalf("oblivion state = %+v, point calls = %d", state, pointCalls)
		}
	})

	t.Run("reuse", func(t *testing.T) {
		unit := &server.Object{WorldPosition: types.Pointf{X: 7, Y: 8}}
		effect := new(server.Object)
		state := pauseFXState57AF30{unit: unit, effect: effect}
		runtime := pauseFXTestRuntime57AF30()
		createCalls := 0
		runtime.newObject = func(string) *server.Object { t.Fatal("object created"); return nil }
		runtime.createAt = func(gotEffect, owner *server.Object, pos types.Pointf) {
			createCalls++
			if gotEffect != effect || owner != nil || pos != unit.Pos() {
				t.Fatalf("create = %p/%p/%v", gotEffect, owner, pos)
			}
		}
		runtime.pointFX = func(netmsg.Op, types.Pointf) { t.Fatal("point FX sent") }
		pauseFXStart57AF30(&state, nil, 2, runtime)
		if createCalls != 1 || !state.active || state.timed || state.mode != 2 || state.unit != unit || state.effect != effect {
			t.Fatalf("reuse state = %+v, create calls = %d", state, createCalls)
		}
	})

	t.Run("allocation removes the unit", func(t *testing.T) {
		effect := new(server.Object)
		state := pauseFXState57AF30{}
		runtime := pauseFXTestRuntime57AF30()
		runtime.newObject = func(string) *server.Object {
			state.unit = nil
			return effect
		}
		freeCalls := 0
		runtime.freeObject = func(got *server.Object) {
			freeCalls++
			if got != effect {
				t.Fatalf("freed effect = %p", got)
			}
		}
		runtime.createAt = func(*server.Object, *server.Object, types.Pointf) { t.Fatal("effect created") }
		runtime.pointFX = func(netmsg.Op, types.Pointf) { t.Fatal("point FX sent") }
		runtime.audio = func(sound.ID, *server.Object, int, uint32) { t.Fatal("audio called") }
		runtime.setPlayerState = func(*server.Object, server.PlayerState) bool { t.Fatal("player state set"); return false }
		pauseFXStart57AF30(&state, new(server.Object), 0, runtime)
		if freeCalls != 1 || !state.active || !state.timed || state.effect != nil || state.unit != nil {
			t.Fatalf("missing-unit state = %+v, free calls = %d", state, freeCalls)
		}
	})
}

func TestPauseFXStart57AF30HonorsActiveAndGlobalPauseGuards(t *testing.T) {
	for _, test := range []struct {
		name   string
		state  pauseFXState57AF30
		paused bool
	}{
		{name: "active", state: pauseFXState57AF30{active: true}},
		{name: "paused", paused: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			runtime := pauseFXTestRuntime57AF30()
			calls := 0
			runtime.isPaused = func() bool {
				calls++
				return test.paused
			}
			runtime.newObject = func(string) *server.Object {
				calls++
				return nil
			}
			before := test.state
			pauseFXStart57AF30(&test.state, new(server.Object), 0, runtime)
			wantCalls := 1
			if before.active {
				wantCalls = 0
			}
			if calls != wantCalls || test.state != before {
				t.Fatalf("calls/state = %d/%+v, want %d/%+v", calls, test.state, wantCalls, before)
			}
		})
	}
}

func TestPauseFXFinish57B0A0RestoresPlayerAndPause(t *testing.T) {
	unit := &server.Object{WorldPosition: types.Pointf{X: 45, Y: 67}}
	effect := new(server.Object)
	state := pauseFXState57AF30{active: true, timed: true, mode: 0, started: 99, unit: unit, effect: effect}
	runtime := pauseFXTestRuntime57AF30()
	var events []string
	runtime.pointFX = func(op netmsg.Op, pos types.Pointf) {
		events = append(events, "point")
		if op != pauseFXPointOpcode57AF30 || pos != unit.Pos() {
			t.Fatalf("point FX = %d/%v", op, pos)
		}
	}
	runtime.delayedDelete = func(got *server.Object) {
		events = append(events, "delete")
		if got != effect {
			t.Fatalf("deleted effect = %p", got)
		}
	}
	runtime.setPlayerState = func(got *server.Object, playerState server.PlayerState) bool {
		events = append(events, "state")
		if got != unit || playerState != server.PlayerState13 {
			t.Fatalf("player state = %p/%d", got, playerState)
		}
		return false
	}
	runtime.bookRewardActive = func() bool {
		events = append(events, "book")
		return false
	}
	runtime.setPause = func(value bool) {
		events = append(events, "pause")
		if value {
			t.Fatal("pause enabled while finishing")
		}
	}

	pauseFXFinish57B0A0(&state, runtime)

	wantEvents := []string{"point", "delete", "state", "book", "pause"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %q, want %q", events, wantEvents)
	}
	if state.active || state.unit != nil || state.effect != nil || !state.timed || state.mode != 0 || state.started != 99 {
		t.Fatalf("finished state = %+v", state)
	}
}

func TestPauseFXFinish57B0A0RestoresLiveUnitAfterEffectCallbacks(t *testing.T) {
	var first, second, third, effect server.Object
	state := pauseFXState57AF30{active: true, mode: 0, unit: &first, effect: &effect}
	runtime := pauseFXTestRuntime57AF30()
	runtime.pointFX = func(netmsg.Op, types.Pointf) { state.unit = &second }
	runtime.delayedDelete = func(*server.Object) { state.unit = &third }
	var restored *server.Object
	runtime.setPlayerState = func(unit *server.Object, _ server.PlayerState) bool {
		restored = unit
		return true
	}
	pauseFXFinish57B0A0(&state, runtime)
	if restored != &third || state.unit != nil || state.effect != nil || state.active {
		t.Fatalf("restored unit = %p, want %p, finished state = %+v", restored, &third, state)
	}
}

func TestPauseFXFinish57B0A0KeepsPauseDuringBookReward(t *testing.T) {
	state := pauseFXState57AF30{active: true, mode: 2}
	runtime := pauseFXTestRuntime57AF30()
	runtime.bookRewardActive = func() bool { return true }
	runtime.setPause = func(bool) { t.Fatal("pause changed") }
	pauseFXFinish57B0A0(&state, runtime)
	if state.active {
		t.Fatal("state remained active")
	}
}

func TestPauseFXExpired57B140UsesStrictFiveSecondBoundary(t *testing.T) {
	for _, start := range []uint64{100, 0x12345678fffffff0} {
		state := pauseFXState57AF30{timed: true, started: start}
		if pauseFXExpired57B140(&state, func() uint64 { return start + 5000 }) {
			t.Fatal("expired at the exact boundary")
		}
		if !pauseFXExpired57B140(&state, func() uint64 { return start + 5001 }) {
			t.Fatal("did not expire after the boundary")
		}
	}
}

func TestPauseFXExpired57B140SkipsClockForUntimedReward(t *testing.T) {
	oldState, oldClock := pauseFXStateNative57AF30, PlatformTicks
	t.Cleanup(func() { pauseFXStateNative57AF30, PlatformTicks = oldState, oldClock })
	pauseFXStateNative57AF30 = pauseFXState57AF30{active: true, mode: 2}
	clockReads := 0
	PlatformTicks = func() uint64 {
		clockReads++
		return 6500
	}
	if expired := PauseFXExpired_57B140(); expired || clockReads != 0 {
		t.Errorf("untimed reward expiration = %t, clock reads = %d, want false and zero reads", expired, clockReads)
	}
}
