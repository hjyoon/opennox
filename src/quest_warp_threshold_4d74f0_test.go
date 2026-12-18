package opennox

import (
	"context"
	"math"
	"testing"

	"github.com/opennox/libs/console"

	"github.com/opennox/opennox/v1/legacy"
)

func TestQuestWarpThresholdMatchesSignedOriginal4D74F0(t *testing.T) {
	increment, infinite := questLevelWarpInc, questLevelWarpInfinite
	questLevelWarpInc, questLevelWarpInfinite = questWarpDefaultIncrement, false
	t.Cleanup(func() {
		questLevelWarpInc, questLevelWarpInfinite = increment, infinite
	})

	for _, check := range []struct {
		stage     int32
		threshold int32
	}{
		{math.MinInt32, 5}, {-10, 5}, {-5, 5}, {-4, 5}, {-1, 5}, {0, 5}, {4, 5},
		{5, 10}, {9, 10}, {10, 15}, {14, 15}, {15, 20}, {19, 20}, {20, 20},
		{21, 21}, {math.MaxInt32, math.MaxInt32},
	} {
		got := legacy.Nox_server_questNextStageThreshold_4D74F0(check.stage)
		if got != check.threshold {
			t.Errorf("stage %d: threshold = %d, GAME.EXE = %d", check.stage, got, check.threshold)
		}
	}
}

func TestQuestWarpIncrementRejectsZeroWithoutDisablingCustomWarp(t *testing.T) {
	increment, infinite := questLevelWarpInc, questLevelWarpInfinite
	questLevelWarpInc, questLevelWarpInfinite = questWarpDefaultIncrement, false
	t.Cleanup(func() {
		questLevelWarpInc, questLevelWarpInfinite = increment, infinite
	})

	ctx, c := context.Background(), console.New(nil)
	if !cmdSetQuestWarpInc(ctx, c, []string{"3"}) {
		t.Fatal("warp.inc rejected a custom increment")
	}
	if cmdSetQuestWarpInc(ctx, c, []string{"0"}) {
		t.Fatal("warp.inc accepted a zero divisor")
	}
	if got := nox_server_questNextStageThreshold_4D74F0(5); got != 6 {
		t.Errorf("custom threshold = %d, want 6", got)
	}
	if got := nox_server_questNextStageThreshold_4D74F0(20); got != 20 {
		t.Errorf("custom threshold at the finite cutoff = %d, want 20", got)
	}
	if !cmdSetQuestWarpInf(ctx, c, []string{"true"}) {
		t.Fatal("warp.inf rejected true")
	}
	if got := nox_server_questNextStageThreshold_4D74F0(20); got != 21 {
		t.Errorf("custom threshold with infinite mode = %d, want 21", got)
	}
}
