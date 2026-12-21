package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenAreaRecordLifecycleAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00502D70 and 00503830 ran with controlled staging and I/O.
	type snapshot struct {
		Selected, Loaded, Placement, Sentinel, ScriptSize uint32
		Open                                              bool
	}
	type event struct {
		Call  string
		Index int32
		State snapshot
	}
	data, err := os.ReadFile("testdata/mapgen_area_record_lifecycle_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Read          string
		Index, Result       int32
		Count               uint32
		Select, Open, Seek  bool
		SelectionDuringRead *uint32
		Calls               []event
		After               snapshot
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var originalCalls, streamProtections int
	for _, tc := range cases {
		originalCalls += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			oldArchive, oldStaging := mapArchive, mapStaging
			sentinel := memmap.PtrUint32(0x5D4594, stagedMapLoadSentinelOffset_75ADE8)
			selection := &mapgenTileState_97CB60().selectedArchiveIndex
			oldSentinel, oldSelection := *sentinel, *selection
			t.Cleanup(func() {
				mapArchive, mapStaging = oldArchive, oldStaging
				*sentinel, *selection = oldSentinel, oldSelection
			})
			mapArchive = &mapArchiveState{archiveRecordCount: tc.Count, compiledScriptSize_75AE30: 88}
			mapStaging = &mapStagingState{loadedArchiveIndex: 1, placementFlag: 1}
			*sentinel, *selection = 9, 3

			var opened bool
			readState := func() snapshot {
				return snapshot{
					Selected: *selection, Loaded: mapStaging.loadedArchiveIndex,
					Placement: mapStaging.placementFlag, Sentinel: *sentinel, ScriptSize: mapArchive.compiledScriptSize_75AE30,
					Open: opened,
				}
			}
			var calls []event
			record := func(kind string, index int32) {
				calls = append(calls, event{Call: kind, Index: index, State: readState()})
			}
			ops := mapgenAreaLoadOps503830{
				freeStaging: func() {
					record("free-staging", 0)
					mapStaging.loadedArchiveIndex = math.MaxUint32
					mapStaging.placementFlag = 0
					resetStagedMapLoadSentinel_75ADE8()
				},
				open: func() bool {
					record("open", 0)
					opened = tc.Open
					return opened
				},
				seek: func(index int32) bool {
					record("seek", index)
					return opened && tc.Seek
				},
				read: func() bool {
					record("read", 0)
					mapArchive.compiledScriptSize_75AE30 = 52
					if tc.SelectionDuringRead != nil {
						*selection = *tc.SelectionDuringRead
					}
					return tc.Read == "ok"
				},
				close: func() {
					record("close", 0)
					opened = false
				},
			}
			load := func(index int32) int32 { return loadMapgenAreaRecordWithOps_503830(index, ops) }
			var result int32
			if tc.Select {
				result = selectMapgenArchiveRecordWithLoader_502D70(tc.Index, load)
			} else {
				result = load(tc.Index)
			}

			wantCalls, wantAfter := slices.Clone(tc.Calls), tc.After
			// Existing OpenNox stream guards close after a failed operation and
			// stop before seeking when the stream could not be opened.
			if !tc.Open {
				if last := len(wantCalls) - 1; last < 0 || wantCalls[last].Call != "seek" {
					t.Fatal("native open-failure trace must end at seek")
				} else {
					wantCalls[last] = event{Call: "close", State: tc.After}
				}
				streamProtections++
			} else if tc.After.Open {
				wantCalls = append(wantCalls, event{Call: "close", State: tc.After})
				wantAfter.Open = false
				streamProtections++
			}
			if !slices.Equal(calls, wantCalls) {
				t.Errorf("archive calls = %+v, want %+v", calls, wantCalls)
			}
			if got := readState(); got != wantAfter || result != tc.Result {
				t.Errorf("archive result and state = (%d, %+v), want (%d, %+v)", result, got, tc.Result, wantAfter)
			}
		})
	}
	if len(cases) != 16 || originalCalls != 50 || streamProtections != 6 {
		t.Fatalf("comparison coverage = %d cases, %d native calls, %d guarded failure paths",
			len(cases), originalCalls, streamProtections)
	}
}
