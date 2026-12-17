package server

import (
	"bytes"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func moveWaypoint50D2A0(pos types.Pointf) *Waypoint {
	return &Waypoint{WorldPosition: pos, Flags: 1, LinkFlags: 0x80}
}

func connectMoveWaypoints50D2A0(from *Waypoint, to ...*Waypoint) {
	from.LinkCount = uint8(len(to))
	for i, waypoint := range to {
		from.Links[i].Waypoint = waypoint
	}
}

func waypointPathDebugBuffer(t *testing.T) []byte {
	t.Helper()
	const flag = noxflags.EngineShowAI
	oldFlag := noxflags.GetEngine() & flag
	buffer := memmap.Slice(0x5D4594, 0x833C50-0x5D4594)[:64]
	oldBuffer := bytes.Clone(buffer)
	t.Cleanup(func() {
		noxflags.UnsetEngine(flag)
		noxflags.SetEngine(oldFlag)
		copy(buffer, oldBuffer)
	})
	return buffer
}

func TestMonsterBuildWaypointPath547F70PreservesFrontierOrder(t *testing.T) {
	start := moveWaypoint50D2A0(types.Ptf(0, 0))
	left := moveWaypoint50D2A0(types.Ptf(10, 0))
	right := moveWaypoint50D2A0(types.Ptf(0, 10))
	end := moveWaypoint50D2A0(types.Ptf(10, 10))
	connectMoveWaypoints50D2A0(start, left, right)
	connectMoveWaypoints50D2A0(left, end)
	connectMoveWaypoints50D2A0(right, end)

	var out [16]*Waypoint
	count, status := buildWaypointRoute_547F70(start, end, out[:], 0x80)
	if status != monsterWaypointPathOK547F70 || count != 3 {
		t.Fatalf("path result = %d/%d, want 3/success", count, status)
	}
	want := []*Waypoint{start, right, end}
	for i := range want {
		if out[i] != want[i] {
			t.Fatalf("path[%d] = %p, want %p", i, out[i], want[i])
		}
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(out[1])) <= uintptr(math.MaxUint32) {
		t.Fatalf("native waypoint pointer = %#x, want value above PE32 range", uintptr(unsafe.Pointer(out[1])))
	}
}

func TestMonsterBuildWaypointPath547F70CapsOriginalOverflow(t *testing.T) {
	for _, tc := range []struct {
		name       string
		nodes      int
		firstPoint int
	}{
		{"output capacity", 18, 0},
		{"full history", 256, 0},
		{"truncated history", 257, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			waypoints := make([]Waypoint, tc.nodes)
			for i := range waypoints {
				waypoints[i].Flags = 1
				waypoints[i].LinkFlags = 0x80
				if i != 0 {
					connectMoveWaypoints50D2A0(&waypoints[i-1], &waypoints[i])
				}
			}
			guard := moveWaypoint50D2A0(types.Ptf(-1, -1))
			bounded := [17]*Waypoint{16: guard}
			count, status := buildWaypointRoute_547F70(&waypoints[0], &waypoints[tc.nodes-1], bounded[:16:16], 0x80)
			if count != 16 || status != monsterWaypointPathTooLong547F70 {
				t.Fatalf("long path result = %d/%d, want 16/too-long", count, status)
			}
			if bounded[16] != guard {
				t.Fatalf("output overflow changed guard to %p", bounded[16])
			}
			for i, waypoint := range bounded[:16] {
				if want := &waypoints[tc.firstPoint+i]; waypoint != want {
					t.Fatalf("path[%d] = %p, want %p", i, waypoint, want)
				}
			}
		})
	}
}

func TestMonsterBuildWaypointPath547F70DebugBuffer(t *testing.T) {
	const historyMessage = "BuildWaypointPath: Node list exceeded internal buffer.\n\x00"
	const outputMessage = "BuildWaypointPath: Node list too long.\n\x00"
	for _, tc := range []struct {
		name       string
		enabled    bool
		nodes      int
		outputSize int
		messages   []string
	}{
		{"disabled", false, 257, 16, nil},
		{"exact output", true, 16, 16, nil},
		{"output limit", true, 17, 16, []string{outputMessage}},
		{"exact history", true, 256, 256, []string{historyMessage}},
		{"both limits", true, 256, 16, []string{historyMessage, outputMessage}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buffer := waypointPathDebugBuffer(t)
			want := bytes.Repeat([]byte{'_'}, len(buffer))
			copy(want, "saved\x00")
			copy(buffer, want)
			for _, message := range tc.messages {
				copy(want, message)
			}
			noxflags.UnsetEngine(noxflags.EngineShowAI)
			if tc.enabled {
				noxflags.SetEngine(noxflags.EngineShowAI)
			}
			nodes := make([]Waypoint, tc.nodes)
			for i := range nodes {
				nodes[i].Flags = 1
				nodes[i].LinkFlags = 0x80
				if i > 0 {
					connectMoveWaypoints50D2A0(&nodes[i-1], &nodes[i])
				}
			}
			buildWaypointRoute_547F70(&nodes[0], &nodes[len(nodes)-1], make([]*Waypoint, tc.outputSize), 0x80)
			if !bytes.Equal(buffer, want) {
				t.Fatalf("path debug buffer = %q, want %q", buffer, want)
			}
		})
	}
}

func TestMonsterBuildWaypointPath547F70RejectsInvalidAndDisconnected(t *testing.T) {
	start := moveWaypoint50D2A0(types.Pointf{})
	end := moveWaypoint50D2A0(types.Ptf(10, 0))
	var out [16]*Waypoint
	if count, status := buildWaypointRoute_547F70(start, end, out[:], 0x80); count != 0 || status != monsterWaypointPathNotFound547F70 {
		t.Fatalf("disconnected path = %d/%d", count, status)
	}
	end.LinkFlags = 0x40
	connectMoveWaypoints50D2A0(start, end)
	if count, status := buildWaypointRoute_547F70(start, end, out[:], 0x80); count != 0 || status != monsterWaypointPathNotFound547F70 {
		t.Fatalf("masked path = %d/%d", count, status)
	}
}

func TestMonsterBuildMoveWaypointPath50D2A0StoresRawTargetAndPointers(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(12, 34)
	update := unit.UpdateDataMonster()
	update.WaypointIndex = 9
	start := moveWaypoint50D2A0(unit.WorldPosition)
	end := moveWaypoint50D2A0(types.Ptf(100, 200))
	connectMoveWaypoints50D2A0(start, end)
	target := types.Pointf{
		X: math.Float32frombits(0x80000000),
		Y: math.Float32frombits(0x7fc12345),
	}
	var calls []types.Pointf
	find := func(got *Object, pos *types.Pointf) *Waypoint {
		if got != unit {
			t.Fatalf("find unit = %p, want %p", got, unit)
		}
		calls = append(calls, *pos)
		if len(calls) == 1 {
			return start
		}
		return end
	}
	count, status, statusSet := buildMonsterWaypointRoute_50D2A0(unit, target, find)
	if count != 2 || status != monsterWaypointPathOK547F70 || !statusSet {
		t.Fatalf("waypoint result = %d/%d/%t, want 2/success/set", count, status, statusSet)
	}
	if len(calls) != 2 || calls[0] != unit.WorldPosition || math.Float32bits(calls[1].X) != math.Float32bits(target.X) || math.Float32bits(calls[1].Y) != math.Float32bits(target.Y) {
		t.Fatalf("find calls = %#v", calls)
	}
	if update.WaypointTargetXBits != math.Float32bits(target.X) || update.WaypointTargetYBits != math.Float32bits(target.Y) {
		t.Fatalf("target bits = %#x/%#x", update.WaypointTargetXBits, update.WaypointTargetYBits)
	}
	if update.WaypointCount != 2 || update.WaypointIndex != 0 || update.Waypoints[0] != start || update.Waypoints[1] != end {
		t.Fatalf("route state = count:%d index:%d path:%p/%p", update.WaypointCount, update.WaypointIndex, update.Waypoints[0], update.Waypoints[1])
	}
}

func TestMonsterBuildMoveWaypointPath50D2A0PreservesStatusWithoutSearch(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	count, status, statusSet := buildMonsterWaypointRoute_50D2A0(unit, types.Ptf(100, 200), func(*Object, *types.Pointf) *Waypoint {
		return nil
	})
	if count != 0 || status != monsterWaypointPathOK547F70 || statusSet {
		t.Fatalf("waypoint result = %d/%d/%t, want 0/success/unset", count, status, statusSet)
	}
}

func TestMonsterAdvanceWaypointPath50D2E0(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(0, 0)
	update := unit.UpdateDataMonster()
	first := moveWaypoint50D2A0(types.Ptf(1, 1))
	second := moveWaypoint50D2A0(types.Ptf(40, 50))
	update.Waypoints[0], update.Waypoints[1] = first, second
	update.WaypointCount = 2
	coarse, spare := types.Ptf(44, 55), types.Ptf(80, 80)
	setCalls, moveCalls := 0, 0
	hooks := monsterMovementHooks50D5A0{
		setDetailedPath: func(got *Object, pos *types.Pointf) {
			setCalls++
			if got != unit || pos != &second.WorldPosition {
				t.Fatalf("detailed target = %p/%p, want %p/%p", got, pos, unit, &second.WorldPosition)
			}
			update.DetailedPathCount = 31
			update.DetailedPathPoints[30] = coarse
			update.DetailedPathPoints[31] = spare
			update.SetDetailedPathResult(DetailedPathComplete)
		},
		followDetailedPath: func(got *Object) bool {
			moveCalls++
			return followMonsterDetailedPath_50D3B0(got, func(_ types.Pointf, to types.Pointf, _ MapTraceFlags) bool {
				if to == spare || to == coarse {
					t.Fatalf("path follower traced %v instead of the exact waypoint", to)
				}
				return to == second.WorldPosition
			})
		},
	}
	if advanceMonsterWaypointRoute_50D2E0(unit, hooks) {
		t.Fatal("unfinished route reported completion")
	}
	if update.WaypointIndex != 1 || setCalls != 1 || moveCalls != 1 || update.DetailedPathIndex != 30 ||
		update.DetailedPathPoints[30] != second.WorldPosition || update.DetailedPathPoints[31] != spare {
		t.Fatalf("advance state = index:%d set:%d move:%d selected:%d last:%v spare:%v", update.WaypointIndex, setCalls, moveCalls, update.DetailedPathIndex, update.DetailedPathPoints[30], update.DetailedPathPoints[31])
	}

	unit.WorldPosition = second.WorldPosition
	update.DetailedPathCount = 0
	if !advanceMonsterWaypointRoute_50D2E0(unit, hooks) {
		t.Fatal("last waypoint did not complete route")
	}
	if update.WaypointCount != 0 || setCalls != 1 || moveCalls != 1 {
		t.Fatalf("completed state = count:%d set:%d move:%d", update.WaypointCount, setCalls, moveCalls)
	}
}

func TestMonsterAdvanceWaypointPath50D2E0RejectsDamagedNativeState(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	update := unit.UpdateDataMonster()
	update.WaypointCount = uint32(len(update.Waypoints) + 1)
	if advanceMonsterWaypointRoute_50D2E0(unit, monsterMovementHooks50D5A0{}) {
		t.Fatal("damaged route reported completion")
	}
	if update.WaypointCount != 0 {
		t.Fatalf("damaged route count = %d, want cleared", update.WaypointCount)
	}
}

func TestMonsterAdvanceWaypointPath50D2E0PreservesUnorderedBranch(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(float32(math.NaN()), 0)
	update := unit.UpdateDataMonster()
	first := moveWaypoint50D2A0(types.Ptf(10, 0))
	second := moveWaypoint50D2A0(types.Ptf(20, 0))
	update.Waypoints[0], update.Waypoints[1] = first, second
	update.WaypointCount = 2

	var detailedTarget *types.Pointf
	advanceMonsterWaypointRoute_50D2E0(unit, monsterMovementHooks50D5A0{
		setDetailedPath: func(_ *Object, target *types.Pointf) {
			detailedTarget = target
		},
	})
	if update.WaypointIndex != 1 || detailedTarget != &second.WorldPosition {
		t.Fatalf("unordered branch = index:%d target:%p, want 1/%p", update.WaypointIndex, detailedTarget, &second.WorldPosition)
	}
}

func TestMonsterCreatureSetMovePath50D5A0UsesBlockedWaypointRoute(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(10, 20)
	unit.ObjFlags |= 0x4000
	update := unit.UpdateDataMonster()
	start := moveWaypoint50D2A0(unit.WorldPosition)
	end := moveWaypoint50D2A0(types.Ptf(300, 400))
	connectMoveWaypoints50D2A0(start, end)
	target := end.WorldPosition
	findCalls, detailedCalls, moveCalls := 0, 0, 0
	hooks := monsterMovementHooks50D5A0{
		frame: func() uint32 { return 100 },
		trace: func(from, to types.Pointf, flags MapTraceFlags) bool {
			if from != unit.WorldPosition || to != target || flags != 4 {
				t.Fatalf("trace = %v -> %v flags %d", from, to, flags)
			}
			return false
		},
		findWaypoint: func(got *Object, pos *types.Pointf) *Waypoint {
			findCalls++
			if got != unit {
				t.Fatalf("find unit = %p, want %p", got, unit)
			}
			if findCalls == 1 {
				return start
			}
			return end
		},
		setDetailedPath: func(got *Object, pos *types.Pointf) {
			detailedCalls++
			if got != unit || pos != &end.WorldPosition {
				t.Fatalf("detailed target = %p/%p, want %p/%p", got, pos, unit, &end.WorldPosition)
			}
			update.DetailedPathCount = 1
		},
		followDetailedPath: func(*Object) bool {
			moveCalls++
			return false
		},
	}
	if moveMonsterTowardTarget_50D5A0(unit, target, hooks) {
		t.Fatal("new blocked route reported completion")
	}
	if findCalls != 2 || detailedCalls != 1 || moveCalls != 1 || update.WaypointCount != 2 || update.WaypointIndex != 1 {
		t.Fatalf("blocked route = find:%d detailed:%d move:%d count:%d index:%d", findCalls, detailedCalls, moveCalls, update.WaypointCount, update.WaypointIndex)
	}

	unit.WorldPosition = end.WorldPosition
	update.DetailedPathCount = 0
	if !moveMonsterTowardTarget_50D5A0(unit, target, hooks) {
		t.Fatal("target arrival did not complete")
	}
	if update.WaypointCount != 2 {
		// The eight-unit arrival test returns before mutating the coarse route,
		// exactly as 0050D5A0 does.
		t.Fatalf("arrival mutated coarse route count to %d", update.WaypointCount)
	}
}

func TestMonsterCreatureSetMovePath50D5A0WaypointFailureFallsBack(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(0, 0)
	target := types.Ptf(200, 0)
	update := unit.UpdateDataMonster()
	detailedCalls := 0
	hooks := monsterMovementHooks50D5A0{
		frame: func() uint32 { return 50 },
		trace: func(types.Pointf, types.Pointf, MapTraceFlags) bool { return false },
		findWaypoint: func(*Object, *types.Pointf) *Waypoint {
			return nil
		},
		setDetailedPath: func(got *Object, pos *types.Pointf) {
			detailedCalls++
			if got != unit || *pos != target {
				t.Fatalf("fallback target = %p/%v", got, *pos)
			}
			update.DetailedPathCount = 1
		},
		followDetailedPath: func(*Object) bool { return false },
	}
	if moveMonsterTowardTarget_50D5A0(unit, target, hooks) {
		t.Fatal("fallback path reported completion")
	}
	if detailedCalls != 1 || update.WaypointCount != 0 || update.WaypointTargetXBits != math.Float32bits(target.X) || update.WaypointTargetYBits != math.Float32bits(target.Y) {
		t.Fatalf("fallback state = calls:%d count:%d target:%#x/%#x", detailedCalls, update.WaypointCount, update.WaypointTargetXBits, update.WaypointTargetYBits)
	}
}

func TestMonsterCreatureSetMovePath50D5A0ReportsWaypointFailure(t *testing.T) {
	debugBuffer := waypointPathDebugBuffer(t)
	noxflags.SetEngine(noxflags.EngineShowAI)
	copy(debugBuffer, "saved\x00")
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(0, 0)
	target := types.Ptf(200, 0)
	start := moveWaypoint50D2A0(unit.WorldPosition)
	end := moveWaypoint50D2A0(target)
	findCalls := 0
	statusCalls := 0
	detailedCalls := 0
	status := monsterWaypointPathOK547F70
	hooks := monsterMovementHooks50D5A0{
		frame: func() uint32 { return 50 },
		trace: func(types.Pointf, types.Pointf, MapTraceFlags) bool { return false },
		findWaypoint: func(*Object, *types.Pointf) *Waypoint {
			findCalls++
			if findCalls == 1 {
				return start
			}
			return end
		},
		recordWaypointSearchResult: func(got monsterWaypointPathStatus547F70) {
			statusCalls++
			status = got
		},
		setDetailedPath: func(*Object, *types.Pointf) {
			detailedCalls++
			const want = " ** Waypoint path failed, doing detailed path\n\x00"
			if got := string(debugBuffer[:len(want)]); got != want {
				t.Fatalf("debug buffer before fallback = %q, want %q", got, want)
			}
		},
	}
	if moveMonsterTowardTarget_50D5A0(unit, target, hooks) {
		t.Fatal("disconnected waypoint route reported completion")
	}
	if findCalls != 2 || statusCalls != 1 || status != monsterWaypointPathNotFound547F70 || detailedCalls != 1 {
		t.Fatalf("waypoint status = find:%d calls:%d value:%d fallback:%d", findCalls, statusCalls, status, detailedCalls)
	}
}

func TestMonsterCreatureSetMovePath50D5A0UsesOriginalDistanceBias(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(0, 0)
	target := types.Ptf(7.995, 0)
	detailedCalls := 0
	hooks := monsterMovementHooks50D5A0{
		frame: func() uint32 { return 1 },
		trace: func(types.Pointf, types.Pointf, MapTraceFlags) bool { return true },
		setDetailedPath: func(*Object, *types.Pointf) {
			detailedCalls++
		},
	}
	if moveMonsterTowardTarget_50D5A0(unit, target, hooks) {
		t.Fatal("7.995-unit target incorrectly passed the biased eight-unit arrival boundary")
	}
	if detailedCalls != 1 {
		t.Fatalf("detailed path calls = %d, want 1", detailedCalls)
	}
}

func TestMonsterCreatureSetMovePath50D5A0PreservesUnorderedArrival(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(float32(math.NaN()), 0)
	traceCalls := 0
	hooks := monsterMovementHooks50D5A0{
		frame: func() uint32 { return 1 },
		trace: func(types.Pointf, types.Pointf, MapTraceFlags) bool {
			traceCalls++
			return true
		},
	}
	if !moveMonsterTowardTarget_50D5A0(unit, types.Ptf(100, 0), hooks) {
		t.Fatal("unordered x87 distance did not follow the original arrival branch")
	}
	if traceCalls != 0 {
		t.Fatalf("arrival branch performed %d ray traces", traceCalls)
	}
}

func TestMonsterCreatureSetMovePath50D5A0DirectRefreshAndCompletion(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(0, 0)
	target := types.Ptf(100, 0)
	update := unit.UpdateDataMonster()
	update.DetailedPathCount = 1
	update.DetailedPathTarget = types.Ptf(0, 0)
	update.DetailedPathFrame = math.MaxUint32 - 5
	detailedCalls, moveCalls := 0, 0
	hooks := monsterMovementHooks50D5A0{
		frame: func() uint32 { return 6 },
		trace: func(from, to types.Pointf, flags MapTraceFlags) bool {
			if from != unit.WorldPosition || to != target || flags != 0 {
				t.Fatalf("trace = %v -> %v flags %d", from, to, flags)
			}
			return true
		},
		setDetailedPath: func(*Object, *types.Pointf) {
			detailedCalls++
			update.DetailedPathCount = 1
		},
		followDetailedPath: func(got *Object) bool {
			moveCalls++
			return got == unit
		},
	}
	if !moveMonsterTowardTarget_50D5A0(unit, target, hooks) {
		t.Fatal("completed detailed path was not reported")
	}
	if detailedCalls != 1 || moveCalls != 1 || update.DetailedPathCount != 0 {
		t.Fatalf("direct state = detailed:%d move:%d count:%d", detailedCalls, moveCalls, update.DetailedPathCount)
	}
}

func TestMonsterCreatureActuallyMove50D3B0RunningVelocity(t *testing.T) {
	unit := moveToMonsterTestObject5443F0(t)
	unit.WorldPosition = types.Ptf(0, 0)
	unit.MovementSpeed = 2
	update := unit.UpdateDataMonster()
	update.DetailedPathCount = 2
	update.DetailedPathIndex = 0
	update.DetailedPathPoints[0] = types.Ptf(0, 0)
	update.DetailedPathPoints[1] = types.Ptf(30, 40)
	update.StatusFlags = 0x4000
	update.MonsterDef = &MonsterDef{RunSpeedMultiplier: 1.5}
	traceCalls := 0
	if followMonsterDetailedPath_50D3B0(unit, func(from, to types.Pointf, flags MapTraceFlags) bool {
		traceCalls++
		if from != unit.WorldPosition || flags != 132 {
			t.Fatalf("trace = %v -> %v flags %d", from, to, flags)
		}
		return true
	}) {
		t.Fatal("unfinished path reported completion")
	}
	// Literal 0050D57D..0050D590 under the original precision-53/ToZero
	// environment. The previous nearest-even expression rounded X up by
	// one binary32 ULP. Keep an exact expectation, not a wider tolerance.
	wantX := math.Float32frombits(0x3fe65a9b)
	wantY := math.Float32frombits(0x401991bd)
	if traceCalls != 2 || update.DetailedPathIndex != 1 || unit.MovementForce.X != wantX || unit.MovementForce.Y != wantY {
		t.Fatalf("movement = traces:%d index:%d force:%v, want force {%g %g}", traceCalls, update.DetailedPathIndex, unit.MovementForce, wantX, wantY)
	}
}
