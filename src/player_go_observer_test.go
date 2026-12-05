package opennox

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func noopPlayerGoObserverHooks4E6860() enterObserverModeHooks_4E6860 {
	return enterObserverModeHooks_4E6860{
		abilityActive:        func(*server.Object) int { return 0 },
		isMonsterBot:         func(*server.Object) bool { return false },
		gameFlag:             func(noxflags.GameFlag) bool { return false },
		ensureCrownID:        func() {},
		ensureGameBallID:     func() {},
		crownID:              func() uint32 { return 0 },
		gameBallID:           func() uint32 { return 0 },
		dropCrown:            func(*server.Object, *server.Object, *types.Pointf) {},
		clearOwner:           func(*server.Object) {},
		gameBallDropped:      func() {},
		dropFlag:             func(*server.Object, *server.Object, *types.Pointf) {},
		possessedUnit:        func(*server.Object) *server.Object { return nil },
		clearPossession:      func(*server.Object) {},
		markObserverStatus:   func(*server.Player) {},
		hasMatchOpponents:    func() int { return 1 },
		resetMatchTimer:      func() {},
		resetPlayerScores:    func() {},
		resetTeams:           func() {},
		resetSuddenDeath:     func() {},
		inform:               func(ntype.PlayerInd, byte, uint32) {},
		applyInvisible:       func(*server.Object) {},
		unlockCamera:         func(*server.Object) {},
		leaveMonsterObserver: func(*server.Player) {},
		removeSpawned:        func(*server.Object) {},
		setObserverUpdate:    func(*server.Object) {},
		resetCamping:         func(*server.Object) {},
	}
}

func failPlayerGoObserverHooks4E6860(t *testing.T) enterObserverModeHooks_4E6860 {
	t.Helper()
	h := noopPlayerGoObserverHooks4E6860()
	fail := func(name string) {
		t.Helper()
		t.Fatalf("unexpected %s call", name)
	}
	h.abilityActive = func(*server.Object) int { fail("ability"); return 0 }
	h.isMonsterBot = func(*server.Object) bool { fail("monster-bot"); return false }
	h.gameFlag = func(noxflags.GameFlag) bool { fail("game-flag"); return false }
	h.ensureCrownID = func() { fail("ensure-crown-id") }
	h.ensureGameBallID = func() { fail("ensure-game-ball-id") }
	h.crownID = func() uint32 { fail("crown-id"); return 0 }
	h.gameBallID = func() uint32 { fail("game-ball-id"); return 0 }
	h.dropCrown = func(*server.Object, *server.Object, *types.Pointf) { fail("drop-crown") }
	h.clearOwner = func(*server.Object) { fail("clear-owner") }
	h.gameBallDropped = func() { fail("game-ball-dropped") }
	h.dropFlag = func(*server.Object, *server.Object, *types.Pointf) { fail("drop-flag") }
	h.possessedUnit = func(*server.Object) *server.Object { fail("get-possess"); return nil }
	h.clearPossession = func(*server.Object) { fail("clear-observe") }
	h.markObserverStatus = func(*server.Player) { fail("timestamp") }
	h.hasMatchOpponents = func() int { fail("any-players"); return 0 }
	h.resetMatchTimer = func() { fail("reset-state") }
	h.resetPlayerScores = func() { fail("force-lessons") }
	h.resetTeams = func() { fail("reset-teams") }
	h.resetSuddenDeath = func() { fail("finish-reset") }
	h.inform = func(ntype.PlayerInd, byte, uint32) { fail("inform") }
	h.applyInvisible = func(*server.Object) { fail("enchant") }
	h.unlockCamera = func(*server.Object) { fail("unlock") }
	h.leaveMonsterObserver = func(*server.Player) { fail("leave") }
	h.removeSpawned = func(*server.Object) { fail("remove-spawned") }
	h.setObserverUpdate = func(*server.Object) { fail("set-update") }
	h.resetCamping = func(*server.Object) { fail("reset-camping") }
	return h
}

func TestPlayerGoObserver4E6860Guards(t *testing.T) {
	if got := enterObserverMode_4E6860(nil, 0, 0, failPlayerGoObserverHooks4E6860(t)); got != 1 {
		t.Fatalf("nil player result = %d, want 1", got)
	}
	if got := enterObserverMode_4E6860(&server.Player{}, 0, 0, failPlayerGoObserverHooks4E6860(t)); got != 1 {
		t.Fatalf("nil unit result = %d, want 1", got)
	}

	unit := &server.Object{}
	pl := &server.Player{PlayerUnit: unit}
	h := failPlayerGoObserverHooks4E6860(t)
	h.abilityActive = func(got *server.Object) int {
		if got != unit {
			t.Fatalf("ability unit = %p, want %p", got, unit)
		}
		return 1
	}
	if got := enterObserverMode_4E6860(pl, 0, 0, h); got != 0 {
		t.Fatalf("active ability result = %d, want 0", got)
	}

	h = failPlayerGoObserverHooks4E6860(t)
	h.isMonsterBot = func(got *server.Object) bool {
		if got != unit {
			t.Fatalf("monster-bot unit = %p, want %p", got, unit)
		}
		return true
	}
	if got := enterObserverMode_4E6860(pl, 0, 1, h); got != 0 {
		t.Fatalf("monster-bot result = %d, want 0", got)
	}
}

func TestPlayerGoObserver4E6860OrderReloadsAndWidths(t *testing.T) {
	oldUD := &server.PlayerUpdateData{ActiveGlyphCount: 0xaabbcc07}
	newUD := &server.PlayerUpdateData{ActiveGlyphCount: 9}
	unit := &server.Object{
		ObjClass:      object.ClassPlayer,
		ObjFlags:      object.FlagActive,
		WorldPosition: types.Pointf{X: 1, Y: 2},
		UpdateData:    unsafe.Pointer(oldUD),
	}
	ownedUnit := &server.Object{WorldPosition: types.Pointf{X: 10, Y: 20}}
	crownUnit := &server.Object{WorldPosition: types.Pointf{X: 30, Y: 40}}
	possessUnit := &server.Object{}
	clearUnit := &server.Object{}
	stale := &server.Object{TypeInd: 99}
	crown := &server.Object{TypeInd: 11, OwnedNext: stale}
	ballOwner := &server.Object{}
	ballMarker := &server.Object{}
	ball := &server.Object{
		TypeInd:      22,
		ObjFlags:     object.FlagActive | object.FlagNoCollide,
		ObjOwner:     ballOwner,
		DamageSource: ballMarker,
		OwnedNext:    stale,
	}
	flag := &server.Object{TypeInd: 33, ObjClass: object.ClassFlag}
	ownedUnit.OwnedFirst = crown
	pl := &server.Player{
		PlayerUnit:         unit,
		PlayerInd:          0xe1,
		CameraFollowTarget: &server.Object{},
	}

	var calls []string
	add := func(name string) { calls = append(calls, name) }
	h := noopPlayerGoObserverHooks4E6860()
	h.abilityActive = func(got *server.Object) int {
		add("ability")
		if got != unit {
			t.Fatalf("ability unit = %p, want %p", got, unit)
		}
		unit.UpdateData = unsafe.Pointer(newUD)
		return 2 // GAME.EXE rejects exactly 1, not arbitrary nonzero values.
	}
	h.isMonsterBot = func(got *server.Object) bool {
		add("monster-bot")
		return got != unit
	}
	h.gameFlag = func(flag noxflags.GameFlag) bool {
		add(fmt.Sprintf("flag:%d", flag))
		switch flag {
		case noxflags.GameModeKOTR | noxflags.GameModeCTF | noxflags.GameModeFlagBall:
			return true
		case noxflags.GameModeQuest:
			return false
		case noxflags.GameModeCoop:
			return false
		case noxflags.GameModeFlagBall:
			return true
		default:
			t.Fatalf("unexpected game flag %d", flag)
			return false
		}
	}
	h.ensureCrownID = func() {
		add("ensure-crown-id")
	}
	h.ensureGameBallID = func() {
		add("ensure-game-ball-id")
		pl.PlayerUnit = ownedUnit
	}
	h.crownID = func() uint32 {
		add("crown-id-cached")
		return 11
	}
	ballID := uint32(99)
	h.gameBallID = func() uint32 {
		add("game-ball-id-cached")
		return ballID
	}
	h.dropCrown = func(owner, item *server.Object, pos *types.Pointf) {
		add("drop-crown")
		if owner != ownedUnit || item != crown || pos != &ownedUnit.WorldPosition || *pos != ownedUnit.WorldPosition {
			t.Fatalf("crown drop = (%p, %p, %#v)", owner, item, pos)
		}
		crown.OwnedNext = ball
		pl.PlayerUnit = crownUnit
		ballID = 22
	}
	h.clearOwner = func(item *server.Object) {
		add("clear-owner")
		if item != ball || item.DamageSource != nil || item.ObjFlags != object.FlagActive {
			t.Fatalf("ball state before clear = %#v", item)
		}
		item.ObjOwner = nil
		ball.OwnedNext = flag
	}
	h.gameBallDropped = func() {
		add("game-ball-dropped")
		if ball.ObjOwner != nil {
			t.Fatal("game-ball notification preceded owner clear")
		}
	}
	h.dropFlag = func(owner, item *server.Object, pos *types.Pointf) {
		add("drop-flag")
		if owner != crownUnit || item != flag || pos != &crownUnit.WorldPosition || *pos != crownUnit.WorldPosition {
			t.Fatalf("flag drop = (%p, %p, %#v)", owner, item, pos)
		}
		pl.PlayerUnit = possessUnit
	}
	h.possessedUnit = func(got *server.Object) *server.Object {
		add("get-possess")
		if got != possessUnit {
			t.Fatalf("possess unit = %p, want %p", got, possessUnit)
		}
		pl.PlayerUnit = clearUnit
		return &server.Object{}
	}
	h.clearPossession = func(got *server.Object) {
		add("clear-observe")
		if got != clearUnit {
			t.Fatalf("clear unit = %p, want %p", got, clearUnit)
		}
	}
	h.markObserverStatus = func(got *server.Player) {
		add("timestamp")
		if got != pl {
			t.Fatalf("timestamp player = %p, want %p", got, pl)
		}
	}
	h.hasMatchOpponents = func() int { add("any-players"); return 0 }
	h.resetMatchTimer = func() { add("reset-state") }
	h.resetPlayerScores = func() { add("force-lessons") }
	h.resetTeams = func() { add("reset-teams") }
	h.resetSuddenDeath = func() { add("finish-reset") }
	h.inform = func(ind ntype.PlayerInd, code byte, value uint32) {
		add("inform")
		if ind != 0xe1 || code != 12 || value != 0x89abcdef {
			t.Fatalf("inform = (%d, %d, %#x)", ind, code, value)
		}
	}
	h.applyInvisible = func(got *server.Object) {
		add("enchant")
		if got != unit {
			t.Fatalf("enchant unit = %p, want %p", got, unit)
		}
		unit.ObjFlags = object.Flags(0x80000000)
		unit.WorldPosition = types.Pointf{X: 123.5, Y: -456.25}
	}
	h.unlockCamera = func(got *server.Object) {
		add("unlock")
		if got != unit || unit.ObjFlags != object.Flags(0x80000040) || pl.ViewCenterPos != unit.WorldPosition {
			t.Fatalf("unlock state: unit=%p flags=%#x player=%#v unit-pos=%#v", got, unit.ObjFlags, pl.ViewCenterPos, unit.WorldPosition)
		}
		pl.CameraFollowTarget = nil
	}
	h.leaveMonsterObserver = func(got *server.Player) {
		add("leave")
		if got != pl {
			t.Fatalf("leave player = %p, want %p", got, pl)
		}
	}
	h.removeSpawned = func(got *server.Object) {
		add("remove-spawned")
		if got != unit {
			t.Fatalf("remove-spawned unit = %p, want %p", got, unit)
		}
		oldUD.ActiveGlyphCount = 0xaabbcc2a
	}
	h.setObserverUpdate = func(got *server.Object) {
		add("set-update")
		if got != unit || oldUD.ActiveGlyphCount != 0xaabbcc00 || newUD.ActiveGlyphCount != 9 {
			t.Fatalf("cached update data was not cleared: old=%d new=%d", oldUD.ActiveGlyphCount, newUD.ActiveGlyphCount)
		}
	}
	h.resetCamping = func(got *server.Object) {
		add("reset-camping")
		if got != unit {
			t.Fatalf("reset-camping unit = %p, want %p", got, unit)
		}
	}

	notify := uint32(0x89abcdef)
	if got := enterObserverMode_4E6860(pl, int(notify), 0, h); got != 1 {
		t.Fatalf("result = %d, want 1", got)
	}
	want := []string{
		"ability", "monster-bot", "flag:112", "ensure-crown-id", "ensure-game-ball-id",
		"crown-id-cached", "drop-crown", "crown-id-cached", "game-ball-id-cached",
		"clear-owner", "game-ball-dropped", "crown-id-cached", "game-ball-id-cached", "drop-flag",
		"get-possess", "clear-observe", "timestamp", "any-players", "flag:4096",
		"reset-state", "force-lessons", "reset-teams", "finish-reset", "inform",
		"enchant", "unlock", "flag:2048", "flag:64", "leave", "remove-spawned",
		"set-update", "reset-camping",
	}
	if fmt.Sprint(calls) != fmt.Sprint(want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
}

func TestPlayerGoObserver4E6860CoopAndShortCircuits(t *testing.T) {
	ud := &server.PlayerUpdateData{ActiveGlyphCount: 0x11223301}
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(ud)}
	pl := &server.Player{PlayerUnit: unit, CameraFollowTarget: &server.Object{}}
	h := noopPlayerGoObserverHooks4E6860()
	var flags []noxflags.GameFlag
	h.gameFlag = func(flag noxflags.GameFlag) bool {
		flags = append(flags, flag)
		switch flag {
		case noxflags.GameModeKOTR | noxflags.GameModeCTF | noxflags.GameModeFlagBall:
			return false
		case noxflags.GameModeCoop:
			return true
		default:
			t.Fatalf("unexpected non-short-circuited flag %d", flag)
			return false
		}
	}
	h.abilityActive = func(*server.Object) int {
		t.Fatal("keep did not skip ability check")
		return 0
	}
	h.hasMatchOpponents = func() int { return -1 }
	h.resetMatchTimer = func() { t.Fatal("players-present path reset state") }
	h.leaveMonsterObserver = func(*server.Player) { t.Fatal("Coop path entered FlagBall leave") }

	if got := enterObserverMode_4E6860(pl, 0, 7, h); got != 1 {
		t.Fatalf("result = %d, want 1", got)
	}
	wantFlags := []noxflags.GameFlag{
		noxflags.GameModeKOTR | noxflags.GameModeCTF | noxflags.GameModeFlagBall,
		noxflags.GameModeCoop,
	}
	if fmt.Sprint(flags) != fmt.Sprint(wantFlags) {
		t.Fatalf("flags = %v, want %v", flags, wantFlags)
	}
	if pl.ObserverFreeCamera != 1 || pl.CameraFollowTarget != nil || ud.ActiveGlyphCount != 0x11223300 {
		t.Fatalf("Coop final state = field3672:%d camera:%p traps:%d", pl.ObserverFreeCamera, pl.CameraFollowTarget, ud.ActiveGlyphCount)
	}
}
