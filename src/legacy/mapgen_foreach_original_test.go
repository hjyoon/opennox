package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenForeachAgainstGameEXE(t *testing.T) {
	// The fixture executes GAME.EXE 00521C60 with the actual first/next
	// staged-object accessors. Inventory creation is recorded at 00521FE0.
	type objectRecord struct {
		Type uint16
		Next uint32
	}
	type ruleRecord struct {
		Type, Choices, Next uint32
	}
	type event struct {
		Call                  string
		Object, Rule, Choices uint32
	}
	data, err := os.ReadFile("testdata/mapgen_foreach_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                   string
		Objects                []objectRecord
		Rules                  []ruleRecord
		Head, RuleHead, Placed uint32
		Selected, Loaded       int32
		Mutation               *struct {
			AfterObject, ObjectIndex, RuleIndex uint32
			NewObject                           *objectRecord
			NewRule                             *ruleRecord
		}
		Events []event
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 19 {
		t.Fatalf("original comparison has %d cases, want 19", len(cases))
	}
	totalEvents := 0
	for _, sample := range cases {
		totalEvents += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) {
			objects := make([]server.Object, len(sample.Objects))
			objectIndex := make(map[*server.Object]uint32, len(objects))
			objectAt := func(index uint32) *server.Object {
				if index == 0 {
					return nil
				}
				return &objects[index-1]
			}
			setObject := func(index uint32, record objectRecord) {
				object := objectAt(index)
				object.TypeInd = record.Type
				object.ObjNext = objectAt(record.Next)
			}
			for i, record := range sample.Objects {
				index := uint32(i + 1)
				setObject(index, record)
				objectIndex[objectAt(index)] = index
			}
			rules := make([]mapGenForeachRecord, len(sample.Rules))
			setRule := func(index uint32, record ruleRecord) {
				rules[index-1] = mapGenForeachRecord{objectType: record.Type, choiceToken: record.Choices, nextToken: record.Next}
			}
			for i, record := range sample.Rules {
				setRule(uint32(i+1), record)
			}

			priorStaging, priorArchive := mapStaging, mapArchive
			selection := &mapgenTileState_97CB60().selectedArchiveIndex
			priorSelection := *selection
			t.Cleanup(func() {
				mapStaging, mapArchive = priorStaging, priorArchive
				*selection = priorSelection
			})
			mapStaging = &mapStagingState{loadedArchiveIndex: uint32(sample.Loaded), placementFlag: sample.Placed}
			if head := objectAt(sample.Head); head != nil {
				mapStaging.objectHead = &mapStagedObject{Object: head}
			}
			// Reload attempts stop at an empty archive's index check.
			mapArchive = &mapArchiveState{}
			*selection = uint32(sample.Selected)
			var events []event
			mapGenApplyForeach521C60(
				func() *server.Object {
					events = append(events, event{Call: "first"})
					return firstMapgenStagedObject_504980()
				},
				func(object *server.Object) *server.Object {
					events = append(events, event{Call: "next", Object: objectIndex[object]})
					return nextMapgenStagedObject_5049C0(object)
				},
				func(ref uintptr) *mapGenForeachRecord {
					events = append(events, event{Call: "rule", Rule: uint32(ref)})
					if ref == 0 {
						return nil
					}
					return &rules[ref-1]
				},
				func(object *server.Object, choices uint32) {
					index := objectIndex[object]
					events = append(events, event{Call: "apply", Object: index, Choices: choices})
					if change := sample.Mutation; change != nil && change.AfterObject == index {
						if change.NewObject != nil {
							setObject(change.ObjectIndex, *change.NewObject)
						}
						if change.NewRule != nil {
							setRule(change.RuleIndex, *change.NewRule)
						}
					}
				},
				uintptr(sample.RuleHead),
			)
			if !slices.Equal(events, sample.Events) {
				t.Errorf("staged inventory trace = %+v, want %+v", events, sample.Events)
			}
		})
	}
	if totalEvents != 190 {
		t.Fatalf("original comparison has %d trace events, want 190", totalEvents)
	}
}
