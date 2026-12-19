package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// Both GAME.EXE map object readers execute their own ID blocks in this
// reference. The captures expose the byte stream and allocation results.
func TestOriginalServerMapObjectIDTransfer(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_SERVER_MAP_OBJECT_ID")
	if path == "" {
		path = "testdata/server_map_object_id_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Modern, Fail, Replace bool
		Mode                  int32
		Initial               *string
		Length                int
		Data, Output, Final   string
		Trace                 [][3]int
		Result, Slot          int
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 18 {
		t.Fatalf("invalid original server map ID trace %s: %v", path, err)
	}
	var differences, eventCount int
	for i, tc := range cases {
		var slots [4][272]byte
		var pointer, initialLength int
		if tc.Initial != nil {
			pointer = 1
			initialLength = copy(slots[pointer][:], *tc.Initial)
		}
		for n := range slots[3][:len(slots[3])-1] {
			slots[3][n] = 'X'
		}
		input, err := hex.DecodeString(tc.Data)
		if err != nil {
			t.Fatalf("case %d has invalid stream data: %v", i, err)
		}
		var trace [][3]int
		var output []byte
		var bodyLength int
		deps := mapObjectIDTransferDeps[*int, int]{
			readMode: func() int32 {
				trace = append(trace, [3]int{2, int(tc.Mode), 0})
				return tc.Mode
			},
			loadIDPointer: func(object *int) int { return *object },
			stringLength: func(slot int) uintptr {
				return uintptr(bytes.IndexByte(slots[slot][:], 0))
			},
			transferByte: func(value uint8) uint8 {
				trace = append(trace, [3]int{1, int(value), 0})
				if tc.Mode == 0 {
					output = append(output, value)
				} else if tc.Length >= 0 {
					value = uint8(tc.Length)
				}
				return value
			},
			allocateID: func(length uint16) int {
				slot := 2
				if tc.Fail {
					slot = 0
				}
				trace = append(trace, [3]int{3, int(length), slot})
				return slot
			},
			storeIDPointer: func(object *int, slot int) { *object = slot },
			transferIDBytes: func(slot int, length uint8) {
				bodyLength = int(length)
				trace = append(trace, [3]int{4, bodyLength, slot})
				if tc.Mode == 0 {
					output = append(output, slots[slot][:length]...)
				} else {
					copy(slots[slot][:length], input)
				}
				if tc.Replace {
					pointer = 3
				}
			},
			terminateID: func(slot int, length uint8) { slots[slot][length] = 0 },
		}
		result := 0
		if transferMapObjectID_4F4713(&pointer, deps) {
			result = 1
		}
		var final string
		if pointer != 0 {
			size := min(max(initialLength, bodyLength, 8)+2, len(slots[pointer]))
			final = hex.EncodeToString(slots[pointer][:size])
		}
		eventCount += len(trace)
		if result != tc.Result || pointer != tc.Slot || final != tc.Final ||
			hex.EncodeToString(output) != tc.Output || !slices.Equal(trace, tc.Trace) {
			differences++
			if differences <= 8 {
				t.Logf("case %d modern=%t mode=%d: result %d/%d slot %d/%d events %v/%v output %x/%s",
					i, tc.Modern, tc.Mode, result, tc.Result, pointer, tc.Slot, trace, tc.Trace, output, tc.Output)
			}
		}
	}
	t.Logf("original server map ID cases=%d transfer and allocation events=%d differences=%d", len(cases), eventCount, differences)
	if differences != 0 {
		t.Fail()
	}
}
