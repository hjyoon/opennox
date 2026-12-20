package server

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestMapGroupMemberAdditionAgainstGameEXE(t *testing.T) {
	// GAME.EXE 0057C130 and 005046A0 ran with controlled member allocation.
	type event struct {
		Call, Token string
	}
	type groupState struct {
		Kind                    byte
		Index                   uint32
		Name, Items, Next, Prev string
	}
	type refState struct {
		Group, Next, Prev string
	}
	type itemState struct {
		Word, WallY uint32
		Next, Prev  string
	}
	type state struct {
		Registered, Staged                 string
		Left, Right                        groupState
		LeftRef, RightRef                  refState
		FirstItem, SecondItem, CreatedItem itemState
	}

	data, err := os.ReadFile("testdata/map_group_member_add_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Entry, Fail               string
		Kind, RightKind                 byte
		Index                           uint32
		ChangeKind                      *byte
		ReplaceGroup, Duplicate, Empty  bool
		NilWords, ExistingItems, Result bool
		Calls                           []event
		After                           state
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	calls := 0
	for _, tc := range cases {
		calls += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			const sourceIndex = 0xf0000010
			left := &MapGroup{kind: tc.Kind, GroupIndex: sourceIndex}
			right := &MapGroup{kind: tc.RightKind, GroupIndex: sourceIndex + 1}
			if tc.Duplicate {
				right.GroupIndex = sourceIndex
			}
			left.SetID("left")
			right.SetID("right")
			left.nextRegisteredGroup, right.previousRegisteredGroup = right, left
			leftRef, rightRef := &MapGroupRef{Group: left}, &MapGroupRef{Group: right}
			leftRef.Next, rightRef.Prev = rightRef, leftRef
			first, second := &MapGroupItem{}, &MapGroupItem{}
			created := &MapGroupItem{IndexOrWallXWord: 0xccaabb99, WallYWord: 0x88776655, NextItem: second, PrevItem: first}
			if tc.ExistingItems {
				left.Items, right.Items = first, second
			}
			var groups ServerMapGroups
			if !tc.Empty {
				groups.registeredHead, groups.StagedGroups = left, leftRef
			}

			var observed []event
			allocate := func() *MapGroupItem {
				observed = append(observed, event{Call: "alloc-item"})
				if tc.ChangeKind != nil {
					left.kind = *tc.ChangeKind
				}
				if tc.ReplaceGroup {
					leftRef.Group = right
				}
				if tc.Fail == "item" {
					return nil
				}
				return created
			}
			itemName := map[*MapGroupItem]string{first: "first-item", second: "second-item", created: "created-item"}
			release := func(member *MapGroupItem) {
				observed = append(observed, event{Call: "free-item", Token: itemName[member]})
			}
			var words []uint32
			if !tc.NilWords {
				words = []uint32{0x85432109, 0xfedcba98}
			}
			var success bool
			switch tc.Entry {
			case "registered":
				success = groups.addRegisteredGroupItem(words, tc.Index, allocate, release) != 0
			case "staged":
				success = groups.addStagedGroupItem(words, tc.Index, allocate) != 0
			default:
				t.Fatalf("unexpected group path %q", tc.Entry)
			}
			if success != tc.Result || !slices.Equal(observed, tc.Calls) {
				t.Errorf("member addition = (%t, %v), want (%t, %v)", success, observed, tc.Result, tc.Calls)
			}

			groupName := map[*MapGroup]string{left: "left", right: "right"}
			refName := map[*MapGroupRef]string{leftRef: "left-ref", rightRef: "right-ref"}
			snapshotGroup := func(group *MapGroup) groupState {
				return groupState{
					Kind: group.kind, Index: group.GroupIndex, Name: group.ID(), Items: itemName[group.Items],
					Next: groupName[group.nextRegisteredGroup], Prev: groupName[group.previousRegisteredGroup],
				}
			}
			snapshotRef := func(ref *MapGroupRef) refState {
				return refState{Group: groupName[ref.Group], Next: refName[ref.Next], Prev: refName[ref.Prev]}
			}
			snapshotItem := func(item *MapGroupItem) itemState {
				return itemState{Word: item.IndexOrWallXWord, WallY: item.WallYWord, Next: itemName[item.Next()], Prev: itemName[item.PrevItem]}
			}
			after := state{
				Registered: groupName[groups.registeredHead], Staged: refName[groups.StagedGroups],
				Left: snapshotGroup(left), Right: snapshotGroup(right), LeftRef: snapshotRef(leftRef), RightRef: snapshotRef(rightRef),
				FirstItem: snapshotItem(first), SecondItem: snapshotItem(second), CreatedItem: snapshotItem(created),
			}
			if after != tc.After {
				t.Errorf("member state = %+v, want %+v", after, tc.After)
			}
		})
	}
	if len(cases) != 15 || calls != 12 {
		t.Fatalf("capture coverage = %d cases, %d allocator calls", len(cases), calls)
	}
}
