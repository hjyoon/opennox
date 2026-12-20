package legacy

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenAreaObjectTransferAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00503A9C–00503ADA ran with controlled allocation, transfer and placement.
	type event struct {
		Call, Name string
		SameBounds bool
		Bounds     []int32
	}
	var cases []struct {
		Name, ObjectName       string
		Known, Result          bool
		TransferResult, Placed int32
		Bounds                 [4]int32
		Rewrite                *[4]int32
		Calls                  []event
	}
	data, err := os.ReadFile("testdata/mapgen_archive_object_transfer_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	toBounds := func(coords [4]int32) ntype.MapRegionBounds {
		return ntype.MapRegionBounds{
			Min: ntype.Point32{X: coords[0], Y: coords[1]},
			Max: ntype.Point32{X: coords[2], Y: coords[3]},
		}
	}
	callCount := 0
	for _, tc := range cases {
		callCount += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			var callback byte
			object := &server.Object{Xfer: unsafe.Pointer(&callback)}
			bounds := toBounds(tc.Bounds)
			var calls []event
			ops := mapgenLoadObjectDeps503830{
				newObject: func(name string) *server.Object {
					calls = append(calls, event{Call: "new", Name: name})
					if tc.Known {
						return object
					}
					return nil
				},
				xfer: func(obj *server.Object, region *ntype.MapRegionBounds) error {
					if obj != object {
						t.Fatal("transfer received a different object")
					}
					calls = append(calls, event{
						Call: "transfer", SameBounds: region == &bounds,
						Bounds: []int32{region.Min.X, region.Min.Y, region.Max.X, region.Max.Y},
					})
					if tc.Rewrite != nil {
						*region = toBounds(*tc.Rewrite)
					}
					if tc.TransferResult == 0 {
						return errors.New("fixture transfer rejected")
					}
					return nil
				},
				freeObject: func(obj *server.Object) {
					if obj != object {
						t.Fatal("cleanup received a different object")
					}
					calls = append(calls, event{Call: "free"})
				},
				placeObject: func(obj *server.Object, origin *ntype.Point32) int32 {
					if obj != object {
						t.Fatal("placement received a different object")
					}
					calls = append(calls, event{
						Call: "place", SameBounds: origin == &bounds.Min, Bounds: []int32{origin.X, origin.Y},
					})
					return tc.Placed
				},
			}
			result := mapgenLoadObjectWithDeps503830(tc.ObjectName, &bounds, ops)
			equal := func(a, b event) bool {
				return a.Call == b.Call && a.Name == b.Name && a.SameBounds == b.SameBounds && slices.Equal(a.Bounds, b.Bounds)
			}
			if result != tc.Result || !slices.EqualFunc(calls, tc.Calls, equal) {
				t.Errorf("result and calls = (%t, %+v), want (%t, %+v)", result, calls, tc.Result, tc.Calls)
			}
		})
	}
	if len(cases) != 6 || callCount != 16 {
		t.Fatalf("comparison coverage = %d cases, %d native calls", len(cases), callCount)
	}
}

func TestMapgenAreaObjectTransferAllowsAbsentBounds(t *testing.T) {
	var callback byte
	object := &server.Object{Xfer: unsafe.Pointer(&callback)}
	transferred, placed := false, false
	ops := mapgenLoadObjectDeps503830{
		newObject: func(string) *server.Object { return object },
		xfer: func(_ *server.Object, bounds *ntype.MapRegionBounds) error {
			transferred = true
			if bounds != nil {
				t.Errorf("transfer received %p for absent bounds", bounds)
			}
			return nil
		},
		freeObject: func(*server.Object) { t.Fatal("successful transfer unexpectedly freed the object") },
		placeObject: func(_ *server.Object, origin *ntype.Point32) int32 {
			placed = true
			if origin != nil {
				t.Errorf("placement received %p for absent bounds", origin)
			}
			return 1
		},
	}
	if !mapgenLoadObjectWithDeps503830("TemplateFixture", nil, ops) || !transferred || !placed {
		t.Fatal("absent bounds interrupted object transfer or placement")
	}
}
