package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type originalMapObjectXferCase struct {
	Kind, Name, Input, Output, MapName string
	Write                              bool
	Links                              uint8
	Initial, Expected                  []uint32
	Result                             int32
	Consumed                           int64
	Light, Drawable, Source            string
	InitialText, Text                  string
	Flags                              noxflags.GameFlag
	Lookups                            []string
	Slots                              [4]string
	Applied                            []string
	AppliedTail, SavedFrame            *uint32
	InventoryCall                      []uint32
	InventoryResult                    int32
}

const (
	mapObjectXferStateFrame = 0x482791ab
	mapObjectXferGameFrame  = 0x01020304
)

// The fixture records GAME.EXE 004F4B90, 004F51D0, 004F5300, 004F53D0,
// 004F54A0 and 004F5730 executing their shared record reader/writer as well
// as the object-specific fields. Partial reads only trim fixed-width fields.
func TestOriginalMapTravelTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_TRAVEL_XFER", "testdata/map_travel_xfer_original.json", 62)
}

// GAME.EXE runs the full object record through the inventory call. The fixture
// supplies that call's result and observes the version, count and final frame.
func TestOriginalMapTravelInventory(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_TRAVEL_INVENTORY", "testdata/map_travel_inventory_original.json", 42)
}

// GAME.EXE 004F5890 uses the same base record, then writes the low bytes
// of the direction and count and encodes the spell identifiers by name.
func TestOriginalMapGlyphTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_GLYPH_XFER", "testdata/map_glyph_xfer_original.json", 27)
}

// GAME.EXE 004F570C and 004F7544 each transfer one four-byte flag record.
func TestOriginalMapFlagTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_FLAG_XFER", "testdata/map_flag_xfer_original.json", 28)
}

// GAME.EXE 004F5AA0 executes the shared map record and the legacy light clamp.
func TestOriginalInvisibleLightMapTransfer(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_INVISIBLE_LIGHT_MAP", "testdata/map_invisible_light_original.json", 27)
}

// GAME.EXE 004F4AB0 and 004F4B90 share the base record and use different v1
// string transfers. The fixture supplies ordinary records for both versions.
func TestOriginalMapTextTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_TEXT_XFER", "testdata/map_text_xfer_original.json", 29)
}

func testOriginalMapObjectTransfers(t *testing.T, fixtureEnv, fixturePath string, minCases int) {
	t.Helper()
	if override := os.Getenv(fixtureEnv); override != "" {
		fixturePath = override
	}
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalMapObjectXferCase
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) < minCases {
		t.Fatalf("invalid map object transfer trace %s: %v", fixturePath, err)
	}

	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	if !srv.Objs.Init(1) {
		t.Fatal("allocate map object slot")
	}
	path := filepath.Join(t.TempDir(), "object-record.bin")
	for _, tc := range cases {
		t.Run(tc.Kind+"/"+tc.Name, func(t *testing.T) {
			obj := srv.Objs.NewObject(&server.ObjectType{})
			if obj == nil {
				t.Fatal("create map object")
			}
			// Keep the ID used by the admission check separate from the ID
			// allocated by the reader on an extended-record round trip.
			id, freeID := alloc.CStringHigh("travel")
			defer freeID()
			defer srv.Objs.FreeObject(obj)
			obj.IDPtr = unsafe.Pointer(id)
			obj.Extent, obj.ScriptIDVal = 0x11223344, 73
			obj.ObjClass = object.ClassPlayer | object.ClassMissile
			obj.WorldPosition.X, obj.WorldPosition.Y = 123.25, -456.5
			obj.ScriptPickup = server.ScriptCallback{Flags: 0xa1b2c3d4, Func: -1}
			obj.StateFrame = mapObjectXferStateFrame

			mode := cryptfile.WriteOnly
			if !tc.Write {
				mode = cryptfile.ReadOnly
				input, err := hex.DecodeString(tc.Input)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, input, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cf, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			setObjectMapRuntimeGlobals4F4530(t, cf, mapObjectXferGameFrame)

			result, fields, name := runMapObjectXferCase(t, cf, obj, tc)
			wantFrame := uint32(mapObjectXferStateFrame)
			if tc.SavedFrame != nil {
				wantFrame = *tc.SavedFrame
			}
			if result != tc.Result || obj.StateFrame != wantFrame {
				t.Errorf("result/frame = %d/%08x, want %d/%08x",
					result, obj.StateFrame, tc.Result, wantFrame)
			}
			if !slices.Equal(fields, tc.Expected) || name != tc.MapName {
				t.Errorf("fields/name = %08x/%q, want %08x/%q", fields, name, tc.Expected, tc.MapName)
			}
			if !tc.Write {
				used, err := cf.File.Seek(0, io.SeekCurrent)
				if err != nil || used != tc.Consumed {
					t.Errorf("consumed %d bytes (%v), want %d", used, err, tc.Consumed)
				}
				return
			}
			if err := cf.Close(); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if hex.EncodeToString(got) != tc.Output {
				t.Errorf("written record = %x, want %s", got, tc.Output)
			}
		})
	}
	t.Logf("compared %d map object transfer records", len(cases))
}

func runMapObjectXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase) (int32, []uint32, string) {
	t.Helper()
	v := tc.Initial
	transferInventory := originalMapInventoryRecorder(t, obj, tc)
	switch tc.Kind {
	case "transporter":
		data := &server.TransporterUpdateData{TargetExtent: v[0]}
		obj.UpdateData = unsafe.Pointer(data)
		if tc.Links != 0 {
			obj.SetTransporterTarget(&server.Object{Extent: 0xa8b8c8d8})
		}
		deps := transporterXferRuntimeDeps4F5300()
		deps.transferInventory = transferInventory
		result := transporterXferNative4F5300(cf, obj, deps)
		return result, []uint32{data.TargetExtent}, ""
	case "elevator":
		data := &server.ElevatorUpdateData{ShaftExtent: v[0], PlatformHeight: v[1], MovementState: byte(v[2])}
		obj.UpdateData = unsafe.Pointer(data)
		deps := elevatorXferRuntimeDeps4F53D0()
		deps.transferInventory = transferInventory
		result := elevatorXferNative4F53D0(cf, obj, deps)
		return result, []uint32{data.ShaftExtent, data.PlatformHeight, uint32(data.MovementState)}, ""
	case "shaft":
		data := &server.ElevatorShaftUpdateData{ElevatorExtent: v[0]}
		obj.UpdateData = unsafe.Pointer(data)
		deps := elevatorShaftXferRuntimeDeps4F54A0()
		deps.transferInventory = transferInventory
		result := elevatorShaftXferNative4F54A0(cf, obj, deps)
		return result, []uint32{data.ElevatorExtent}, ""
	case "mover":
		data := &server.MoverUpdateData{
			SpeedUnitsBits: math.Float32frombits(v[0]), StartWaypointIndex: int32(v[1]),
			TargetExtent: v[2], MovementState: byte(v[3]), DestinationWaypointIndex: v[4], PreviousWaypointIndex: v[5],
		}
		obj.UpdateData = unsafe.Pointer(data)
		obj.BaseMovementSpeed, obj.MovementSpeed = math.Float32frombits(v[6]), math.Float32frombits(v[7])
		if tc.Links&1 != 0 {
			obj.SetMoverWaypointFor(data, 3, &server.Waypoint{Index: 0x00112233})
		}
		if tc.Links&2 != 0 {
			obj.SetMoverWaypointFor(data, 5, &server.Waypoint{Index: 0x00445566})
		}
		deps := moverXferRuntimeDeps4F5730()
		deps.transferInventory = transferInventory
		result := moverXferNative4F5730(cf, obj, deps)
		return result, []uint32{
			math.Float32bits(data.SpeedUnitsBits), uint32(data.StartWaypointIndex), data.TargetExtent, uint32(data.MovementState),
			data.DestinationWaypointIndex, data.PreviousWaypointIndex,
			math.Float32bits(obj.BaseMovementSpeed), math.Float32bits(obj.MovementSpeed),
		}, ""
	case "hole":
		data := &server.HoleCollideData{
			Script:       server.ScriptCallback{Flags: v[0], Func: int32(v[1])},
			DestinationX: int32(v[2]), DestinationY: int32(v[3]),
			DestinationExtent: v[4], DestinationNetCode: uint16(v[5]), Activated: v[6],
		}
		obj.CollideData = unsafe.Pointer(data)
		deps := holeXferRuntimeDeps4F51D0()
		deps.transferInventory = transferInventory
		result := holeXferNative4F51D0(cf, obj, deps)
		return result, []uint32{data.Script.Flags, uint32(data.Script.Func), uint32(data.DestinationX),
			uint32(data.DestinationY), data.DestinationExtent, uint32(data.DestinationNetCode), data.Activated}, ""
	case "exit":
		data := &server.ExitCollideData{DestinationX: math.Float32frombits(v[0]), DestinationY: math.Float32frombits(v[1])}
		if tc.InitialText == "" {
			copy(data.MapName[:], "War02a")
		} else {
			decodeMapFixtureBytes(t, data.MapName[:], tc.InitialText)
		}
		obj.CollideData = unsafe.Pointer(data)
		result := exitXferNative4F4B90(cf, obj, transferInventory)
		if tc.Text != "" {
			checkMapFixtureBytes(t, data.MapName[:], tc.Text)
		}
		name, _, _ := bytes.Cut(data.MapName[:], []byte{0})
		return result, []uint32{math.Float32bits(data.DestinationX), math.Float32bits(data.DestinationY)}, string(name)
	case "readable":
		data := &server.ReadableUseData{TransientReadState: v[0]}
		decodeMapFixtureBytes(t, data.Text[:], tc.InitialText)
		obj.UseData.Ptr = data.UseDataPtr()
		result := readableXferNative4F4AB0(cf, obj, transferInventory)
		checkMapFixtureBytes(t, data.Text[:], tc.Text)
		return result, []uint32{data.TransientReadState}, ""
	case "glyph":
		data := &server.GlyphInitData{SpellsCnt: v[5]}
		copy(data.Spells[:], v[:5])
		data.SpellArg.Pos.X, data.SpellArg.Pos.Y = math.Float32frombits(v[6]), math.Float32frombits(v[7])
		obj.FacingDirection, obj.NextFacingDirection = server.Dir16(v[8]), server.Dir16(v[9])
		if v[10] != 0 {
			data.SpellArg.Obj = obj
		}
		obj.InitData = unsafe.Pointer(data)
		result := Nox_xxx_XFerGlyphNative4F5890(cf, obj)
		var hasTarget uint32
		if data.SpellArg.Obj != nil {
			hasTarget = 1
		}
		fields := append(slices.Clone(data.Spells[:]), data.SpellsCnt,
			math.Float32bits(data.SpellArg.Pos.X), math.Float32bits(data.SpellArg.Pos.Y),
			uint32(obj.FacingDirection), uint32(obj.NextFacingDirection), hasTarget)
		return result, fields, ""
	case "script-handler":
		handler := server.ScriptCallback{Flags: v[0], Func: int32(v[1])}
		result := scriptHandlerXferRuntime4F5580(&handler, nil)
		return result, []uint32{handler.Flags, uint32(handler.Func)}, ""
	case "reward":
		data := &server.RewardMarkerInitData{
			CategoryMask: v[0], ReservedMapWordC0: v[2], ReservedMapWordC4: v[3],
			ReservedMapWordC8: v[4], ReservedMapWordCC: v[5], ReservedMapWordD0: v[6],
			ChanceMode: v[7], PlacementFlags: v[8],
		}
		var rewardFlags [4]byte
		binary.LittleEndian.PutUint32(rewardFlags[:], v[1])
		data.RewardFlags = rewardFlags[0]
		copy(data.ReservedRewardFlags[:], rewardFlags[1:])
		obj.InitData = unsafe.Pointer(data)
		result := Nox_xxx_XFerRewardMarkerNative4F74D0(cf, obj)
		rewardFlags[0] = data.RewardFlags
		copy(rewardFlags[1:], data.ReservedRewardFlags[:])
		return result, []uint32{
			data.CategoryMask, binary.LittleEndian.Uint32(rewardFlags[:]),
			data.ReservedMapWordC0, data.ReservedMapWordC4, data.ReservedMapWordC8,
			data.ReservedMapWordCC, data.ReservedMapWordD0, data.ChanceMode, data.PlacementFlags,
		}, ""
	case "invisible-light":
		return runOriginalInvisibleLightMapCase(t, cf, obj, tc), nil, ""
	case "weapon", "armor", "ammo", "team":
		result, fields := runOriginalMapModifierXferCase(t, cf, obj, tc, transferInventory)
		return result, fields, ""
	case "spell-reward", "ability-reward", "field-guide":
		result, fields := runOriginalMapRewardXferCase(t, cf, obj, tc, transferInventory)
		return result, fields, ""
	case "default", "spell-page-pedestal", "gold", "obelisk", "toxic-cloud":
		result, fields := runOriginalMapValueXferCase(t, cf, obj, tc, transferInventory)
		return result, fields, ""
	case "door", "trigger", "sentry":
		result, fields := runOriginalMapGateXferCase(t, cf, obj, tc, transferInventory)
		return result, fields, ""
	case "monster-generator":
		result, fields := runOriginalMapGeneratorXferCase(t, cf, obj, tc, transferInventory)
		return result, fields, ""
	default:
		t.Fatalf("unknown map object type %q", tc.Kind)
		return 0, nil, ""
	}
}

func originalMapInventoryRecorder(t *testing.T, obj *server.Object, tc originalMapObjectXferCase) func(uint16, *server.Object, int32) int32 {
	t.Helper()
	var calls []uint32
	t.Cleanup(func() {
		if !slices.Equal(calls, tc.InventoryCall) {
			t.Errorf("inventory calls [version count] = %v, want %v", calls, tc.InventoryCall)
		}
	})
	return func(version uint16, owner *server.Object, count int32) int32 {
		if owner != obj {
			t.Fatal("transferred inventory for a different object")
		}
		calls = append(calls, uint32(version), uint32(count))
		return tc.InventoryResult
	}
}

func decodeMapFixtureBytes(t *testing.T, dst []byte, encoded string) {
	t.Helper()
	if length, err := hex.Decode(dst, []byte(encoded)); err != nil || length != len(dst) {
		t.Fatalf("invalid map fixture field of %d bytes, want %d: %v", length, len(dst), err)
	}
}

func checkMapFixtureBytes(t *testing.T, actual []byte, expected string) {
	t.Helper()
	if got := hex.EncodeToString(actual); got != expected {
		t.Errorf("map field bytes = %s, want %s", got, expected)
	}
}

func runOriginalInvisibleLightMapCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase) int32 {
	t.Helper()
	const (
		netCode       = 0x9912
		lightStart    = 0x980
		lightEnd      = lightStart + client.DrawableLightXferSize
		unchangedByte = 0x6d
	)
	obj.NetCode = netCode
	noxflags.SetGame(tc.Flags)
	if tc.Source == "static" {
		obj.ObjClass |= object.Class(invLightXferStaticMask4F5AA0)
	}
	extended := [lightEnd + 1]byte{}
	extended[lightStart-1], extended[lightEnd] = 0x98, 0x37
	for i := lightStart; i < lightEnd; i++ {
		extended[i] = unchangedByte
	}
	obj.ExtendedMapData = unsafe.Pointer(&extended[0])

	var stored [client.DrawableLightXferSize]byte
	decodeMapFixtureBytes(t, stored[:], tc.Drawable)
	drawable := client.Drawable{NetCode32: obj.Extent}
	drawable.ApplyLightXferData(&stored)
	neighbor := client.Drawable{NetCode32: obj.Extent + 1}
	if tc.Source == "editor-match" {
		neighbor.NextDrawable = &drawable
	}
	var lookups []string
	deps := invLightXferRuntimeDeps4F5AA0()
	deps.firstDrawable = func() *client.Drawable {
		lookups = append(lookups, "first")
		return &neighbor
	}
	deps.staticDrawable = func(code uint32) *client.Drawable {
		lookups = append(lookups, "static")
		if code != obj.Extent {
			t.Errorf("static lookup = %#x, want extent %#x", code, obj.Extent)
		}
		return &drawable
	}
	deps.dynamicDrawable = func(code uint32) *client.Drawable {
		lookups = append(lookups, "dynamic")
		if code != netCode {
			t.Errorf("dynamic lookup = %#x, want net code %#x", code, netCode)
		}
		return &drawable
	}
	result := invLightXferNative4F5AA0(cf, obj, deps)
	// GAME.EXE calls a list iterator where Go follows NextDrawable directly.
	wantLookups := slices.DeleteFunc(slices.Clone(tc.Lookups), func(op string) bool { return op == "next" })
	if !slices.Equal(lookups, wantLookups) {
		t.Errorf("drawable lookups = %v, want %v", lookups, wantLookups)
	}
	checkMapFixtureBytes(t, extended[lightStart:lightEnd], tc.Light)
	if extended[lightStart-1] != 0x98 || extended[lightEnd] != 0x37 {
		t.Error("transfer touched the bytes adjacent to the light record")
	}
	return result
}
