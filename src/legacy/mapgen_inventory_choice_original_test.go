package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenInventoryChoiceAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00521FE0 chooses an inventory group. The fixture runs its
	// item dispatch and the inventory relink at 00522300.
	type event struct {
		Kind, Name string
		Values     []int32
	}
	data, err := os.ReadFile("testdata/mapgen_inventory_choice_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string
		Groups []struct {
			Weight, Count int32
			Kinds         []uint32
		}
		Draw      int32
		Results   []bool
		Existing  int
		Modifiers [4]int32
		Mutations []struct {
			Attempt, Choice int
			Count           *int32
			Modifiers       *[4]int32
		}
		Events []event
		Head   int32
		Links  [][3]int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 32 {
		t.Fatalf("original comparison has %d inventory choices, want 32", len(cases))
	}

	choiceSetup := func(words [4]int32) [mapgenItemSetSlotCount]mapgenItemSet {
		return [mapgenItemSetSlotCount]mapgenItemSet{
			{head: legacyUint32(words[0]), count: words[1]},
			{head: legacyUint32(words[2]), count: words[3]},
		}
	}
	totalCalls, totalLinks := 0, 0
	for _, sample := range cases {
		totalCalls += len(sample.Events)
		totalLinks += len(sample.Links)
		t.Run(sample.Name, func(t *testing.T) {
			setup := choiceSetup(sample.Modifiers)
			choices := make([]mapGenChoiceRecord, len(sample.Groups))
			for i, group := range sample.Groups {
				choice := &choices[i]
				choice.weight, choice.count = group.Weight, group.Count
				for j, kind := range group.Kinds {
					choice.items[j].kind = kind
					copy(choice.items[j].name[:], fmt.Sprintf("Choice%dItem%d", i, j))
				}
				if i+1 < len(choices) {
					choice.next = uint32(i + 2)
				}
			}
			resolve := func(ref uint32) *mapGenChoiceRecord {
				if ref == 0 {
					return nil
				}
				return &choices[ref-1]
			}
			holder := &server.Object{}
			items := make([]server.Object, len(sample.Links)+1)
			ids := map[*server.Object]int32{nil: 0, holder: -1}
			for i := 1; i <= len(sample.Links); i++ {
				ids[&items[i]] = int32(i)
			}
			for i := sample.Existing; i > 0; i-- {
				mapGenAttachInventory522300(holder, &items[i])
			}
			if sample.Existing > 0 && sample.Existing+1 < len(items) {
				items[sample.Existing+1].InvPrevItem = &items[sample.Existing]
			}
			idOf := func(item *server.Object) int32 {
				id, ok := ids[item]
				if !ok {
					t.Fatalf("unknown inventory object %p", item)
				}
				return id
			}
			attempt := 0
			create := func() *server.Object {
				index := attempt
				attempt++
				for _, mutation := range sample.Mutations {
					if mutation.Attempt != index {
						continue
					}
					if mutation.Count != nil {
						choices[mutation.Choice].count = *mutation.Count
					}
					if mutation.Modifiers != nil {
						setup = choiceSetup(*mutation.Modifiers)
					}
				}
				if index < len(sample.Results) && !sample.Results[index] {
					return nil
				}
				if index+sample.Existing+1 >= len(items) {
					t.Fatal("created too many objects")
				}
				return &items[index+sample.Existing+1]
			}
			var events []event
			var first *mapGenChoiceRecord
			if len(choices) > 0 {
				first = &choices[0]
			}
			mapGenApplyChoice521FE0(&setup, holder, first, mapGenChoiceServices{
				roll: func(low, high int32) int32 {
					events = append(events, event{Kind: "roll", Values: []int32{low, high, sample.Draw}})
					return sample.Draw
				},
				next: resolve,
				newObject: func(name *byte) *server.Object {
					events = append(events, event{Kind: "plain", Name: alloc.GoString(name)})
					return create()
				},
				enchant: func(name *byte, ref uint32, count int32) *server.Object {
					events = append(events, event{Kind: "enchanted", Name: alloc.GoString(name), Values: []int32{int32(ref), count}})
					return create()
				},
				spellbook: func(name *byte) *server.Object {
					events = append(events, event{Kind: "spellbook", Name: alloc.GoString(name)})
					return create()
				},
				attach: func(target, item *server.Object) {
					if target != holder {
						t.Fatal("inventory linked to a different holder")
					}
					events = append(events, event{Kind: "attach", Values: []int32{idOf(item)}})
					mapGenAttachInventory522300(target, item)
				},
			})
			if !slices.EqualFunc(events, sample.Events, func(got, want event) bool {
				return got.Kind == want.Kind && got.Name == want.Name && slices.Equal(got.Values, want.Values)
			}) {
				t.Errorf("service calls %+v, want %+v", events, sample.Events)
			}
			if got := idOf(holder.InvFirstItem); got != sample.Head {
				t.Errorf("first item %d, want %d", got, sample.Head)
			}
			for i, want := range sample.Links {
				item := &items[i+1]
				if got := [3]int32{idOf(item.InvHolder), idOf(item.InvNextItem), idOf(item.InvPrevItem)}; got != want {
					t.Errorf("item %d holder/next/previous = %v, want %v", i+1, got, want)
				}
			}
		})
	}
	if totalCalls != 201 || totalLinks != 115 {
		t.Fatalf("original comparison has %d calls and %d item records, want 201 and 115", totalCalls, totalLinks)
	}
}

func TestMapgenInventorySkipsRoomDirectives(t *testing.T) {
	holder := &server.Object{}
	choice := &mapGenChoiceRecord{weight: 100, count: 2}
	choice.items[0].kind, choice.items[1].kind = 1, 2
	mapGenApplyChoice521FE0(&[mapgenItemSetSlotCount]mapgenItemSet{}, holder, choice, mapGenChoiceServices{
		roll: func(int32, int32) int32 { return 1 },
		attach: func(*server.Object, *server.Object) {
			t.Fatal("room directive attached an inventory item")
		},
	})
	if holder.InvFirstItem != nil {
		t.Fatal("room directive added an inventory item")
	}
}
