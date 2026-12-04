package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

func TestMonsterMainGuard547210UsesLivePredicatesButCachedStimulusRecord(t *testing.T) {
	for _, tc := range []struct {
		name           string
		liveAggression float32
		liveGuard      bool
		queuedAction   ai.ActionType
		wantQuery      bool
	}{
		{"replacement-guard", 1, true, ai.ACTION_IDLE, true},
		{"replacement-passive", 0, true, ai.ACTION_IDLE, false},
		{"replacement-hunt", 1, true, ai.ACTION_HUNT, true},
		{"replacement-fight", 1, true, ai.ACTION_FIGHT, false},
		{"replacement-no-guard", 1, false, ai.ACTION_IDLE, false},
		{"replacement-head-guard", 1, true, ai.ACTION_IDLE, false},
		{"replacement-unordered-aggression", float32(math.NaN()), true, ai.ACTION_IDLE, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, unit, cached := monsterScriptHitFixture515A30(t)
			s.SetFrame(208)
			cached.Aggression = 1
			cached.CurrentEnemy = &Object{}
			if !tc.wantQuery {
				cached.AIStackIndex = 1
				cached.AIStack[0].Action = uint32(ai.ACTION_GUARD)
				cached.AIStack[1].Action = uint32(ai.ACTION_WAIT)
			}
			live := new(MonsterUpdateData)
			live.Aggression = tc.liveAggression
			live.AIStack[0].Action = uint32(ai.ACTION_WAIT)
			if tc.liveGuard {
				live.AIStackIndex++
				live.AIStack[live.AIStackIndex].Action = uint32(ai.ACTION_GUARD)
			}
			if tc.queuedAction != ai.ACTION_IDLE {
				live.AIStackIndex++
				live.AIStack[live.AIStackIndex].Action = uint32(tc.queuedAction)
			}
			live.AIStackIndex++
			live.AIStack[live.AIStackIndex].Action = uint32(ai.ACTION_WAIT)
			if tc.name == "replacement-head-guard" {
				live.AIStack[live.AIStackIndex].Action = uint32(ai.ACTION_GUARD)
			}
			unit.UpdateData = unsafe.Pointer(live)
			before := *live
			calls := 0
			s.monsterMainGuardEnemyStimulus547210(unit, cached, MonsterMainRuntime547210{
				EnemyAggro: func(got *Object, radius float32) *Object {
					calls++
					if got != unit || radius != 100 {
						t.Fatal("GUARD query arguments changed")
					}
					s.SetFrame(209)
					return &Object{ObjClass: object.ClassPlayer}
				},
			}, ai.ACTION_WAIT)
			if (calls == 1) != tc.wantQuery || calls > 1 {
				t.Fatalf("query count = %d, want query %t", calls, tc.wantQuery)
			}
			after := *live
			unchangedAggression := math.Float32bits(after.Aggression) == math.Float32bits(before.Aggression)
			after.Aggression, before.Aggression = 0, 0 // NaN is unequal to itself.
			if !unchangedAggression || after != before {
				t.Fatal("GUARD stimulus wrote the replacement update record")
			}
			if tc.wantQuery && (!cached.StatusFlags.Has(object.MonStatusInjured) ||
				unit.DamageSource != cached.CurrentEnemy || unit.DamageType != 11 || unit.DamageFrame != 209) {
				t.Fatal("GUARD did not retain the cached record and post-query frame")
			}
			if !tc.wantQuery && (cached.StatusFlags.Has(object.MonStatusInjured) ||
				unit.DamageSource != nil || unit.DamageType != 0 || unit.DamageFrame != 0) {
				t.Fatal("skipped GUARD query changed injury state")
			}
		})
	}
}
