package opennox

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func newMapGroupTestServer(t *testing.T) *Server {
	t.Helper()
	oldFlags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	s := &Server{Server: new(server.Server)}
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.MapGroups.StagedGroups = nil
		s.MapGroups.Free()
	})
	return s
}

func TestWallGroupByHandleUsesResolvedWallKind(t *testing.T) {
	s := newMapGroupTestServer(t)
	for _, group := range []struct {
		index uint32
		kind  server.MapGroupKind
		name  string
	}{
		{1, server.MapGroupWalls, "Vault:Walls"},
		{2, server.MapGroupObjects, "Vault:Objects"},
		{3, server.MapGroupGroups, "Vault:Nested"},
	} {
		if s.MapGroups.MapLoadAddGroup57C0C0(group.name, group.index, byte(group.kind)) != 1 {
			t.Fatalf("register group %d", group.index)
		}
	}
	if s.MapGroups.AddMapGroupItem_57C130([]uint32{1}, 3) != 1 {
		t.Fatal("connect nested wall group")
	}
	script := s.NoxScript()
	for _, tc := range []struct {
		index int
		wall  bool
	}{{1, true}, {2, false}, {3, true}} {
		handle := nsWallGroup{s: s, g: s.MapGroups.GroupByIndex_57C0A0(tc.index)}
		got := script.WallGroupByHandle(handle)
		if (got != nil) != tc.wall || got != nil && got.ScriptID() != tc.index {
			t.Errorf("handle %d returned %v, want wall group=%t", tc.index, got, tc.wall)
		}
	}
}

func TestStagedMapGroupRelocationKeepsSignedPE32Values(t *testing.T) {
	s := newMapGroupTestServer(t)
	storedScriptID := uint32(0x8abcdeff)
	s.Objs.Pending = &server.Object{ScriptIDVal: int32(storedScriptID), Extent: 0x1234abcd}
	s.MapGroups.StageMapGroup_504600("objects", 7, uint8(server.MapGroupObjects))
	s.MapGroups.StageMapGroup_504600("walls", 9, uint8(server.MapGroupWalls))
	if s.MapGroups.AddStagedMapGroupItem_5046A0([]uint32{storedScriptID}, 7) != 1 ||
		s.MapGroups.AddStagedMapGroupItem_5046A0([]uint32{0, 0}, 9) != 1 {
		t.Fatal("add staged members")
	}
	deltaX, deltaY := int32(-37), int32(-60)
	if s.PublishStagedMapGroups_504720(uint32(deltaX), uint32(deltaY)) != 1 {
		t.Fatal("publish staged groups")
	}
	object := s.MapGroups.GroupByIndex_57C0A0(7)
	if got := object.First().IndexOrWallXWord; got != 0x1234abcd {
		t.Errorf("relocated signed script ID became %#x, want extent %#x", got, 0x1234abcd)
	}
	wall := s.MapGroups.GroupByIndex_57C0A0(9).First()
	if x, y := int32(wall.IndexOrWallXWord), int32(wall.WallYWord); x != -1 || y != -2 {
		t.Errorf("relocated wall coordinates = (%d, %d), want (-1, -2)", x, y)
	}
}

func TestGeneratedMapGroupNamesUseTheWorldPlacementOrdinal(t *testing.T) {
	for _, test := range []struct {
		ordinal uint32
		name    string
	}{{7, "walls%7"}, {11, "walls%11"}} {
		s := newMapGroupTestServer(t)
		s.MapgenWorkspace.Script.PlacementOrdinal = test.ordinal
		s.MapGroups.StageMapGroup_504600("walls", 3, uint8(server.MapGroupWalls))
		if s.PublishStagedMapGroupsInWorld_504720(0, 0) != 1 {
			t.Fatal("publish generated wall group")
		}
		group := s.MapGroups.GroupByIndex_57C0A0(3)
		if group == nil || group.ID() != test.name {
			t.Errorf("world ordinal %d did not publish %q", test.ordinal, test.name)
		}
	}
}
