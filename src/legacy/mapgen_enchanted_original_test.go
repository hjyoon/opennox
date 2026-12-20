package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenEnchantedItemAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005221A0 chooses a named or random item, then rolls for each
	// modifier. The fixture observes the original RNG and modifier calls.
	type event struct {
		Kind, Name string
		Args       []int32
	}
	data, err := os.ReadFile("testdata/mapgen_enchanted_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		IDs   map[string]int32
		Cases []struct {
			Name, Expression string
			Entries          []struct {
				Alias, Object string
				Counts, Lists [4]int
			}
			Rolls           []int32
			Chances         [4]int32
			Created, Result bool
			Missing         []int32
			Mutations       []struct {
				Roll, Entry, Slot      int
				Count, List, Threshold *int
			}
			Events []event
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 23 {
		t.Fatalf("original comparison has %d enchanted items, want 23", len(fixture.Cases))
	}

	writeName := func(dst *mapgenDecorChar, text string) {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(dst)), len(mapgenItemModifierName{})), text)
	}
	listNames := [5][4]string{
		{"Edge", "NONE", "Reach", "Light"},
		{"Haste", "Heavy", "NoNe", "Grip"},
		{"Ward", "None", "Curse", "Ember"},
		{"Guard", "Frost", "Venom", "none"},
		{"Recall", "Reserve", "Late", "none"},
	}
	var lists [5][4]mapgenItemModifierName
	var listTokens [5]uint32
	for i, names := range listNames {
		for j, name := range names {
			copy(lists[i][j][:], name)
		}
		ptr := unsafe.Pointer(&lists[i][0])
		listTokens[i] = registerMapgenPointer(ptr)
		t.Cleanup(func() { forgetMapgenPointer(ptr) })
	}

	totalCalls := 0
	for _, sample := range fixture.Cases {
		totalCalls += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) {
			var name [60]mapgenDecorChar
			writeName(&name[0], sample.Expression)
			entries := make([]mapgenItemSetEntry, len(sample.Entries))
			tokens := make([]uint32, len(entries))
			for i := range entries {
				ptr := unsafe.Pointer(&entries[i])
				tokens[i] = registerMapgenPointer(ptr)
				t.Cleanup(func() { forgetMapgenPointer(ptr) })
			}
			for i, spec := range sample.Entries {
				record := &entries[i]
				writeName(&record.lookup_name[0], spec.Alias)
				writeName(&record.object_name[0], spec.Object)
				for slot, count := range spec.Counts {
					record.modifier_counts[slot] = legacyUint32(count)
					record.modifier_tokens[slot] = legacyUint32(listTokens[spec.Lists[slot]])
				}
				if next := i + 1; next < len(tokens) {
					record.next_token = legacyUint32(tokens[next])
				}
			}
			var ref mapgenDecorAddress
			if len(tokens) != 0 {
				ref = mapgenDecorAddress(tokens[0])
			}
			chances := sample.Chances
			effects := make(map[int32]*server.ModifierEff, len(fixture.IDs))
			effectIDs := map[*server.ModifierEff]int32{nil: -1}
			for _, id := range fixture.IDs {
				effect := &server.ModifierEff{}
				effects[id], effectIDs[effect] = effect, id
			}
			unit := &server.Object{}
			var events []event
			draw := 0
			got := mapGenMakeEnchantedItem5221A0(&name[0], ref, legacyInt32(len(entries)), &chances, mapgenEnchantedItemRuntime5221A0{
				roll: func(low, high int32) int32 {
					index := draw
					draw++
					result := low
					if index < len(sample.Rolls) {
						result = sample.Rolls[index]
					}
					events = append(events, event{Kind: "roll", Args: []int32{low, high, result}})
					for _, mutation := range sample.Mutations {
						if mutation.Roll != index {
							continue
						}
						entry := &entries[mutation.Entry]
						if mutation.Count != nil {
							entry.modifier_counts[mutation.Slot] = legacyUint32(*mutation.Count)
						}
						if mutation.List != nil {
							entry.modifier_tokens[mutation.Slot] = legacyUint32(listTokens[*mutation.List])
						}
						if mutation.Threshold != nil {
							chances[mutation.Slot] = int32(*mutation.Threshold)
						}
					}
					return result
				},
				create: func(typeName string) *server.Object {
					events = append(events, event{Kind: "create", Name: typeName})
					if sample.Created {
						return unit
					}
					return nil
				},
				findModifier: func(name string) *server.ModifierEff {
					id, ok := fixture.IDs[name]
					if !ok {
						t.Fatalf("unexpected modifier name %q", name)
					}
					events = append(events, event{Kind: "lookup", Name: name}, event{Kind: "effect", Args: []int32{id}})
					if slices.Contains(sample.Missing, id) {
						return nil
					}
					return effects[id]
				},
				apply: func(target *server.Object, attrs *server.ModifierInitData) {
					if target != unit || attrs.TrailingWord != 0 {
						t.Fatal("modifier application received unexpected arguments")
					}
					values := make([]int32, len(attrs.Modifiers))
					for i, effect := range attrs.Modifiers {
						values[i] = effectIDs[effect]
					}
					events = append(events, event{Kind: "apply", Args: values})
				},
			})
			if got != nil && got != unit || (got != nil) != sample.Result {
				t.Errorf("created object %p, original returned object: %t", got, sample.Result)
			}
			if !slices.EqualFunc(events, sample.Events, func(got, want event) bool {
				return got.Kind == want.Kind && got.Name == want.Name && slices.Equal(got.Args, want.Args)
			}) {
				t.Errorf("service calls %+v, want %+v", events, sample.Events)
			}
		})
	}
	if totalCalls != 133 {
		t.Fatalf("original comparison has %d calls, want 133", totalCalls)
	}
}
