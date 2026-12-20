package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

type originalMapGroup struct {
	Name    string
	Index   uint32
	Kind    server.MapGroupKind
	Members [][2]uint32
}

func TestStagedMapGroupPublicationAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504720 and 00504760 ran the registered index scan,
	// formatter, member lookups and list insertion with synthetic groups.
	data, err := os.ReadFile("testdata/mapgen_staged_group_publish_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type call struct {
		Call string
		Name string
		Word uint32
	}
	var cases []struct {
		Name               string
		Publish            bool
		Result             int32
		Staged, Existing   []originalMapGroup
		Objects, Waypoints [][2]uint32
		Delta              [2]int32
		Ordinal            int32
		NextOrdinal        *int32
		Calls              []call
		AfterStaging       []originalMapGroup
		AfterRegistration  []originalMapGroup
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var callCount, nameReadCount int
	for _, tc := range cases {
		callCount += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			s := newMapGroupTestServer(t)
			setMembers := func(group *server.MapGroup, words [][2]uint32) {
				t.Helper()
				for _, word := range slices.Backward(words) {
					member := s.MapGroups.AllocItem.NewObject()
					if member == nil {
						t.Fatal("allocate group member")
					}
					member.IndexOrWallXWord, member.WallYWord = word[0], word[1]
					member.NextItem, member.PrevItem = group.Items, nil
					if group.Items != nil {
						group.Items.PrevItem = member
					}
					group.Items = member
				}
			}
			for _, entry := range slices.Backward(tc.Existing) {
				if s.MapGroups.MapLoadAddGroup57C0C0(entry.Name, entry.Index, byte(entry.Kind)) != 1 {
					t.Fatalf("register existing group %q", entry.Name)
				}
				setMembers(s.MapGroups.GetFirstMapGroup(), entry.Members)
			}
			for _, entry := range slices.Backward(tc.Staged) {
				prior := s.MapGroups.StagedGroups
				s.MapGroups.StageMapGroup_504600(entry.Name, entry.Index, byte(entry.Kind))
				if s.MapGroups.StagedGroups == prior {
					t.Fatalf("stage group %q", entry.Name)
				}
				setMembers(s.MapGroups.StagedGroups.Group, entry.Members)
			}
			for _, object := range slices.Backward(tc.Objects) {
				s.Objs.Pending = &server.Object{ScriptIDVal: int32(object[0]), Extent: object[1], ObjNext: s.Objs.Pending}
			}
			for _, waypoint := range slices.Backward(tc.Waypoints) {
				s.WPs.Pending = &server.Waypoint{OriginalIndex: waypoint[0], Index: waypoint[1], WpNext: s.WPs.Pending}
			}
			originalHead := s.MapGroups.GetFirstMapGroup()
			next := s.MapGroups.StagedGroups
			ordinal := tc.Ordinal
			var names []call
			readOrdinal := func() int {
				if next == nil {
					t.Fatal("unexpected ordinal read after the last staged group")
				}
				if s.MapGroups.GetFirstMapGroup() != originalHead {
					t.Fatal("group registered before relocation completed")
				}
				value := ordinal
				names = append(names, call{Call: "group-name", Name: next.Group.ID(), Word: uint32(value)})
				next = next.Next
				if tc.NextOrdinal != nil {
					ordinal = *tc.NextOrdinal
				}
				return int(value)
			}
			x, y := uint32(tc.Delta[0]), uint32(tc.Delta[1])
			if tc.Publish {
				if result := s.publishStagedMapGroups(x, y, readOrdinal); result != tc.Result {
					t.Errorf("publish returned %d, want %d", result, tc.Result)
				}
			} else {
				s.relocateStagedMapGroups_504760(x, y, readOrdinal)
			}
			wantNames := slices.DeleteFunc(slices.Clone(tc.Calls), func(event call) bool { return event.Call != "group-name" })
			nameReadCount += len(wantNames)
			if !slices.Equal(names, wantNames) {
				t.Errorf("group name reads = %+v, want %+v", names, wantNames)
			}

			var staged, registered []originalMapGroup
			for ref := s.MapGroups.StagedGroups; ref != nil; ref = ref.Next {
				staged = append(staged, snapshotOriginalMapGroup(ref.Group))
			}
			for group := s.MapGroups.GetFirstMapGroup(); group != nil; group = group.Next() {
				if len(registered) >= len(tc.AfterRegistration) {
					t.Fatal("registered group list has an unexpected successor")
				}
				registered = append(registered, snapshotOriginalMapGroup(group))
			}
			equal := func(a, b originalMapGroup) bool {
				return a.Name == b.Name && a.Index == b.Index && a.Kind == b.Kind && slices.Equal(a.Members, b.Members)
			}
			if !slices.EqualFunc(staged, tc.AfterStaging, equal) {
				t.Errorf("staged groups = %+v, want %+v", staged, tc.AfterStaging)
			}
			if !slices.EqualFunc(registered, tc.AfterRegistration, equal) {
				t.Errorf("registered groups = %+v, want %+v", registered, tc.AfterRegistration)
			}
		})
	}
	if len(cases) != 10 || callCount != 45 || nameReadCount != 15 {
		t.Fatalf("comparison coverage = %d cases, %d native calls, %d ordinal reads", len(cases), callCount, nameReadCount)
	}
}

func snapshotOriginalMapGroup(group *server.MapGroup) originalMapGroup {
	result := originalMapGroup{Name: group.ID(), Index: group.Index(), Kind: group.GroupType()}
	for member := group.First(); member != nil; member = member.Next() {
		result.Members = append(result.Members, [2]uint32{member.IndexOrWallXWord, member.WallYWord})
	}
	return result
}
