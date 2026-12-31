package server

import (
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestQueueMimicMorph534870(t *testing.T) {
	s := unitIdleTestServer515820(t)
	s.Types.fast.mimic = 25
	for _, test := range []struct {
		queue  func(*Object) *AIStackItem
		action ai.ActionType
	}{
		{s.queueMimicMorphIntoChest_534870, ai.ACTION_MORPH_INTO_CHEST},
		{s.queueMimicMorphBackToSelf_5348A0, ai.ACTION_MORPH_BACK_TO_SELF},
	} {
		unit := monsterActionTestObject50A910(t)
		unit.serverHandle = s.handle
		data := unit.UpdateDataMonster()
		data.AIStackIndex = -1
		if test.queue(unit) != nil || data.AIStackIndex != -1 {
			t.Fatal("morphed non-mimic")
		}
		unit.TypeInd = 25
		if test.queue(unit) != &data.AIStack[1] || data.AIStack[0].Type() != ai.DEPENDENCY_UNINTERRUPTABLE || data.AIStack[1].Type() != test.action {
			t.Fatal("unexpected morph order")
		}
		data.AIStackIndex = int8(len(data.AIStack) - 2)
		if test.queue(unit) != nil || data.AIStackHead().Type() != ai.DEPENDENCY_UNINTERRUPTABLE {
			t.Fatal("full stack must keep the first successful push")
		}
	}
}

func TestScaleSoundAudibilityByBaseVolume501BB0(t *testing.T) {
	var audio serverAudio
	for _, test := range []struct {
		volume      uint32
		level, want int32
	}{
		{0, 42, 0}, {100, 42, 42}, {33, 99, 32}, {33, -99, -32},
		{200, 90, 180}, {0xffffffff, 250, -2}, {0x40000000, 4, 0}, {1, -2147483648, -21474836},
	} {
		audio.bySound[7].BaseVolumePercent = 99
		got := audio.scaleSoundAudibilityByBaseVolume_501BB0(7, types.Ptf(1, 2), types.Ptf(3, 4), func(id sound.ID, from, to types.Pointf) int {
			if id != 7 || from != types.Ptf(1, 2) || to != types.Ptf(3, 4) {
				t.Fatal("audibility arguments")
			}
			audio.bySound[id].BaseVolumePercent = test.volume
			return int(test.level)
		})
		if got != test.want {
			t.Fatalf("%+v got %d", test, got)
		}
	}
}

func TestIntermittentRandomDrift53AE00(t *testing.T) {
	var unit Object
	state := intermittentDrift{countdown: 2}
	var calls [][2]int
	random := func(min, max int) int {
		calls = append(calls, [2]int{min, max})
		return max
	}
	for i := 1; i <= 8; i++ {
		updateObjectIntermittentRandomDrift_53AE00(&unit, &state, random)
		if unit.MovementForce != types.Ptf(4, 0) || i < 8 && (int(state.bursts) != i/2 || int(state.countdown) != 2-i%2) {
			t.Fatalf("step %d: %+v", i, state)
		}
	}
	if state != (intermittentDrift{60, 1, 0}) {
		t.Fatalf("after moving: %+v", state)
	}
	unit.MovementForce = types.Ptf(9, -3)
	for range 60 {
		updateObjectIntermittentRandomDrift_53AE00(&unit, &state, random)
	}
	if unit.NextFacingDirection != 255 || unit.FacingDirection != 0 || unit.MovementForce != types.Ptf(9, -3) || state != (intermittentDrift{2, 0, 0}) {
		t.Fatalf("after waiting: %+v", state)
	}
	state = intermittentDrift{waiting: 1}
	updateObjectIntermittentRandomDrift_53AE00(&unit, &state, random)
	if state.countdown != 255 || !slices.Equal(calls, [][2]int{{5, 60}, {0, 255}}) {
		t.Fatalf("wrap or draws: %+v %v", state, calls)
	}
}

func TestFindTradeOfferObjectByNetCode5100A0(t *testing.T) {
	const code = 0x8000000a
	a, b := &Object{NetCode: code}, &Object{NetCode: code}
	session := &TradeSession{ShopItems: &TradeItem{Item: a, Next: &TradeItem{Item: b}}, FirstOffer: &TradeItem{Item: &Object{NetCode: 10}}}
	if session.findTradeOfferObjectByNetCode_5100A0(code) != a || session.findTradeOfferObjectByNetCode_5100A0(10) != nil {
		t.Fatal("wrong shop list, duplicate or code width")
	}
}

func TestClearUpdateForDisabledObject53E2B0(t *testing.T) {
	ptr, free := alloc.Malloc(1)
	defer free()
	unit := &Object{ObjFlags: object.FlagEnabled | object.FlagActive, Update: ptr}
	unit.clearUpdateCallbackForDisabledObject_53E2B0()
	if unit.Update != ptr || unit.ObjFlags != object.FlagEnabled|object.FlagActive {
		t.Fatal("changed enabled object")
	}
	unit.ObjFlags &^= object.FlagEnabled
	unit.clearUpdateCallbackForDisabledObject_53E2B0()
	if unit.Update != nil || unit.ObjFlags != object.FlagActive|object.FlagNoCollide {
		t.Fatal("wrong disabled state")
	}
}

func TestIndependentDeathSpawns54DF40(t *testing.T) {
	for _, test := range []struct {
		name    string
		id      uint32
		success bool
		events  string
	}{
		{"BlackPowderBarrelBreaking", 285, false, "new audio delete"},
		{"BlackPowderBarrelBreaking", 285, true, "new place audio delete"},
		{"SmallFlame", 282, false, "new damage audio delete"},
		{"SmallFlame", 282, true, "new place random rate decay damage audio delete"},
	} {
		source, spawned := &Object{}, new(Object)
		got := ""
		r := flameDeathRuntime{}
		r.NewObjectByTypeID = func(name string) *Object {
			got += "new"
			if name != test.name {
				t.Fatal(name)
			}
			source.WorldPosition = types.Ptf(11, -22)
			if !test.success {
				return nil
			}
			return spawned
		}
		r.CreateAt = func(o *Object, p types.Pointf) {
			got += " place"
			if o != spawned || p != types.Ptf(11, -22) {
				t.Fatal("placement")
			}
		}
		r.random = func(min, max int) int {
			got += " random"
			if min != 45 || max != 75 {
				t.Fatal("range")
			}
			return 50
		}
		r.tickRate = func() uint32 { got += " rate"; return 30 }
		r.setDecay = func(o *Object, frames uint32) {
			got += " decay"
			if o != spawned || frames != 1500 {
				t.Fatal("decay")
			}
		}
		r.damage = func(p *types.Pointf, outer, inner float32, amount int32, typ object.DamageType, o, excluded *Object) {
			got += " damage"
			if p != &source.WorldPosition || outer != 30 || inner != 30 || amount != 1 || typ != 1 || o != source || excluded != nil {
				t.Fatal("damage")
			}
		}
		r.Audio = func(id uint32, o *Object) {
			got += " audio"
			if id != test.id || o != source {
				t.Fatalf("sound %d", id)
			}
		}
		r.DelayedDelete = func(o *Object) {
			got += " delete"
			if o != source {
				t.Fatal("delete")
			}
		}
		if test.id == 285 {
			spawnBreakingPowderBarrelOnDeath_54DF40(source, r.CreateSpawnObjectDeathRuntime54E010)
		} else {
			spawnSmallFlameOnDeath_54E0D0(source, r)
		}
		if got != test.events {
			t.Fatalf("%+v: %s", test, got)
		}
	}
}
