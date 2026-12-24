package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedGroupCleanupAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504024 recorded pool returns, reference frees and the staging reset.
	data, err := os.ReadFile("testdata/mapgen_staged_group_cleanup_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name               string
		Placed             uint32
		Flip               *uint32
		Empty, SecondEmpty bool
		Calls              []struct {
			Call, Role string
			Placed     uint32
		}
		StagedHead, StagedAux uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var callCount int
	for _, tc := range cases {
		callCount += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			priorStaging := *mapStaging
			slots := memmap.Slice(0x5D4594, stagedMapWallOriginOffset_75AD90)[:0x75ADEC-0x75AD90]
			priorSlots := slices.Clone(slots)
			archivePath, releaseArchivePath := alloc.New(mapgenPathBuffer{})
			stagingPath, releaseStagingPath := alloc.New(mapgenPathBuffer{})
			t.Cleanup(func() {
				*mapStaging = priorStaging
				copy(slots, priorSlots)
				releaseStagingPath()
				releaseArchivePath()
			})
			*mapStaging = mapStagingState{placementFlag: tc.Placed, archivePath: archivePath, stagingPath: stagingPath}
			aux := memmap.PtrUint32(0x5D4594, stagedMapGroupResetWordOffset_75ADE4)
			*aux = 0xabcd

			srv := &server.Server{}
			groups := &srv.MapGroups
			t.Cleanup(groups.Free)
			groupRefs := make(map[string]*server.MapGroup)
			itemRefs := make(map[string]*server.MapGroupItem)
			if !tc.Empty {
				itemCount := 3
				if tc.SecondEmpty {
					itemCount = 2
				}
				groups.AllocItem = alloc.NewClassT("stage-cleanup-items", server.MapGroupItem{}, itemCount)
				groups.AllocGroup = alloc.NewClassT("stage-cleanup-groups", server.MapGroup{}, 2)
				first, second := groups.AllocGroup.NewObject(), groups.AllocGroup.NewObject()
				firstA, firstB := groups.AllocItem.NewObject(), groups.AllocItem.NewObject()
				firstA.NextItem, firstB.PrevItem = firstB, firstA
				first.Items = firstA
				groupRefs["first"], groupRefs["second"] = first, second
				itemRefs["first-a"], itemRefs["first-b"] = firstA, firstB
				if !tc.SecondEmpty {
					second.Items = groups.AllocItem.NewObject()
					itemRefs["second-a"] = second.Items
				}
				secondRef := &server.MapGroupRef{Group: second}
				firstRef := &server.MapGroupRef{Group: first, Next: secondRef}
				secondRef.Prev = firstRef
				groups.StagedGroups = firstRef
				if tc.Placed != 0 && tc.Flip == nil {
					groups.RegisterMapGroup_57C3B0(second)
					groups.RegisterMapGroup_57C3B0(first)
				}
			}

			var wantItems, wantGroups []string
			var wantPlacementReads []uint32
			for _, call := range tc.Calls {
				switch call.Call {
				case "free-item":
					wantItems = append(wantItems, call.Role)
				case "free-group":
					wantGroups = append(wantGroups, call.Role)
				case "free-ref":
					wantPlacementReads = append(wantPlacementReads, call.Placed)
				}
			}
			if tc.Flip == nil {
				FreeMapStaging_503F40(srv)
				if mapStaging.placementFlag != 0 {
					t.Errorf("placement flag remained %d after reset", mapStaging.placementFlag)
				}
				if tc.Placed != 0 && !tc.Empty && groups.GetFirstMapGroup() != groupRefs["first"] {
					t.Error("published groups lost their registered list")
				}
			} else {
				// The original oracle changes placement at the release of the first reference.
				// Observe the first group's pool state at the start of the next reference.
				var placementReads []uint32
				freeMapgenStagedGroups_504024(groups, func() bool {
					if len(placementReads) == 1 {
						wantLive := tc.Placed != 0
						if live := groups.AllocGroup.HasActiveObject(unsafe.Pointer(groupRefs["first"])); live != wantLive {
							t.Errorf("first group live at second reference = %t, want %t", live, wantLive)
						}
						mapStaging.placementFlag = *tc.Flip
					}
					placementReads = append(placementReads, mapStaging.placementFlag)
					return *stagedPlacementFlagInWorld(nil) == 0
				})
				if !slices.Equal(placementReads, wantPlacementReads) {
					t.Errorf("placement read per reference = %v, want %v", placementReads, wantPlacementReads)
				}
			}
			if groups.StagedGroups != nil || tc.StagedHead != 0 || *aux != tc.StagedAux {
				t.Fatalf("staging after cleanup = (%p, %#x), want (nil, %#x)", groups.StagedGroups, *aux, tc.StagedAux)
			}

			for name, item := range itemRefs {
				wantLive := !slices.Contains(wantItems, name)
				if live := groups.AllocItem.HasActiveObject(unsafe.Pointer(item)); live != wantLive {
					t.Errorf("%s live = %t, want %t", name, live, wantLive)
				}
			}
			for name, group := range groupRefs {
				wantLive := !slices.Contains(wantGroups, name)
				if live := groups.AllocGroup.HasActiveObject(unsafe.Pointer(group)); live != wantLive {
					t.Errorf("%s group live = %t, want %t", name, live, wantLive)
				}
			}
			// The pool returns freed records in reverse release order.
			for _, name := range slices.Backward(wantItems) {
				if got := groups.AllocItem.NewObject(); got != itemRefs[name] {
					t.Errorf("next reusable member = %p, want %s (%p)", got, name, itemRefs[name])
				}
			}
			for _, name := range slices.Backward(wantGroups) {
				if got := groups.AllocGroup.NewObject(); got != groupRefs[name] {
					t.Errorf("next reusable group = %p, want %s (%p)", got, name, groupRefs[name])
				}
			}
		})
	}
	if len(cases) != 7 || callCount != 33 {
		t.Fatalf("capture coverage = %d cases, %d native calls", len(cases), callCount)
	}
}
