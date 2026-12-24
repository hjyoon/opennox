//go:build cgo

package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPrefabTestObject5262F0 struct {
	position mapgenWorldPoint
	extent   uint32
}

func mapgenPrefabTestDeps5262F0(fixture []mapgenPrefabTestObject5262F0, trace *[]string) mapgenPrefabAnalyzeDeps5262F0 {
	units := make([]server.Object, len(fixture))
	for index, sample := range fixture {
		units[index].Extent = sample.extent
		units[index].WorldPosition = types.Pointf{X: sample.position.x, Y: sample.position.y}
		if index+1 < len(units) {
			units[index].ObjNext = &units[index+1]
		}
	}
	markerIDs := [mapgenPrefabDirections5262F0]uint32{101, 202, 303, 404}
	return mapgenPrefabAnalyzeDeps5262F0{
		lookup: func(*byte) int32 {
			*trace = append(*trace, "lookup")
			return 7
		},
		load: func(int32) int32 {
			*trace = append(*trace, "load")
			return 1
		},
		width: func(int32) float64 {
			*trace = append(*trace, "width")
			return 64.5
		},
		height: func(int32) float64 {
			*trace = append(*trace, "height")
			return 96.25
		},
		firstObject: func() *server.Object {
			*trace = append(*trace, "first")
			if len(units) == 0 {
				return nil
			}
			return &units[0]
		},
		nextObject: func(unit *server.Object) *server.Object {
			*trace = append(*trace, "next")
			return unit.ObjNext
		},
		position: func(unit *server.Object, out *mapgenWorldPoint) bool {
			*trace = append(*trace, "position")
			*out = mapgenWorldPoint{x: unit.WorldPosition.X, y: unit.WorldPosition.Y}
			return true
		},
		round: func(point mapgenWorldPoint) mapgenPrefabIntPoint5262F0 {
			*trace = append(*trace, "round")
			return mapgenPrefabIntPoint5262F0{x: int32(point.x), y: int32(point.y)}
		},
		markerID: [mapgenPrefabDirections5262F0]func() uint32{
			func() uint32 { *trace = append(*trace, "north-id"); return markerIDs[0] },
			func() uint32 { *trace = append(*trace, "south-id"); return markerIDs[1] },
			func() uint32 { *trace = append(*trace, "east-id"); return markerIDs[2] },
			func() uint32 { *trace = append(*trace, "west-id"); return markerIDs[3] },
		},
	}
}

func TestMapgenAnalyzePrefab5262F0VerticalAggregation(t *testing.T) {
	prefab := mapgenThemePrefabRecord{}
	trace := []string{}
	objects := []mapgenPrefabTestObject5262F0{
		{position: mapgenWorldPoint{x: 11.75, y: 21.5}, extent: 0xCAFE0065},
		{position: mapgenWorldPoint{x: 7.25, y: 31.5}, extent: 101},
		{position: mapgenWorldPoint{x: 51.5, y: 61.5}, extent: 202},
		{position: mapgenWorldPoint{x: 99.5, y: 101.5}, extent: 999},
	}
	if !mapgenAnalyzePrefabWithDeps5262F0(&mapgenThemeAlgorithm{midHallWidth: 1, hallWidthVariance: 3}, &prefab, mapgenPrefabTestDeps5262F0(objects, &trace)) {
		t.Fatal("vertical north/south prefab should be accepted")
	}
	if prefab.areaIndex != 7 || prefab.width != 64.5 || prefab.height != 96.25 {
		t.Fatalf("metadata mismatch: %+v", prefab)
	}
	if got, want := prefab.markers[mapgenPrefabNorth5262F0], (mapgenPrefabExit5262F0{mapgenPrefabIntPoint5262F0{6, 30}, 2, 1}); got != want {
		t.Fatalf("north aggregation = %+v, want %+v", got, want)
	}
	if got, want := prefab.markers[mapgenPrefabSouth5262F0], (mapgenPrefabExit5262F0{mapgenPrefabIntPoint5262F0{50, 60}, 1, 1}); got != want {
		t.Fatalf("south aggregation = %+v, want %+v", got, want)
	}
	if prefab.maxMarkerCount != 2 {
		t.Fatalf("maximum marker count = %d, want 2", prefab.maxMarkerCount)
	}
	if want := []string{"lookup", "load", "width", "height", "first"}; len(trace) < len(want) || !reflect.DeepEqual(trace[:len(want)], want) {
		t.Fatalf("unexpected leading call order: %v", trace)
	}
	if rounded := countStrings5262F0(trace, "round"); rounded != len(objects) {
		t.Fatalf("round calls = %d, want %d including unknown markers", rounded, len(objects))
	}
	firstPosition := indexString5262F0(trace, "position")
	if firstPosition < 0 {
		t.Fatalf("missing first object: %v", trace)
	}
	firstNext := indexString5262F0(trace[firstPosition:], "next")
	if firstNext < 0 {
		t.Fatalf("missing first-object trace boundary: %v", trace)
	}
	firstObjectTrace := trace[firstPosition : firstPosition+firstNext+1]
	if want := []string{"position", "round", "north-id", "next"}; !reflect.DeepEqual(firstObjectTrace, want) {
		t.Fatalf("north match trace = %v, want %v", firstObjectTrace, want)
	}
}

func TestMapgenAnalyzePrefab5262F0HorizontalAndMixedAxes(t *testing.T) {
	tests := []struct {
		name    string
		objects []mapgenPrefabTestObject5262F0
		want    bool
	}{
		{
			name: "east and west",
			objects: []mapgenPrefabTestObject5262F0{
				{position: mapgenWorldPoint{x: 15, y: 25}, extent: 303},
				{position: mapgenWorldPoint{x: 35, y: 20}, extent: 303},
				{position: mapgenWorldPoint{x: 45, y: 55}, extent: 404},
			},
			want: true,
		},
		{
			name: "mixed vertical and horizontal",
			objects: []mapgenPrefabTestObject5262F0{
				{position: mapgenWorldPoint{x: 15, y: 25}, extent: 101},
				{position: mapgenWorldPoint{x: 35, y: 20}, extent: 303},
			},
			want: false,
		},
		{
			name: "three populated directions",
			objects: []mapgenPrefabTestObject5262F0{
				{position: mapgenWorldPoint{x: 15, y: 25}, extent: 101},
				{position: mapgenWorldPoint{x: 35, y: 20}, extent: 202},
				{position: mapgenWorldPoint{x: 45, y: 55}, extent: 404},
			},
			want: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			prefab := mapgenThemePrefabRecord{}
			trace := []string{}
			got := mapgenAnalyzePrefabWithDeps5262F0(&mapgenThemeAlgorithm{midHallWidth: 1, hallWidthVariance: 3}, &prefab, mapgenPrefabTestDeps5262F0(test.objects, &trace))
			if got != test.want {
				t.Fatalf("result = %v, want %v; state=%+v", got, test.want, prefab)
			}
			if test.name == "east and west" {
				if got, want := prefab.markers[mapgenPrefabEast5262F0], (mapgenPrefabExit5262F0{mapgenPrefabIntPoint5262F0{34, 19}, 2, 1}); got != want {
					t.Fatalf("east aggregation = %+v, want %+v", got, want)
				}
			}
		})
	}
}

func TestMapgenAnalyzePrefab5262F0FailureAndSignedArithmetic(t *testing.T) {
	t.Run("dimension calls reload stored index", func(t *testing.T) {
		var theme mapgenThemeAlgorithm
		prefab := mapgenThemePrefabRecord{}
		trace := []string{}
		deps := mapgenPrefabTestDeps5262F0(nil, &trace)
		var widthIndex int32
		var heightIndex int32
		deps.load = func(index int32) int32 {
			if index != 7 || prefab.areaIndex != 7 {
				t.Fatalf("loader input index=%d stored index=%d, want 7/7", index, prefab.areaIndex)
			}
			prefab.areaIndex = 8
			return 1
		}
		deps.width = func(index int32) float64 {
			widthIndex = index
			prefab.areaIndex = 9
			return 64.5
		}
		deps.height = func(index int32) float64 {
			heightIndex = index
			if prefab.width != 64.5 {
				t.Errorf("width at height lookup=%v, want 64.5", prefab.width)
			}
			return 96.25
		}
		if !mapgenAnalyzePrefabWithDeps5262F0(&theme, &prefab, deps) {
			t.Fatal("empty prefab with sufficient capacity should pass")
		}
		if widthIndex != 8 || heightIndex != 9 {
			t.Fatalf("dimension indices = %d/%d, want 8/9", widthIndex, heightIndex)
		}
	})

	t.Run("lookup failure stores only index", func(t *testing.T) {
		var theme mapgenThemeAlgorithm
		prefab := mapgenThemePrefabRecord{areaIndex: 99, width: 12, height: 13, maxMarkerCount: 14}
		trace := []string{}
		deps := mapgenPrefabTestDeps5262F0(nil, &trace)
		deps.lookup = func(*byte) int32 { trace = append(trace, "lookup"); return -1 }
		if mapgenAnalyzePrefabWithDeps5262F0(&theme, &prefab, deps) {
			t.Fatal("missing AreaMap record should fail")
		}
		if prefab.areaIndex != -1 || prefab.width != 12 || prefab.height != 13 || prefab.maxMarkerCount != 14 {
			t.Fatalf("unexpected partial state: %+v", prefab)
		}
		if want := []string{"lookup"}; !reflect.DeepEqual(trace, want) {
			t.Fatalf("trace = %v, want %v", trace, want)
		}
	})

	t.Run("existing maximum is not cleared", func(t *testing.T) {
		prefab := mapgenThemePrefabRecord{maxMarkerCount: 7}
		trace := []string{}
		deps := mapgenPrefabTestDeps5262F0([]mapgenPrefabTestObject5262F0{{extent: 101}}, &trace)
		theme := mapgenThemeAlgorithm{midHallWidth: 3, hallWidthVariance: 3}
		if mapgenAnalyzePrefabWithDeps5262F0(&theme, &prefab, deps) {
			t.Fatal("preserved maximum 7 must exceed capacity 6")
		}
		if prefab.maxMarkerCount != 7 {
			t.Fatalf("maximum = %d, want preserved 7", prefab.maxMarkerCount)
		}
	})

	t.Run("signed capacity overflow", func(t *testing.T) {
		prefab := mapgenThemePrefabRecord{}
		trace := []string{}
		deps := mapgenPrefabTestDeps5262F0([]mapgenPrefabTestObject5262F0{{extent: 101}}, &trace)
		theme := mapgenThemeAlgorithm{midHallWidth: math.MaxInt32, hallWidthVariance: 1}
		if mapgenAnalyzePrefabWithDeps5262F0(&theme, &prefab, deps) {
			t.Fatal("count 1 must be greater than wrapped signed capacity MinInt32")
		}
	})

	t.Run("signed count overflow does not raise maximum", func(t *testing.T) {
		prefab := mapgenThemePrefabRecord{}
		prefab.markers[mapgenPrefabNorth5262F0] = mapgenPrefabExit5262F0{
			mapgenPrefabIntPoint5262F0: mapgenPrefabIntPoint5262F0{x: 1, y: 2},
			count:                      math.MaxInt32, present: 1,
		}
		trace := []string{}
		deps := mapgenPrefabTestDeps5262F0([]mapgenPrefabTestObject5262F0{{extent: 101}}, &trace)
		var theme mapgenThemeAlgorithm
		if !mapgenAnalyzePrefabWithDeps5262F0(&theme, &prefab, deps) {
			t.Fatal("wrapped negative count with maximum 0 should pass signed comparison")
		}
		if prefab.markers[mapgenPrefabNorth5262F0].count != math.MinInt32 || prefab.maxMarkerCount != 0 {
			t.Fatalf("signed wrap state = %+v, max=%d", prefab.markers[0], prefab.maxMarkerCount)
		}
	})
}

func TestMapgenAnalyzePrefabEntry5262F0NativePointers(t *testing.T) {
	old := mapgenPrefabAnalyzeEntry5262F0
	t.Cleanup(func() { mapgenPrefabAnalyzeEntry5262F0 = old })

	var themeAddress uintptr
	var prefabAddress uintptr
	var calls int
	mapgenPrefabAnalyzeEntry5262F0 = func(theme *mapgenThemeAlgorithm, prefab *mapgenThemePrefabRecord, world *server.Server) bool {
		if world != nil {
			t.Error("native entry selected Go-owned staging")
		}
		calls++
		themeAddress = uintptr(unsafe.Pointer(theme))
		prefabAddress = uintptr(unsafe.Pointer(prefab))
		if theme.midHallWidth != math.MaxInt32 || theme.hallWidthVariance != -3 || prefab.areaIndex != 123 {
			t.Errorf("native theme width=%d variance=%d prefab index=%d, want %d, -3, 123",
				theme.midHallWidth, theme.hallWidthVariance, prefab.areaIndex, math.MaxInt32)
		}
		prefab.areaIndex = -1
		return true
	}
	result := mapgenPrefabEntryFixture5262F0()
	if !result.result || result.nullThemeResult || result.nullPrefabResult {
		t.Fatalf("wrapper results = %+v", result)
	}
	if calls != 1 {
		t.Fatalf("native entry calls = %d, want 1", calls)
	}
	if result.areaIndex != -1 {
		t.Fatalf("native area index=%d after update, want -1", result.areaIndex)
	}
	if themeAddress != result.themeAddress || prefabAddress != result.prefabAddress {
		t.Fatalf("pointer round trip = %#x/%#x, want %#x/%#x", themeAddress, prefabAddress, result.themeAddress, result.prefabAddress)
	}
	if unsafe.Sizeof(uintptr(0)) > 4 && (themeAddress <= math.MaxUint32 || prefabAddress <= math.MaxUint32) {
		t.Fatalf("fixture addresses must exercise >4GiB pointers: %#x/%#x", themeAddress, prefabAddress)
	}
}

func countStrings5262F0(values []string, want string) int {
	count := 0
	for _, value := range values {
		if value == want {
			count++
		}
	}
	return count
}

func indexString5262F0(values []string, want string) int {
	for index, value := range values {
		if value == want {
			return index
		}
	}
	return -1
}
