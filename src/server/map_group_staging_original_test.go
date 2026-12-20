package server

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestStagedMapGroupCreationAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504600 ran with controlled reference and group allocation.
	data, err := os.ReadFile("testdata/mapgen_staged_group_creation_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Fail    string
		Kind          byte
		Index         uint32
		Empty, Result bool
		After         struct {
			Staged     string
			CreatedRef struct{ Group, Next, Prev string }
			Created    struct {
				Kind                    byte
				Index                   uint32
				Name, Items, Next, Prev string
			}
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 3 {
		t.Fatalf("got %d creation cases, want 3", len(cases))
	}
	flags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var groups ServerMapGroups
			groups.AllocGroup = alloc.NewClassT("stage-group-fixture", MapGroup{}, 1)
			t.Cleanup(groups.Free)
			baseline := &MapGroupRef{Group: &MapGroup{}}
			if !tc.Empty {
				groups.StagedGroups = baseline
			}
			if tc.Fail == "group" && groups.AllocGroup.NewObject() == nil {
				t.Fatal("exhaust the group pool")
			}
			prior := groups.StagedGroups
			groups.StageMapGroup_504600("prepared-template", tc.Index, tc.Kind)
			head := groups.StagedGroups
			if got := head != prior; got != tc.Result {
				t.Fatalf("new staged head = %t, want %t", got, tc.Result)
			}
			if !tc.Result {
				if head != baseline || tc.After.Staged != "left-ref" || baseline.Prev != nil {
					t.Fatal("allocation failure changed the staged list")
				}
				return
			}

			defer func() {
				// Release a foreign reference if this assertion is run on the old implementation.
				if _, foreign := alloc.AllocationSize(unsafe.Pointer(head)); foreign {
					alloc.Free(head)
				}
			}()
			if _, foreign := alloc.AllocationSize(unsafe.Pointer(head)); foreign {
				t.Error("staged reference still uses the foreign allocator")
			}
			if head.Group == nil || !groups.AllocGroup.HasActiveObject(unsafe.Pointer(head.Group)) {
				t.Fatal("new group is missing from its native-layout pool")
			}
			if head.Next != prior || head.Prev != nil || (prior != nil && prior.Prev != head) {
				t.Fatalf("staged reference links are incorrect, original links = %+v", tc.After.CreatedRef)
			}
			group := head.Group
			want := tc.After.Created
			if group.GroupType() != MapGroupKind(want.Kind) || group.Index() != want.Index || group.ID() != want.Name ||
				group.Items != nil || group.nextRegisteredGroup != nil || group.previousRegisteredGroup != nil {
				t.Fatalf("new group kind/index/name = %d/%#x/%q, want %+v", group.GroupType(), group.Index(), group.ID(), want)
			}
		})
	}
}
