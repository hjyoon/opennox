package legacy

import (
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE runs the ObjectData reader and its drawable loaders. The fixture
// supplies the stream, object registry, and services that own the drawables.
func TestOriginalClientMapObjectDispatch(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_CLIENT_MAP_DISPATCH")
	if path == "" {
		path = "testdata/client_map_dispatch_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Types []struct {
			Code, Index     uint16
			Class, SubClass uint32
			Name            string
		}
		Cases []struct {
			Read, Host, Common bool
			Input, Output      string
			Consumed           int
			Result             int32
			Count              uint32
			Trace              [][4]uint32
			Cache              [5]uint32
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Cases) < 10 {
		t.Fatalf("invalid original client map dispatch trace %s: %v", path, err)
	}

	indexByCode := make(map[uint16]uint16, len(fixture.Types))
	indexByName := make(map[string]uint16, len(fixture.Types))
	types := make(map[uint16]*client.ObjectType, len(fixture.Types))
	for _, typ := range fixture.Types {
		indexByCode[typ.Code] = typ.Index
		indexByName[typ.Name] = typ.Index
		types[typ.Index] = &client.ObjectType{ObjClass: object.Class(typ.Class), ObjSubClass: object.SubClass(typ.SubClass)}
	}
	cacheOffsets := [...]uintptr{
		mapFlagMarkerTypeIndex_7141F0, mapColorLightTypeIndex_7141F4, mapColorLightMovableTypeIndex_7141F8,
		mapTeamBaseTypeIndex_7141FC, mapPressurePlateTypeIndex_714200,
	}
	var cache [len(cacheOffsets)]*uint32
	for i, offset := range cacheOffsets {
		slot := memmap.PtrUint32(0x5D4594, offset)
		previous := *slot
		cache[i] = slot
		t.Cleanup(func() { *slot = previous })
	}
	setHost := func(host bool) {
		if host {
			noxflags.SetGame(noxflags.GameHost)
		} else {
			noxflags.UnsetGame(noxflags.GameHost)
		}
	}
	initialHost := noxflags.HasGame(noxflags.GameHost)
	t.Cleanup(func() { setHost(initialHost) })

	var differences, eventCount int
	for i, tc := range fixture.Cases {
		for _, slot := range cache {
			*slot = 0
		}
		setHost(tc.Host)
		input, err := hex.DecodeString(tc.Input)
		if err != nil {
			t.Fatalf("case %d has invalid stream data: %v", i, err)
		}
		consumed := 0
		var output []byte
		var trace [][4]uint32
		services := clientMapObjectServices{
			transferBytes: func(dst []byte) {
				trace = append(trace, [4]uint32{1, uint32(len(dst))})
				if tc.Read || tc.Common && len(trace) > 1 {
					consumed += copy(dst, input[consumed:])
				} else {
					output = append(output, dst...)
				}
			},
			readAligned: func(dst []byte) {
				trace = append(trace, [4]uint32{2, uint32(len(dst))})
				consumed += copy(dst, input[consumed:])
			},
			readOnly: func() bool {
				var mode uint32
				if tc.Read {
					mode = 1
				}
				trace = append(trace, [4]uint32{3, mode})
				return tc.Read
			},
			skipBytes: func(size int32) {
				trace = append(trace, [4]uint32{4, uint32(size)})
				consumed += int(size)
				if consumed < 0 || consumed > len(input) {
					t.Fatalf("case %d skipped outside the fixture", i)
				}
			},
			typeIndexForCode: func(code uint16) uint16 {
				idx := indexByCode[code]
				trace = append(trace, [4]uint32{5, uint32(code), uint32(idx)})
				return idx
			},
			typeByIndex: func(idx uint16) *client.ObjectType {
				trace = append(trace, [4]uint32{6, uint32(idx)})
				return types[idx]
			},
			typeIndexByName: func(name string) uint32 {
				idx := uint32(indexByName[name])
				trace = append(trace, [4]uint32{7, idx})
				return idx
			},
			loadDrawable: func(idx int32, position image.Point) *client.Drawable {
				trace = append(trace, [4]uint32{8, uint32(idx), uint32(position.X), uint32(position.Y)})
				return &client.Drawable{TypeIDVal: uint32(idx), ObjClass: types[uint16(idx)].ObjClass, WorldPosition: position}
			},
			findModifier: func(name string) unsafe.Pointer {
				var first uint32
				if name != "" {
					first = uint32(name[0])
				}
				trace = append(trace, [4]uint32{9, uint32(len(name)), first})
				return nil
			},
			markOnMinimap: func(d *client.Drawable) {
				trace = append(trace, [4]uint32{10, d.TypeIDVal, 1})
			},
			truncatePosition: func(position float32) int32 {
				trace = append(trace, [4]uint32{11, math.Float32bits(position)})
				return server.X87TruncateSignedDWORD419A70(position)
			},
			linkTeam: func(d *client.Drawable) {
				trace = append(trace, [4]uint32{12, uint32(d.TeamVal.ID), d.TypeIDVal, d.NetCode32})
			},
		}
		var result int32
		var count uint32
		if tc.Common {
			count = 2
			stream := clientMapObjectStream{services, &count}
			if readMapDrawable_4AC020(0x307, 41, stream) != nil {
				result = 1
			}
		} else {
			result = readClientMapObjectData_4AC610(services)
		}
		var finalCache [len(cache)]uint32
		for index, slot := range cache {
			finalCache[index] = *slot
		}
		eventCount += len(trace)
		if result != tc.Result || count != tc.Count || consumed != tc.Consumed || finalCache != tc.Cache ||
			hex.EncodeToString(output) != tc.Output || !slices.Equal(trace, tc.Trace) {
			differences++
			if differences <= 8 {
				t.Logf("case %d: result %d/%d count %d/%d consumed %d/%d output %x/%s cache %v/%v events %d/%d",
					i, result, tc.Result, count, tc.Count, consumed, tc.Consumed, output, tc.Output, finalCache, tc.Cache,
					len(trace), len(tc.Trace))
				for index := 0; index < min(len(trace), len(tc.Trace)); index++ {
					if trace[index] != tc.Trace[index] {
						t.Logf("first different service event %d: %v versus %v", index, trace[index], tc.Trace[index])
						break
					}
				}
			}
		}
	}
	t.Logf("original client map dispatch cases=%d service events=%d differences=%d", len(fixture.Cases), eventCount, differences)
	if differences != 0 {
		t.Fail()
	}
}
