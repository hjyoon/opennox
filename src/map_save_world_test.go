package opennox

import (
	"bytes"
	"image"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	crypt "github.com/opennox/noxcrypt"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var mapSaveTestXfer struct {
	register sync.Once
	token    byte
}

func TestMapDebugSectionUsesTheSuppliedWorld(t *testing.T) {
	active, owner := new(server.Server), new(server.Server)
	active.Map.Debug.Add("Theme", "Active")
	owner.Map.Debug.Add("Theme", "Owner")
	previous := noxServer
	noxServer = &Server{Server: active}
	t.Cleanup(func() { noxServer = previous })

	path := filepath.Join(t.TempDir(), "debug.dat")
	file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	if err := mapSectionByName["DebugData"].transfer(file, nil, owner); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	file, err = cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	version, _ := file.ReadU16()
	count, _ := file.ReadU32()
	name, _ := file.ReadString32()
	value, _ := file.ReadString32()
	if version != 1 || count != 1 || name != "Theme" || value != "Owner" {
		t.Fatalf("DebugData = %d record(s) of version %d, %q = %q", count, version, name, value)
	}
}

func TestMapSaveWritesTheOwningWorld(t *testing.T) {
	xfer := unsafe.Pointer(&mapSaveTestXfer.token)
	mapSaveTestXfer.register.Do(func() {
		server.RegisterObjectXferGo("MapSaveTestXfer", xfer, func(obj *server.Object, _ unsafe.Pointer) int32 {
			if err := cryptfile.Global().WriteU8(byte(obj.ScriptIDVal)); err != nil {
				return 0
			}
			return 1
		})
	})
	newHost := func(names ...string) *Server {
		t.Helper()
		host := &Server{Server: server.New(nil, nil, strman.New())}
		host.Server.ExtServer = unsafe.Pointer(host)
		host.Server.FreeObjectTypes()
		t.Cleanup(host.Server.Close)
		t.Cleanup(host.Server.FreeObjectTypes)
		for _, name := range names {
			if err := host.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
			typ := host.Types.ByID(name)
			typ.Xfer, typ.Icon = xfer, 1
		}
		if !host.Objs.Init(4) || host.Walls.InitHigh() == 0 {
			t.Fatal("allocate map fixtures")
		}
		t.Cleanup(host.Walls.Free)
		return host
	}
	addWall := func(host *Server, grid image.Point, overlay, base byte) *server.Wall {
		t.Helper()
		tile := host.Walls.CreateAtGrid(grid)
		if tile == nil {
			t.Fatalf("cannot place wall at %v", grid)
		}
		tile.Direction = overlay
		host.spells.walls.activeMagicWalls_75396C = &server.MagicWall{
			OverlaysExistingWall: 1, Wall: tile, OverlayDirection: overlay, RestoreDirection: base,
		}
		return tile
	}
	addObject := func(host *Server, name string, marker uint8) *server.Object {
		t.Helper()
		obj := host.NewObjectByTypeID(name)
		if obj == nil {
			t.Fatalf("cannot allocate %s", name)
		}
		obj.ScriptIDVal = int32(marker)
		return obj
	}
	active := newHost("ActiveOnly")
	owner := newHost("OwnerItem", "OwnerObject", "OwnerMissile")
	active.Objs.List = addObject(active, "ActiveOnly", 0x44)
	ownerObject := addObject(owner, "OwnerObject", 0x55)
	ownerObject.InvFirstItem = addObject(owner, "OwnerItem", 0x66)
	owner.Objs.List = ownerObject
	owner.Objs.MissileList = addObject(owner, "OwnerMissile", 0x77)
	activeWall := addWall(active, image.Pt(4, 4), 9, 3)
	ownerWall := addWall(owner, image.Pt(8, 14), 7, 2)
	active.Map.Debug.Add("Theme", "Active")
	owner.Map.Debug.Add("Theme", "Owner")
	for i, host := range []*Server{active, owner} {
		script := prefabScriptStreamR318(nil, nil, 1, nil)
		if err := host.Server.NoxScriptVM.ReadScript(bytes.NewReader(script)); err != nil {
			t.Fatal(err)
		}
		host.Server.NoxScriptVM.Funcs()[1].AllLocals()[0] = uint32(0x1080 + i)
		host.SetFrame(uint32(12 + i))
	}

	oldFlags, oldServer, oldClient := noxflags.GetGame(), noxServer, noxClient
	oldCodes, oldCount := mapObjectTypeCodes_6896C0, mapObjectTypeCodeCount_6896C8
	oldSections := mapSectionTransfers_598218
	origin := memmap.PtrT[[2]uint32](0x5D4594, 0x689020-0x5D4594)
	minimum := memmap.PtrT[[2]uint32](0x5D4594, 0x833968-0x5D4594)
	oldOrigin, oldMinimum := *origin, *minimum
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		noxServer, noxClient = oldServer, oldClient
		mapObjectTypeCodes_6896C0, mapObjectTypeCodeCount_6896C8 = oldCodes, oldCount
		mapSectionTransfers_598218 = oldSections
		*origin, *minimum = oldOrigin, oldMinimum
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	noxServer, noxClient = active, nil
	mapObjectTypeCodes_6896C0, mapObjectTypeCodeCount_6896C8 = []uint16{0, 97}, 1
	*origin, *minimum = [2]uint32{40, 42}, [2]uint32{22, 20}
	ownerOrigin := ntype.MapWallGridOrigin{Column: 20, Row: 18}
	sectionOrigin := ntype.MapWallGridOrigin{Column: 8, Row: 14}
	owner.Map.WallOrigin = ownerOrigin
	dir := t.TempDir()
	nestedPath := filepath.Join(dir, "nested.map")
	previousFile := cryptfile.Global()
	caller := openPlainMapTestFile(t, []byte{0x19, 0xc4})
	cryptfile.SetGlobal(caller)
	t.Cleanup(func() { cryptfile.SetGlobal(previousFile) })
	mapSectionTransfers_598218 = []mapSection{{
		Name: "TestWallDirection",
		TransferInWorld: func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
			if cryptfile.Global() != caller {
				t.Fatal("writing a map section replaced the caller's active file")
			}
			if world == active.Server {
				if *origin != [2]uint32{4, 4} || owner.Map.WallOrigin != sectionOrigin {
					t.Fatalf("nested save origin = %v, outer save origin = %+v", *origin, owner.Map.WallOrigin)
				}
				return file.WriteU8(activeWall.Direction)
			}
			if world != owner.Server || ownerWall.Direction != 2 || activeWall.Direction != 9 ||
				*origin != [2]uint32{40, 42} || owner.Map.WallOrigin != sectionOrigin {
				t.Fatalf("writing with wall directions %d/%d and origins %+v/%v", ownerWall.Direction, activeWall.Direction, owner.Map.WallOrigin, *origin)
			}
			return file.WriteU8(ownerWall.Direction)
		},
	}, *mapSectionByName["DebugData"], *mapSectionByName["ScriptData"], *mapSectionByName["ObjectTOC"], {
		Name: "NestedTypeTable",
		TransferInWorld: func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
			if world == active.Server {
				return file.WriteU8(0x41)
			}
			if !legacy.SaveMapFile_51E010(nestedPath, 0) || cryptfile.Global() != caller {
				t.Fatal("nested active-world save changed the caller's active file")
			}
			if *origin != [2]uint32{40, 42} || owner.Map.WallOrigin != sectionOrigin {
				t.Fatalf("return from nested save left origins %+v/%v", owner.Map.WallOrigin, *origin)
			}
			return file.WriteU8(0x62)
		},
	}, *mapSectionByName["ObjectData"]}

	path := filepath.Join(dir, "owner.map")
	if !legacy.SaveMapFileInWorld_51E010(owner.Server, path, 0) {
		t.Fatal("save failed")
	}
	if first, err := caller.ReadU8(); cryptfile.Global() != caller || first != 0x19 || err != nil {
		t.Fatalf("caller's first byte = %#x, %v", first, err)
	}
	if *origin != [2]uint32{40, 42} || *minimum != [2]uint32{22, 20} || owner.Map.WallOrigin != ownerOrigin ||
		ownerWall.Direction != 7 || activeWall.Direction != 9 ||
		mapObjectTypeCodeCount_6896C8 != 1 || !slices.Equal(mapObjectTypeCodes_6896C0, []uint16{0, 97}) {
		t.Fatal("saving changed the live wall directions or map transfer state")
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	if _, err := readMapHeaderCRC_4AC458(file); err != nil {
		t.Fatal(err)
	}
	readSection := func(input *cryptfile.CryptFile, wantName string) mapSectionHeader {
		t.Helper()
		got, err := readMapSectionHeader_4CFD0C(input)
		if err != nil || got.name != wantName {
			t.Fatalf("section = %q, want %q: %v", got.name, wantName, err)
		}
		return got
	}
	column, _ := file.ReadU32()
	row, _ := file.ReadU32()
	readSection(file, "TestWallDirection")
	direction, _ := file.ReadU8()
	if column != 8 || row != 14 || direction != 2 {
		t.Fatalf("wall origin = %d,%d and direction %d", column, row, direction)
	}
	readSection(file, "DebugData")
	debug := new(server.Server)
	if err := debug.Map.Debug.ReadWriteDebugData(file); err != nil {
		t.Fatal(err)
	}
	if values := debug.Map.Debug.Get("Theme"); len(values) != 1 || values[0] != "Owner" {
		t.Fatalf("saved themes = %v", values)
	}
	readSection(file, "ScriptData")
	scriptVersion, _ := file.ReadU16()
	hasScriptData, _ := file.ReadU8()
	global, _ := file.ReadU32()
	_, _ = file.ReadU16() // Timer version.
	frame, _ := file.ReadU32()
	timerCount, _ := file.ReadU32()
	if scriptVersion != 1 || hasScriptData != 1 || global != 0x1081 || frame != 13 || timerCount != 0 {
		t.Fatalf("script v%d, flag %d, global %x, frame %d and %d timers", scriptVersion, hasScriptData, global, frame, timerCount)
	}
	readSection(file, "ObjectTOC")
	tocVersion, _ := file.ReadU16()
	count, _ := file.ReadU16()
	if tocVersion != 1 || count != 3 {
		t.Fatalf("ObjectTOC v%d with %d records", tocVersion, count)
	}
	for _, want := range []struct {
		code uint16
		name string
	}{{2, "OwnerItem"}, {1, "OwnerObject"}, {3, "OwnerMissile"}} {
		code, _ := file.ReadU16()
		name, _ := file.ReadString8()
		if code != want.code || name != want.name {
			t.Fatalf("ObjectTOC entry = %d %q, want %v", code, name, want)
		}
	}
	readSection(file, "NestedTypeTable")
	if mark, err := file.ReadU8(); err != nil || mark != 0x62 {
		t.Fatalf("nested map marker = %#x, %v", mark, err)
	}
	readSection(file, "ObjectData")
	if version, err := file.ReadU16(); err != nil || version != 1 {
		t.Fatalf("ObjectData version = %d, %v", version, err)
	}
	for i, want := range []uint8{0x55, 0x66, 0x77} {
		code, _ := file.ReadU16()
		length, _ := file.ReadAlignedU32()
		value, _ := file.ReadU8()
		if code != uint16(i+1) || length != 1 || value != want {
			t.Fatalf("object %d = code %d, length %d, value %x", i, code, length, value)
		}
	}
	end, _ := file.ReadU16()
	terminator, err := readMapSectionHeader_4CFD0C(file)
	if end != 0 || err != nil || !terminator.endOfSections {
		t.Fatalf("object or map terminator missing: %d %v %v", end, terminator, err)
	}

	nested, err := cryptfile.OpenFile(nestedPath, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	defer nested.Close()
	if _, err := readMapHeaderCRC_4AC458(nested); err != nil {
		t.Fatal(err)
	}
	if err := nested.SkipRelative_426AA0(8); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"TestWallDirection", "DebugData", "ScriptData"} {
		header := readSection(nested, name)
		if err := nested.SkipRelative_426AA0(int32(header.payloadSize)); err != nil {
			t.Fatal(err)
		}
	}
	readSection(nested, "ObjectTOC")
	nestedVersion, _ := nested.ReadU16()
	nestedCount, _ := nested.ReadU16()
	nestedCode, _ := nested.ReadU16()
	nestedType, _ := nested.ReadString8()
	if nestedVersion != 1 || nestedCount != 1 || nestedCode != 1 || nestedType != "ActiveOnly" {
		t.Fatalf("nested ObjectTOC v%d, count %d, code %d, type %q", nestedVersion, nestedCount, nestedCode, nestedType)
	}
	readSection(nested, "NestedTypeTable")
	if mark, err := nested.ReadU8(); err != nil || mark != 0x41 {
		t.Fatalf("active-world map marker = %#x, %v", mark, err)
	}
	readSection(nested, "ObjectData")
	nestedVersion, _ = nested.ReadU16()
	nestedCode, _ = nested.ReadU16()
	nestedSize, _ := nested.ReadAlignedU32()
	nestedValue, _ := nested.ReadU8()
	if nestedVersion != 1 || nestedCode != 1 || nestedSize != 1 || nestedValue != 0x44 {
		t.Fatalf("nested ObjectData v%d, code %d, length %d, value %x", nestedVersion, nestedCode, nestedSize, nestedValue)
	}
}
