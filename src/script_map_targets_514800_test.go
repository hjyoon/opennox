package opennox

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/server"
)

func newClassicMapTargetTestServer(t *testing.T) *Server {
	t.Helper()
	s := newMapGroupTestServer(t)
	s.Server.NoxScriptVM.Init(s.Server)
	s.noxScript.Init(s)
	t.Cleanup(s.ScriptObjectCache().Release)
	return s
}

type classicMapTargetTestGroup struct {
	index   uint32
	kind    server.MapGroupKind
	name    string
	members []uint32
}

func registerClassicMapTargetTestGroups(t *testing.T, s *Server, groups []classicMapTargetTestGroup) {
	t.Helper()
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if s.MapGroups.MapLoadAddGroup57C0C0(group.name, group.index, byte(group.kind)) != 1 {
			t.Fatalf("register map group %d", group.index)
		}
		for j := len(group.members) - 1; j >= 0; j-- {
			if s.MapGroups.AddMapGroupItem_57C130([]uint32{group.members[j], 0}, group.index) != 1 {
				t.Fatalf("add member %d to group %d", group.members[j], group.index)
			}
		}
	}
}

func classicBuiltinTestProgram(functionName, query string, builtin asm.Builtin, returnWords int, args ...uint32) []byte {
	return classicBuiltinTestProgramWithStrings(functionName, []string{query}, builtin, returnWords, args...)
}

func classicBuiltinTestProgramWithStrings(functionName string, strings []string, builtin asm.Builtin, returnWords int, args ...uint32) []byte {
	var code []uint32
	for _, arg := range args {
		code = append(code, uint32(asm.OpPushInt), arg)
	}
	code = append(code, uint32(asm.OpCallBuiltin), uint32(builtin), uint32(asm.OpReturn))
	raw := []byte("SCRIPT03STRG")
	word := func(value uint32) { raw = binary.LittleEndian.AppendUint32(raw, value) }
	text := func(value string) {
		word(uint32(len(value)))
		raw = append(raw, value...)
	}
	word(uint32(len(strings)))
	for _, value := range strings {
		text(value)
	}
	raw = append(raw, "CODE"...)
	word(1)
	raw = append(raw, "FUNC"...)
	text(functionName)
	word(uint32(returnWords))
	word(0) // Arguments.
	raw = append(raw, "SYMB"...)
	word(0) // Locals.
	word(0) // Unused.
	raw = append(raw, "DATA"...)
	word(uint32(len(code)) * 4)
	for _, value := range code {
		word(value)
	}
	raw = append(raw, "DONE"...)
	return raw
}

// Run a compiled call through the script loader, qualifier handling, and
// the normal builtin registry for the owning server.
func runClassicMapTargetBuiltin(t *testing.T, s *Server, functionName, query string, builtin asm.Builtin, returnWords int, args ...uint32) uint32 {
	t.Helper()
	raw := classicBuiltinTestProgram(functionName, query, builtin, returnWords, args...)
	vm := &s.Server.NoxScriptVM
	if err := vm.ReadScript(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	if err := vm.CallByIndex(0, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := vm.OperandStackDepth(); got != returnWords {
		t.Fatalf("builtin %d returned %d stack words, want %d", builtin, got, returnWords)
	}
	if returnWords == 0 {
		return 0
	}
	return vm.PopU32()
}

func TestClassicScriptWallUsesSignedDWORDGridTranslation(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	if world.Walls.InitHigh() == 0 {
		t.Fatal("initialize wall grid")
	}
	t.Cleanup(world.Walls.Free)
	if world.Walls.CreateAtGrid(image.Pt(11, 13)) == nil {
		t.Fatal("create test wall")
	}
	const wallHandle = 11<<16 | 13
	for _, test := range []struct {
		name string
		x, y uint32
		want uint32
	}{
		{name: "plain", x: 11, y: 13, want: wallHandle},
		{name: "whole-cell%9%23%0", x: 10, y: 13, want: wallHandle},
		// Original 00511ED4 wraps both axes before the signed division by 23.
		{name: "wrapped%9%23%-5", x: 0xe9bd37b1, y: 0x7a6f4df7, want: wallHandle},
		{name: "untranslated", x: 0xe9bd37b1, y: 0x7a6f4df7},
	} {
		if got := runClassicMapTargetBuiltin(t, world, test.name, "", asm.BuiltinWall, 1, test.x, test.y); got != test.want {
			t.Errorf("%s Wall(%#x, %#x) = %#x, want %#x", test.name, test.x, test.y, got, test.want)
		}
	}
}

func TestClassicMapTargetLookup514800(t *testing.T) {
	s := newClassicMapTargetTestServer(t)
	for _, entry := range []struct {
		index uint32
		name  string
	}{{73, "nOx:Gate%9"}, {0x80000001, "nOx:Gate%9"}, {71, "Else:Gate%9"}} {
		waypoint := &server.Waypoint{Index: entry.index, WpNext: s.WPs.List}
		waypoint.SetName(entry.name)
		s.WPs.List = waypoint
	}
	s.WPs.Pending = &server.Waypoint{Index: 75}
	s.WPs.Pending.SetName("nOx:OnlyPending%9")
	registerClassicMapTargetTestGroups(t, s, []classicMapTargetTestGroup{
		{33, server.MapGroupWalls, "nox:Gate%9", nil},
		{19, server.MapGroupObjects, "nox:Gate%9", nil},
		{11, server.MapGroupWaypoints, "nox:Gate%9", nil},
		{12, server.MapGroupWaypoints, "nox:Gate%9", nil},
		{26, server.MapGroupGroups, "nox:Mixed%9", []uint32{19, 11}},
		{27, server.MapGroupGroups, "nox:Nested%9", []uint32{11, 19}},
	})
	for _, tc := range []struct {
		builtin asm.Builtin
		query   string
		want    uint32
	}{
		{asm.BuiltinWaypoint, "Nox:Gate\x00ignored", 0x80000001},
		{asm.BuiltinWaypoint, "Gate", 71},
		{asm.BuiltinWaypoint, "Nox:gate", 0},
		{asm.BuiltinWaypoint, "Nox:OnlyPending", 0},
		{asm.BuiltinWaypointGroup, "Nox:Gate", 11},
		{asm.BuiltinObjectGroup, "Nox:Gate", 19},
		{asm.BuiltinWallGroup, "Nox:Gate", 33},
		{asm.BuiltinWaypointGroup, "Nox:Mixed", 0},
		{asm.BuiltinWaypointGroup, "Nox:Nested", 27},
		{asm.BuiltinObjectGroup, "Nox:Mixed", 26},
	} {
		if got := runClassicMapTargetBuiltin(t, s, "Probe%9%0%0", tc.query, tc.builtin, 1, 0); got != tc.want {
			t.Errorf("builtin %d(%q) returned %#x, want %#x", tc.builtin, tc.query, got, tc.want)
		}
	}
}

func TestClassicWaypointActions5126D0VisitMixedGroups(t *testing.T) {
	s := newClassicMapTargetTestServer(t)
	second := &server.Waypoint{Index: 73}
	first := &server.Waypoint{Index: 0x80000001, WpNext: second}
	s.WPs.List = first
	registerClassicMapTargetTestGroups(t, s, []classicMapTargetTestGroup{
		{19, server.MapGroupObjects, "Objects", nil},
		{11, server.MapGroupWaypoints, "First", []uint32{first.Index, 777, first.Index}},
		{12, server.MapGroupWaypoints, "Second", []uint32{second.Index}},
		{26, server.MapGroupGroups, "Mixed", []uint32{19, 11, 666, 28}},
		{28, server.MapGroupGroups, "Child", []uint32{12}},
		{29, server.MapGroupGroups, "Empty", nil},
	})
	for _, tc := range []struct {
		builtin       asm.Builtin
		group         uint32
		first, second uint32
	}{
		{asm.BuiltinWaypointGroupOn, 26, 0xa5f00003, 0x55000011},
		{asm.BuiltinWaypointGroupOff, 26, 0xa5f00002, 0x55000010},
		{asm.BuiltinWaypointGroupToggle, 26, 0xa5f00002, 0x55000010},
		{asm.BuiltinWaypointGroupToggle, 29, 0xa5f00002, 0x55000011},
		{asm.BuiltinWaypointGroupToggle, 777, 0xa5f00002, 0x55000011},
	} {
		first.Flags, second.Flags = 0xa5f00002, 0x55000011
		runClassicMapTargetBuiltin(t, s, "Probe", "", tc.builtin, 0, tc.group)
		if first.Flags != tc.first || second.Flags != tc.second {
			t.Errorf("builtin %d group %d: flags = %#x/%#x, want %#x/%#x", tc.builtin, tc.group, first.Flags, second.Flags, tc.first, tc.second)
		}
	}
}

func TestClassicMoveWaypoint513700UsesOriginalCoordinateWords(t *testing.T) {
	s := newClassicMapTargetTestServer(t)
	waypoint := &server.Waypoint{Index: 0x80000001, BucketColumn: 9, BucketRow: 7, Flags: 0xa5f00002}
	s.WPs.List = waypoint
	waypoint.WorldPosition = types.Pointf{X: math.Float32frombits(0xff812345), Y: math.Float32frombits(0x80000000)}
	if got := runClassicMapTargetBuiltin(t, s, "Probe", "", asm.BuiltinGetWaypointX, 1, waypoint.Index); got != 0xff812345 {
		t.Errorf("GetWaypointX returned %#x, want the raw coordinate word", got)
	}
	if got := runClassicMapTargetBuiltin(t, s, "Probe", "", asm.BuiltinGetWaypointY, 1, waypoint.Index); got != 0x80000000 {
		t.Errorf("GetWaypointY returned %#x, want negative zero", got)
	}
	for _, tc := range []struct {
		dx, dy       int32
		x, y, wx, wy uint32
	}{
		{16777217, -16777217, 0xcb800000, 0x4b800000, 0x3f800000, 0xbf800000},
		{1, -1, 0x33800001, 0xb3800001, 0x3f800000, 0xbf800000},
		{0, 0, 0xff812345, 0x7fc54321, 0xffc12345, 0x7fc54321},
		{2147483647, -2147483648, 0xbf800000, 0x3f800000, 0x4effffff, 0xceffffff},
		{0, 0, 0x80000000, 1, 0, 1},
	} {
		qualifiedName := fmt.Sprintf("Probe%%9%%%d%%%d", tc.dx, tc.dy)
		runClassicMapTargetBuiltin(t, s, qualifiedName, "", asm.BuiltinMoveWaypoint, 0, waypoint.Index, tc.x, tc.y)
		x, y := math.Float32bits(waypoint.WorldPosition.X), math.Float32bits(waypoint.WorldPosition.Y)
		if x != tc.wx || y != tc.wy {
			t.Errorf("MoveWaypoint with offset (%d, %d): coordinates = %#x/%#x, want %#x/%#x", tc.dx, tc.dy, x, y, tc.wx, tc.wy)
		}
		if waypoint.BucketColumn != 9 || waypoint.BucketRow != 7 || waypoint.Flags != 0xa5f00002 {
			t.Fatal("MoveWaypoint changed the stored bucket or flag words")
		}
	}
}
