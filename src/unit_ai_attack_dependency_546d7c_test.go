package opennox

import (
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

func TestAIAttackDependencies546D7COwnershipAndUnsignedAge(t *testing.T) {
	for _, tc := range []struct {
		name           string
		action         ai.ActionType
		injured        bool
		source         string
		frame, lastHit uint32
		keep, stamp    bool
		alternative    bool
	}{
		{name: "exact-age", action: ai.DEPENDENCY_UNDER_ATTACK, frame: 702, lastHit: 402, keep: true},
		{name: "expired", action: ai.DEPENDENCY_UNDER_ATTACK, frame: 702, lastHit: 401},
		{name: "future", action: ai.DEPENDENCY_UNDER_ATTACK, frame: 702, lastHit: 703},
		{name: "wrap", action: ai.DEPENDENCY_UNDER_ATTACK, frame: 12, lastHit: 0xfffffffc, keep: true},
		{name: "injured-no-source", action: ai.DEPENDENCY_UNDER_ATTACK, injured: true, frame: 702},
		{name: "injured-unowned-source", action: ai.DEPENDENCY_UNDER_ATTACK, injured: true, source: "projectile", frame: 702},
		{name: "injured-direct-unit", action: ai.DEPENDENCY_UNDER_ATTACK, injured: true, source: "unit", frame: 702, keep: true, stamp: true},
		{name: "injured-owned-source", action: ai.DEPENDENCY_UNDER_ATTACK, injured: true, source: "owned projectile", frame: 702, keep: true, stamp: true},
		{name: "alternative-still-stamps", action: ai.DEPENDENCY_UNDER_ATTACK, injured: true, source: "unit", frame: 702, keep: true, stamp: true, alternative: true},
		{name: "source-without-injury", action: ai.DEPENDENCY_UNDER_ATTACK, source: "unit", frame: 702},
		{name: "not-under-attack-no-source", action: ai.DEPENDENCY_NOT_UNDER_ATTACK, injured: true, frame: 702, keep: true},
		{name: "not-under-attack-owned-source", action: ai.DEPENDENCY_NOT_UNDER_ATTACK, injured: true, source: "owned projectile", frame: 702},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, unit, source, _ := aiAliveDependencyNative546A70(t)
			s.SetFrame(tc.frame)
			update := unit.UpdateDataMonster()
			if tc.injured {
				update.StatusFlags = object.MonStatusInjured
			}
			if tc.source != "" {
				unit.DamageSource = source
				if tc.source != "unit" {
					source.ObjClass = object.ClassMissile
				}
				if tc.source == "owned projectile" {
					source.ObjOwner = unit
				}
			}
			update.AIStack[0].Action = uint32(ai.ACTION_WAIT)
			update.AIStack[1] = server.AIStackItem{Action: uint32(tc.action), Args: [4]uintptr{uintptr(tc.lastHit), 13, 17, 31}}
			head := int8(2)
			if tc.alternative {
				update.AIStack[2] = server.AIStackItem{Action: uint32(ai.DEPENDENCY_TIME), Args: [4]uintptr{uintptr(tc.frame + 1)}}
				update.AIStack[3].Action = uint32(ai.DEPENDENCY_OR)
				head = 4
			}
			update.AIStack[head].Action = uint32(ai.ACTION_WAIT)
			update.AIStackIndex = head
			want := update.AIStack
			if tc.stamp {
				want[1].Args[0] = uintptr(tc.frame)
			}
			wantHead := head
			if !tc.keep {
				wantHead = 0
			}

			(&aiData{s: s}).applyMonsterActionDependencies_546A70(unit)
			if update.AIStack != want || update.AIStackIndex != wantHead || s.AI.StackChanged == tc.keep {
				t.Fatalf("hit frame %d, head %d, changed %t, want hit frame %d, head %d, changed %t",
					update.AIStack[1].ArgU32(0), update.AIStackIndex, s.AI.StackChanged, want[1].ArgU32(0), wantHead, !tc.keep)
			}
		})
	}
}
