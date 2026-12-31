package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestMonsterSightFacingConeMatchesGAMEEXE(t *testing.T) {
	s := newDirectedVisionMap(t)
	observer := directedVisionUnit(types.Ptf(800, 1000))
	target := directedVisionUnit(types.Ptf(919.67694, 1207.2854))
	// GAME.EXE 005286D0 acquires this target at exactly 0.5.
	if dot := MonsterSightFacingDot(observer, target); dot != 0.5 {
		t.Fatalf("acquisition boundary dot = %.17g, want 0.5", dot)
	}
	if s.CanSeeDir(observer, target) {
		t.Fatal("strict facing test accepted the acquisition boundary")
	}

	observer.WorldPosition = types.Ptf(1000, 1000)
	observer.FacingDirection = 58
	target.WorldPosition = types.Ptf(847.0098, 1121.42236)
	// GAME.EXE 00533360 accepts this target after storing the denominator.
	if !s.CanSeeDir(observer, target) {
		t.Fatal("strict facing test missed a target inside the cone")
	}
}

func TestMonsterSightSelectEnemyUsesStoredDistance(t *testing.T) {
	s := new(Server)
	monster := func(pos types.Pointf, team TeamID) *Object {
		return &Object{
			ObjClass:      object.ClassMonster,
			TypeInd:       1,
			WorldPosition: pos,
			TeamVal:       ObjectTeam{ID: team},
			HealthData:    &HealthData{Cur: 10, Max: 10},
			UpdateData:    unsafe.Pointer(new(MonsterUpdateData)),
		}
	}
	unit := monster(types.Ptf(1000, 1000), 1)
	first := monster(types.Ptf(879.2099, 803.9942), 2)
	second := monster(types.Ptf(953.1476, 1225.4182), 2)
	ud := unit.UpdateDataMonster()
	ud.AppendSightTarget_5287B0(first)
	ud.AppendSightTarget_5287B0(second)

	// In the original 00528610, the second distance is above the
	// binary32 value stored for the first distance.
	if !s.IsEnemyTo(unit, first) || !s.IsEnemyTo(unit, second) {
		t.Fatal("fixture targets must be hostile")
	}
	s.MonsterSelectEnemy528610(unit)
	if ud.CurrentEnemy != first {
		t.Fatalf("selected target = %p, want first %p", ud.CurrentEnemy, first)
	}
	// The replacement scan compares the second target against the same
	// rounded-down score, so it can replace the later slot.
	if got := ud.SightTargetReplacementIndex_5287B0(unit.WorldPosition, types.Ptf(1100, 1100)); got != 1 {
		t.Fatalf("replacement index = %d, want 1", got)
	}
}

func TestMonsterSightRetentionBoundaries(t *testing.T) {
	unit := &Object{WorldPosition: types.Ptf(1000, 1000), PreviousPosition: types.Ptf(990, 970)}
	target := &Object{WorldPosition: types.Ptf(1280, 1000)}
	if !unit.MonsterSightKeepsPosition5281F0(target, 250) {
		t.Fatal("lost sight at the inclusive retention and movement boundaries")
	}
	target.WorldPosition.X += 0.001
	if unit.MonsterSightKeepsPosition5281F0(target, 250) {
		t.Fatal("retained a target past the sight retention range")
	}
	target.WorldPosition.X = 1280
	unit.PreviousPosition.Y -= 0.001
	if unit.MonsterSightKeepsPosition5281F0(target, 250) {
		t.Fatal("retained a target after the observer moved past the limit")
	}
}

func TestMonsterSightNativeList528560(t *testing.T) {
	a := &Object{NetCode: 10}
	b := &Object{NetCode: 20}
	c := &Object{NetCode: 30}
	ud := &MonsterUpdateData{}
	for _, obj := range []*Object{a, b, c} {
		if !ud.AppendSightTarget_5287B0(obj) {
			t.Fatalf("append %d failed", obj.NetCode)
		}
	}
	ud.CurrentEnemy = b

	if !ud.HasSightTarget_528950(b) || ud.SightTargetIndex_528950(b) != 1 {
		t.Fatal("middle target was not found")
	}
	removed, ok := ud.RemoveSightTargetAt_528560(1)
	if !ok || removed != b {
		t.Fatalf("removed = (%p, %v), want (%p, true)", removed, ok, b)
	}
	if ud.SightTargetCount != 2 || ud.SightTargets[0] != a || ud.SightTargets[1] != c || ud.SightTargets[2] != nil {
		t.Fatalf("compacted list = count %d, %p, %p, %p", ud.SightTargetCount, ud.SightTargets[0], ud.SightTargets[1], ud.SightTargets[2])
	}
	if ud.CurrentEnemy != nil || ud.PreviousEnemyNetCode != b.NetCode {
		t.Fatalf("focus bookkeeping = (%p, %d), want (nil, %d)", ud.CurrentEnemy, ud.PreviousEnemyNetCode, b.NetCode)
	}

	ud.PreferredEnemy = c
	ud.ClearSightTargets_4D1F00()
	if ud.SightTargetCount != 0 || ud.CurrentEnemy != nil || ud.SightTargets[0] != nil || ud.PreferredEnemy != c {
		t.Fatal("clear changed fields outside the sight list/current focus")
	}
}

func TestMonsterSightTargetMembership528950(t *testing.T) {
	ud := &MonsterUpdateData{}
	var candidates [17]Object
	for i := range ud.SightTargets {
		ud.SightTargets[i] = &candidates[i]
	}
	for count := 0; count <= len(ud.SightTargets); count++ {
		ud.SightTargetCount = uint8(count)
		for i := range candidates {
			want := -1
			if i < count {
				want = i
			}
			if got := ud.SightTargetIndex_528950(&candidates[i]); got != want ||
				ud.HasSightTarget_528950(&candidates[i]) != (want >= 0) {
				t.Fatalf("count %d, candidate %d: index %d, want %d", count, i, got, want)
			}
		}
	}
	ud.SightTargetCount, ud.SightTargets[0] = 17, nil
	if (*MonsterUpdateData)(nil).HasSightTarget_528950(&candidates[0]) || ud.HasSightTarget_528950(nil) ||
		ud.HasSightTarget_528950(&candidates[16]) || ud.SightTargetIndex_528950(&candidates[15]) != 15 {
		t.Fatal("missing data or excess count changed membership in the bounded list")
	}
}

func TestMonsterSightNativeListBounds528560(t *testing.T) {
	const originalSightTargetCapacity = 16 // GAME.EXE 005287C4 uses this capacity.
	ud := &MonsterUpdateData{SightTargetCount: 255}
	if got := ud.SightTargetCount_528560(); got != originalSightTargetCapacity {
		t.Fatalf("bounded count = %d, want %d", got, originalSightTargetCapacity)
	}
	if ud.AppendSightTarget_5287B0(&Object{}) {
		t.Fatal("append succeeded for a full/corrupt list")
	}
}
