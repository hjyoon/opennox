package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

// Captured by running the original trigger, door, and obelisk transfers at
// 004F4E50, 004F4CB0, and 004F6F60 in the game's startup x87 mode. The reference
// supplies the common record and map services, and runs the original box calc.
func TestOriginalServerMapTransferPrecision(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_SERVER_MAP_TRANSFER_PRECISION")
	if path == "" {
		path = "testdata/server_map_transfer_precision_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Directions [64]int32
		Cases      []struct {
			Kind     string
			Version  uint16
			Input    [4]int64
			Expected []int64
			Scratch  []uint32
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Cases) < 13 {
		t.Fatalf("invalid original server map transfer trace %s: %v", path, err)
	}
	directions := make(map[int32]doorXferDirection4F4CB0, len(fixture.Directions)/2)
	for i := range len(fixture.Directions) / 2 {
		directions[int32(i)] = doorXferDirection4F4CB0{x: fixture.Directions[2*i], y: fixture.Directions[2*i+1]}
	}
	cases, differences := make(map[string]int), make(map[string]int)
	for i, tc := range fixture.Cases {
		cases[tc.Kind]++
		var got []int64
		var scratch []uint32
		var result int32
		switch tc.Kind {
		case "trigger":
			w := newTriggerXferTestWorld4F4E50()
			w.version = tc.Version
			w.widthResult, w.heightResult = int32(tc.Input[0]), int32(tc.Input[1])
			o := &triggerXferTestObject4F4E50{update: &triggerXferTestUpdate4F4E50{}}
			deps := w.deps()
			var box server.ShapeBox
			deps.calcBox = func(o *triggerXferTestObject4F4E50) {
				box.Width, box.Height = o.width, o.height
				box.Calc()
			}
			deps.rwLegacyScratch3 = func(value uint32) uint32 {
				scratch = append(scratch, value)
				// The reference input after the two dimensions is zero-filled.
				return value & 0xFF000000
			}
			result = triggerXfer4F4E50(o, deps)
			for _, value := range []float32{box.Width, box.Height, box.NorthX, box.NorthY,
				box.WestX, box.WestY, box.EastX, box.EastY, box.SouthX, box.SouthY} {
				got = append(got, int64(math.Float32bits(value)))
			}
		case "door":
			w := newDoorXferTestWorld4F4CB0()
			w.version = tc.Version
			w.directionResult, w.targetResult = int32(tc.Input[2]), int32(tc.Input[3])
			w.directions = directions
			o := &doorXferTestObject4F4CB0{
				update: &doorXferTestUpdate4F4CB0{},
				posX:   math.Float32frombits(uint32(tc.Input[0])),
				posY:   math.Float32frombits(uint32(tc.Input[1])),
			}
			result = doorXfer4F4CB0(o, w.deps())
			if len(w.attachCalls) == 1 && w.attachCalls[0].tileX == o.update.tileX && w.attachCalls[0].tileY == o.update.tileY {
				got = []int64{int64(o.update.tileX), int64(o.update.tileY)}
			}
		case "obelisk":
			mana := int32(tc.Input[0])
			w := newObeliskXferTestWorld4F6F60()
			w.version = tc.Version
			w.modes = []int32{1}
			w.manaRead = &mana
			o := &obeliskXferTestObject4F6F60{data: &obeliskXferTestData4F6F60{}}
			result = obeliskXfer4F6F60(o, w.deps())
			for _, sync := range w.syncCalls {
				got = append(got, int64(sync.bits))
			}
		default:
			t.Fatalf("case %d has invalid transfer kind %q", i, tc.Kind)
		}
		if result != 1 || !slices.Equal(got, tc.Expected) || !slices.Equal(scratch, tc.Scratch) {
			differences[tc.Kind]++
			if differences[tc.Kind] <= 3 {
				t.Logf("case %d %s version %d input %v result %d: got %v/%x, original %v/%x",
					i, tc.Kind, tc.Version, tc.Input, result, got, scratch, tc.Expected, tc.Scratch)
			}
		}
	}
	t.Logf("original transfer cases=%v differences=%v", cases, differences)
	if len(differences) != 0 {
		t.Fail()
	}
}
