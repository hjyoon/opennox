package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
)

func TestMapgenFinishPopulationAgainstGameEXE(t *testing.T) {
	// The capture ran GAME.EXE 005228B0 with the final placement services observed.
	type call struct {
		Name   string
		Values []int64
	}
	data, err := os.ReadFile("testdata/mapgen_finish_population_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Rooms []struct {
			Bounds      [4]uint32
			Flags       uint32
			Decor, Rect int
			Next        int
		}
		Rects []struct {
			Bounds          [4]uint32
			Transient, Next int
		}
		Ambient [3]uint32
		Cases   []struct {
			Name       string
			Root, Exit int
			Crystal    uint32
			Bounds     *[4]uint32
			Actions    struct {
				NextAfterDecor     *int
				RootAfterDecor     *int
				CrystalsAfterDecor *uint32
				BoundsAfterSelect  *[4]uint32
				NextAfterFill      *int
			}
			Events []call
		}
		Centers []struct {
			Bounds   [4]uint32
			Position [2]uint32
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Cases) != 13 || len(original.Centers) != 120 {
		t.Fatalf("original capture has %d population cases and %d separate positions, want 13 and 120",
			len(original.Cases), len(original.Centers))
	}

	totalCalls := 0
	for _, sample := range original.Cases {
		totalCalls += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) {
			theme := mapgenPopulateTheme{
				mapgenThemeAlgorithm: mapgenThemeAlgorithm{debug: sample.Crystal},
				ambientColor:         original.Ambient,
			}
			rooms := make([]mapgenPopulateRoom, len(original.Rooms))
			rects := make([]mapGenOccupiedRect5227B0, len(original.Rects))
			roomIndices := make(map[*mapgenPopulateRoom]int, len(rooms))
			rectIndices := make(map[*mapGenOccupiedRect5227B0]int, len(rects))
			nextRoom := make([]int, len(rooms))
			for i, source := range original.Rooms {
				bounds := source.Bounds
				if i == sample.Root && sample.Bounds != nil {
					bounds = *sample.Bounds
				}
				for side, value := range bounds {
					rooms[i].bounds[side] = legacyUint32(value)
				}
				rooms[i].flags, rooms[i].decor = source.Flags, uint32(source.Decor)
				rooms[i].occupiedRects = uint32(source.Rect + 1)
				roomIndices[&rooms[i]], nextRoom[i] = i, source.Next
			}
			rectBounds := func(words [4]uint32) mapgenRectBounds {
				return mapgenRectBounds{
					min: mapgenWorldPoint{x: math.Float32frombits(words[0]), y: math.Float32frombits(words[1])},
					max: mapgenWorldPoint{x: math.Float32frombits(words[2]), y: math.Float32frombits(words[3])},
				}
			}
			for i, source := range original.Rects {
				rects[i].bounds = rectBounds(source.Bounds)
				rects[i].transient, rects[i].next = uint32(source.Transient), uint32(source.Next+1)
				rectIndices[&rects[i]] = i
			}

			root := sample.Root
			crystalSelections := 0
			var calls []call
			add := func(name string, values ...int64) {
				calls = append(calls, call{name, values})
			}
			mapgenFinishPopulate(&theme, mapgenFinishPopulateAccess{
				setFlags: func() { add("progress", 0x9d) },
				makeExit: func(got *mapgenPopulateTheme) bool {
					if got != &theme {
						t.Fatal("exit received a different theme")
					}
					add("make-exit")
					return sample.Exit != 0
				},
				printNoExit: func(line int32) {
					add("lookup-message", int64(line))
					add("print-message", 0)
				},
				maxRoomDistance: func() { add("max-distance") },
				firstRoom: func() *mapgenPopulateRoom {
					add("first-room", int64(root))
					return &rooms[root]
				},
				nextRoom: func(room *mapgenPopulateRoom) *mapgenPopulateRoom {
					index := nextRoom[roomIndices[room]]
					if index < 0 {
						return nil
					}
					return &rooms[index]
				},
				decorate: func(got *mapgenPopulateTheme, room *mapgenPopulateRoom) {
					if got != &theme {
						t.Fatal("decor received a different theme")
					}
					index := roomIndices[room]
					add("decorate", int64(index))
					if index == 0 {
						if value := sample.Actions.NextAfterDecor; value != nil {
							nextRoom[index] = *value
						}
						if value := sample.Actions.RootAfterDecor; value != nil {
							root = *value
						}
						if value := sample.Actions.CrystalsAfterDecor; value != nil {
							theme.debug = *value
						}
					}
				},
				resolveRect: func(token uint32) *mapGenOccupiedRect5227B0 { return &rects[token-1] },
				selectCrystal: func(blue bool) {
					var color int64
					if blue {
						color = 1
					}
					add("select-crystal", color)
					crystalSelections++
					if value := sample.Actions.BoundsAfterSelect; crystalSelections == 1 && value != nil {
						rects[0].bounds = rectBounds(*value)
					}
				},
				fillCrystal: func(rect *mapGenOccupiedRect5227B0, cols, rows int32) {
					index := rectIndices[rect]
					add("fill-crystals", int64(index), int64(cols), int64(rows),
						int64(math.Float32bits(rect.bounds.min.x)), int64(math.Float32bits(rect.bounds.min.y)))
					if value := sample.Actions.NextAfterFill; index == 0 && value != nil {
						rect.next = uint32(*value + 1)
					}
				},
				playerStart: func(at mapgenWorldPoint) {
					add("select-start")
					add("spawn-start", int64(math.Float32bits(at.x)), int64(math.Float32bits(at.y)))
				},
				setAmbientColor: func(color *[3]uint32) {
					if color != &theme.ambientColor {
						t.Fatal("ambient received a different color address")
					}
					add("set-ambient", int64(color[0]), int64(color[1]), int64(color[2]))
				},
				cleanup: func() { add("cleanup") },
			})
			if len(calls) != len(sample.Events) {
				t.Errorf("got %d calls, want %d", len(calls), len(sample.Events))
			}
			for i := 0; i < min(len(calls), len(sample.Events)); i++ {
				got, want := calls[i], sample.Events[i]
				if got.Name != want.Name || !slices.Equal(got.Values, want.Values) {
					t.Errorf("call %d = %v, want %v", i, got, want)
				}
			}
		})
	}
	if totalCalls != 206 {
		t.Errorf("original capture has %d population calls, want 206", totalCalls)
	}
	for i, center := range original.Centers {
		x := mapgenPlayerStartCoordinate_5229ED(legacyUint32(center.Bounds[0]), legacyUint32(center.Bounds[2]))
		y := mapgenPlayerStartCoordinate_5229ED(legacyUint32(center.Bounds[1]), legacyUint32(center.Bounds[3]))
		if position := [2]uint32{math.Float32bits(x), math.Float32bits(y)}; position != center.Position {
			t.Errorf("finite position %d = %08x, want %08x", i, position, center.Position)
		}
	}
}
