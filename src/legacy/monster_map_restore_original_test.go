package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

const originalUnresolvedMonsterReference = -2

type originalMonsterMapRestoreCase struct {
	Name            string
	Marked, ZeroID  bool
	Sight, Path     []int32
	Current         int32
	Heard, Previous int32
	Preferred       int32
	Action          ai.ActionType
	Argument        int32
	SightCount      uint8
	AfterSight      []int32
	CurrentTarget   int32
	PreferredTarget int32
	HeardCode       uint32
	PreviousCode    uint32
	PathCount       uint8
	PathWrites      int
	AfterPath       []uint32
	ActionTarget    int32
}

// GAME.EXE 004DBAFB binds targets from all four object lists. The PE32
// record also shows which slots retain an ID when a list is invalidated.
func TestOriginalMonsterMapReferenceRestore4DBAFB(t *testing.T) {
	filename := os.Getenv("NOX_ORIGINAL_MONSTER_MAP_REFS")
	if filename == "" {
		filename = "testdata/monster_map_restore_4dbafb_original.json"
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalMonsterMapRestoreCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 48 {
		t.Fatalf("original map restore fixture contains %d cases", len(cases))
	}

	owner, update := newMonsterActionDataTestObject(t)
	world := owner.Server()
	active := &server.Object{ScriptIDVal: 81, NetCode: 0x10203}
	inventory := &server.Object{ScriptIDVal: 82, NetCode: 0x20304}
	pending := &server.Object{ScriptIDVal: 83, NetCode: 0x30405}
	missile := &server.Object{ScriptIDVal: 84, NetCode: 0x40506}
	destroyed := &server.Object{ScriptIDVal: 85, NetCode: 0x50607, ObjFlags: object.FlagDestroyed}
	zero := &server.Object{NetCode: 0x60007}
	active.InvFirstItem, active.ObjNext = inventory, destroyed
	world.Objs.List, world.Objs.Pending, world.Objs.MissileList = active, pending, missile
	targets := map[int32]*server.Object{81: active, 82: inventory, 83: pending, 84: missile, 85: destroyed, 0: zero}
	published := &server.Waypoint{Index: 109}
	world.WPs.List = &server.Waypoint{WpNext: published}
	world.WPs.Pending = &server.Waypoint{Index: 109}

	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			destroyed.ObjNext = nil
			if row.ZeroID {
				destroyed.ObjNext = zero
			}
			runOriginalMonsterMapRestoreCase(t, row, owner, update, targets, published, false)
			if cgoABIPointerSize == 4 {
				runOriginalMonsterMapRestoreCase(t, row, owner, update, targets, published, true)
			}
		})
	}
}

func runOriginalMonsterMapRestoreCase(t *testing.T, row originalMonsterMapRestoreCase, owner *server.Object, update *server.MonsterUpdateData, targets map[int32]*server.Object, waypoint *server.Waypoint, pe32 bool) {
	t.Helper()
	*update = server.MonsterUpdateData{
		AIStackIndex:       -1,
		SightTargetCount:   uint8(len(row.Sight)),
		PathTraversalCount: uint8(len(row.Path)),
	}
	owner.ObjFlags = 0
	if row.Marked {
		owner.ObjFlags = object.FlagMarked
	}
	refs := &server.MonsterActionRefs{
		Current:               row.Current,
		HeardSourceScriptID:   row.Heard,
		PreviousEnemyScriptID: row.Previous,
		Preferred:             row.Preferred,
	}
	copy(refs.Seen[:], row.Sight)
	copy(refs.TraversalScriptIDs[:], row.Path)
	const started = 29
	if row.Action != ai.ACTION_IDLE {
		update.AIStackIndex = 0
		update.AIStack[0] = server.AIStackItem{Action: uint32(row.Action), Started: started}
		if row.Action == ai.ACTION_ROAM {
			refs.AIWaypoints[0][0] = uint32(row.Argument)
		} else {
			refs.AIObjects[0][0] = row.Argument
		}
	}
	if pe32 {
		// Use the original DWORD representation in the foreign PE32 record.
		writeID := func(slot **server.Object, id int32) {
			*(*uint32)(unsafe.Pointer(slot)) = uint32(id)
		}
		for i, id := range row.Sight {
			writeID(&update.SightTargets[i], id)
		}
		writeID(&update.CurrentEnemy, row.Current)
		writeID(&update.PreferredEnemy, row.Preferred)
		update.HeardSourceNetCode = uint32(row.Heard)
		update.PreviousEnemyNetCode = uint32(row.Previous)
		for i, id := range row.Path {
			update.PathTraversalNetCodes[i] = uint32(id)
		}
		update.AIStack[0].Args[0] = uintptr(uint32(row.Argument))
	} else {
		owner.StoreMonsterActionRefs(refs)
	}
	restoreMonsterMapReferences4DBAFB(owner)

	if update.SightTargetCount != row.SightCount || update.PathTraversalCount != row.PathCount ||
		update.HeardSourceNetCode != row.HeardCode || update.PreviousEnemyNetCode != row.PreviousCode ||
		update.CurrentEnemy != targets[row.CurrentTarget] || update.PreferredEnemy != targets[row.PreferredTarget] {
		t.Errorf("PE32=%t restored counts=%d/%d, net codes=%#x/%#x, targets=%p/%p", pe32,
			update.SightTargetCount, update.PathTraversalCount, update.HeardSourceNetCode, update.PreviousEnemyNetCode, update.CurrentEnemy, update.PreferredEnemy)
	}
	var wantSight [16]uintptr
	for i, target := range row.AfterSight {
		if pe32 && target == originalUnresolvedMonsterReference {
			wantSight[i] = uintptr(uint32(row.Sight[i]))
		} else {
			wantSight[i] = uintptr(unsafe.Pointer(targets[target]))
		}
	}
	for i, target := range update.SightTargets {
		if got := uintptr(unsafe.Pointer(target)); got != wantSight[i] {
			t.Errorf("PE32=%t, sight target %d = %#x, want %#x", pe32, i, got, wantSight[i])
		}
	}
	var wantPath [8]uint32
	if pe32 {
		copy(wantPath[:], row.AfterPath)
	} else {
		copy(wantPath[:], row.AfterPath[:row.PathWrites])
	}
	if update.PathTraversalNetCodes != wantPath {
		t.Errorf("PE32=%t, path traversal codes = %v, want %v", pe32, update.PathTraversalNetCodes, wantPath)
	}
	if row.Action != ai.ACTION_IDLE {
		var wantArgument uintptr
		switch {
		case pe32 && row.ActionTarget == originalUnresolvedMonsterReference:
			wantArgument = uintptr(uint32(row.Argument))
		case row.Action == ai.ACTION_ROAM && row.ActionTarget == int32(waypoint.Index):
			wantArgument = uintptr(unsafe.Pointer(waypoint))
		case row.Action == ai.ACTION_FACE_OBJECT:
			wantArgument = uintptr(unsafe.Pointer(targets[row.ActionTarget]))
		}
		want := server.AIStackItem{Action: uint32(row.Action), Args: [4]uintptr{wantArgument}, Started: started}
		if got := update.AIStack[0]; got != want {
			t.Errorf("PE32=%t, action = %+v, want %+v", pe32, got, want)
		}
	}
	if owner.TakeMonsterActionRefs() != nil {
		t.Error("pending references were not consumed")
	}
}
