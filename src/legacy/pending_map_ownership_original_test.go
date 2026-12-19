package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00516FC0 runs the original ownership list walk and reset. The
// reference supplies the allocator and services for looking up and linking
// objects, and one callback can call the original enqueue routine.
func TestOriginalPendingMapOwnershipResolution(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_PENDING_MAP_OWNERSHIP")
	if path == "" {
		path = "testdata/pending_map_ownership_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Present []int32
		Cases   []struct {
			Records       [][2]int32
			DuringLink    *[2]int32
			Added         int
			First, Second [][4]int32
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Cases) < 6 {
		t.Fatalf("invalid original pending map ownership trace %s: %v", path, err)
	}
	objects := make(map[int32]*server.Object, len(fixture.Present))
	for _, id := range fixture.Present {
		objects[id] = &server.Object{ScriptIDVal: id}
	}
	var differences, eventCount int
	for i, tc := range fixture.Cases {
		var queue pendingMapOwnershipQueue
		queue.initialize_516EE0()
		added := 0
		for _, record := range tc.Records {
			if queue.enqueue_516F90(record[0], record[1]) {
				added++
			}
		}
		var trace [][4]int32
		pending := tc.DuringLink
		lookup := func(id int32) *server.Object {
			trace = append(trace, [4]int32{1, id, int32(len(queue.entries))})
			return objects[id]
		}
		link := func(owner, object *server.Object) {
			trace = append(trace, [4]int32{2, owner.ScriptIDVal, object.ScriptIDVal, int32(len(queue.entries))})
			if pending != nil {
				var accepted int32
				if queue.enqueue_516F90((*pending)[0], (*pending)[1]) {
					accepted = 1
				}
				trace = append(trace, [4]int32{4, (*pending)[0], (*pending)[1], accepted})
				pending = nil
			}
		}
		var first, second [][4]int32
		var remaining [2]int
		for step := range remaining {
			trace = nil
			queue.resolve_516FC0(lookup, link)
			remaining[step] = len(queue.entries)
			if step == 0 {
				first = trace
			} else {
				second = trace
			}
		}
		// The reference records the allocator reset. The Go queue exposes
		// the equivalent result through the entry count after resolution.
		if len(tc.First) == 0 || len(tc.Second) == 0 || tc.First[len(tc.First)-1][0] != 3 || tc.Second[len(tc.Second)-1][0] != 3 {
			t.Fatalf("case %d is missing an original allocator reset", i)
		}
		wantFirst := tc.First[:len(tc.First)-1]
		wantSecond := tc.Second[:len(tc.Second)-1]
		eventCount += len(tc.First) + len(tc.Second)
		if added != tc.Added || remaining != [2]int{} ||
			!slices.Equal(first, wantFirst) || !slices.Equal(second, wantSecond) {
			differences++
			if differences <= 4 {
				t.Logf("case %d added %d/%d remaining %v after two resolutions: events %v/%v then %v/%v",
					i, added, tc.Added, remaining, first, wantFirst, second, wantSecond)
			}
		}
	}
	t.Logf("original pending map ownership cases=%d service events=%d differences=%d", len(fixture.Cases), eventCount, differences)
	if differences != 0 {
		t.Fail()
	}
}
