package legacy

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestMapObjectInventoryUsesRecordFile(t *testing.T) {
	const (
		typeCode = 0x5425
		extent   = 0x12345678
		marker   = 0xca
		itemName = "VisibleChild"
	)
	active := newMapRecordTestWorld(t, "RoomCue")
	owner := newMapRecordTestWorld(t, "DoorCue")
	for _, world := range []*server.Server{active, owner} {
		world.Types.ByID(itemName).Xfer = Get_nox_xxx_XFerDefault_4F49A0()
	}
	for _, tc := range []struct {
		name         string
		rewardMarker bool
		childVersion uint16
	}{
		{name: "default", childVersion: 60},
		{name: "reward-marker", rewardMarker: true, childVersion: 60},
		{name: "failed-child", childVersion: 61},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version := uint16(60)
			transfer := Nox_xxx_XFerDefaultNative4F49A0
			obj := owner.NewObjectByTypeID("MapRecord")
			if obj == nil {
				t.Fatal("allocate item holder")
			}
			defer owner.Objs.FreeObject(obj)
			if tc.rewardMarker {
				version = 63
				obj.InitData = unsafe.Pointer(&server.RewardMarkerInitData{})
				transfer = Nox_xxx_XFerRewardMarkerNative4F74D0
			}
			obj.StateFrame = 99

			wire := binary.LittleEndian.AppendUint16([]byte{1, 0, 1, 0}, typeCode)
			wire = append(append(wire, byte(len(itemName))), itemName...)
			wire = binary.LittleEndian.AppendUint16(wire, version)
			wire = binary.LittleEndian.AppendUint16(wire, 64)
			wire = append(wire, make([]byte, 16)...)          // Extent, script ID, X, Y.
			wire = append(wire, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0) // Extended record with one item.
			wire = binary.LittleEndian.AppendUint32(wire, 0)  // Status.
			wire = append(wire, scriptHandlerNameRecordForTest("", 0)...)
			wire = binary.LittleEndian.AppendUint32(wire, 0) // Frame delta.
			if tc.rewardMarker {
				// Empty marker flags, three name lists, and the fixed suffix.
				wire = append(wire, make([]byte, 8+6+25)...)
			}
			wire = binary.LittleEndian.AppendUint16(wire, typeCode)
			wire = binary.LittleEndian.AppendUint32(wire, 0) // Aligned record length.
			wire = binary.LittleEndian.AppendUint16(wire, tc.childVersion)
			if tc.childVersion == 60 {
				wire = binary.LittleEndian.AppendUint16(wire, 64)
				wire = binary.LittleEndian.AppendUint32(wire, extent)
				wire = append(wire, make([]byte, 13)...) // Script ID, X, Y, compact flag.
			}
			wire = append(wire, marker)
			dir := t.TempDir()
			input := filepath.Join(dir, "map-object.bin")
			if err := os.WriteFile(input, wire, 0o600); err != nil {
				t.Fatal(err)
			}
			cf := cryptFileGlobal236(t, input, cryptfile.ReadOnly, -1)
			otherPath := filepath.Join(dir, "other.bin")
			if err := os.WriteFile(otherPath, []byte{0x91, 0x92}, 0o600); err != nil {
				t.Fatal(err)
			}
			other := cryptFileGlobal236(t, otherPath, cryptfile.ReadOnly, -1)
			setObjectMapRuntimeGlobals4F4530(t, other, 0)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
			previousLookup := MapObjectTypeIndexForCode_42C2B0
			MapObjectTypeIndexForCode_42C2B0 = func(code uint16) int {
				t.Errorf("inventory code %#x used the legacy table", code)
				return 0
			}
			t.Cleanup(func() { MapObjectTypeIndexForCode_42C2B0 = previousLookup })

			if err := ReadWriteMapObjectTypeTOCInWorld_428B30(cf, nil, owner); err != nil {
				t.Fatal(err)
			}
			status := transfer(cf, obj)
			item := obj.FirstItem()
			if tc.childVersion > 60 {
				if status != 0 || item != nil || obj.StateFrame != 1 {
					t.Errorf("failed child: status %d, item %p, frame %d", status, item, obj.StateFrame)
				}
			} else if status != 1 || item == nil || item.Server() != owner || item.InvHolder != obj ||
				item.Extent != extent || obj.StateFrame != 99 {
				t.Errorf("restored inventory: status %d, item %p, frame %d", status, item, obj.StateFrame)
			}
			if item != nil {
				obj.InvFirstItem = nil
				item.Server().Objs.FreeObject(item)
			}
			if got, err := cf.ReadU8(); got != marker || err != nil {
				t.Errorf("map next byte = %#x, %v", got, err)
			}
			if got, err := other.ReadU8(); got != 0x91 || err != nil || cryptfile.Global() != other {
				t.Errorf("active file changed: next byte = %#x, %v", got, err)
			}
		})
	}
}

func TestPlayerInventoryObjectUsesSaveFile(t *testing.T) {
	world := newMapRecordTestWorld(t, "DoorCue")
	world.Types.ByID("VisibleChild").Xfer = Get_nox_xxx_XFerDefault_4F49A0()
	item := world.NewObjectByTypeID("VisibleChild")
	if item == nil {
		t.Fatal("allocate inventory item")
	}
	defer world.Objs.FreeObject(item)
	item.Extent = 0x12345678
	item.ScriptPickup.Func = -1

	dir := t.TempDir()
	path := filepath.Join(dir, "save.bin")
	save := cryptFileGlobal236(t, path, cryptfile.WriteOnly, -1)
	other := cryptFileGlobal236(t, filepath.Join(dir, "other.bin"), cryptfile.WriteOnly, -1)
	setObjectMapRuntimeGlobals4F4530(t, other, 0)
	GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: world} }
	if err := playerInventoryWriteItem41AC30(save, item); err != nil {
		t.Fatal(err)
	}
	if cryptfile.Global() != other || other.File.Written() != 0 {
		t.Fatal("the item changed the other save file")
	}
	if err := save.Close(); err != nil {
		t.Fatal(err)
	}
	wire, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const name = "VisibleChild"
	header := 1 + len(name)
	if len(wire) < header+8 || wire[0] != byte(len(name)) || string(wire[1:header]) != name ||
		binary.LittleEndian.Uint16(wire[header:]) != 60 || binary.LittleEndian.Uint16(wire[header+2:]) != 64 ||
		binary.LittleEndian.Uint32(wire[header+4:]) != item.Extent {
		t.Fatalf("missing inventory object in save: %x", wire)
	}
}

func TestPlayerInventorySaveUsesStateAfterObjectTransfers(t *testing.T) {
	handles.Init()
	t.Cleanup(handles.Release)
	var transfer server.ObjectFileXferFunc
	callback := unsafe.Pointer(new(byte))
	server.RegisterObjectXferOnFile(fmt.Sprintf("InventorySaveFinalization/%p", callback), callback,
		func(file *cryptfile.CryptFile, item *server.Object, context unsafe.Pointer) int32 {
			return transfer(file, item, context)
		})
	t.Cleanup(func() { transfer = nil })

	for _, test := range []struct {
		name       string
		startMode  noxflags.GameFlag
		finishMode noxflags.GameFlag
		removeLink bool
		wantError  string
	}{
		{name: "Quest to cooperative", startMode: noxflags.GameModeQuest, finishMode: noxflags.GameModeCoop},
		{name: "cooperative to Quest", startMode: noxflags.GameModeCoop, finishMode: noxflags.GameModeQuest,
			wantError: "quest inventory exceeds"},
		{name: "cooperative with a new player link", startMode: noxflags.GameModeCoop, finishMode: noxflags.GameModeCoop},
		{name: "cooperative with the player link cleared", startMode: noxflags.GameModeCoop, finishMode: noxflags.GameModeCoop,
			removeLink: true, wantError: "no live Player link"},
	} {
		t.Run(test.name, func(t *testing.T) {
			world := newMapRecordTestWorld(t, "DoorCue")
			if err := world.Types.ReadObjectType(&things.Thing{Name: "RedPotion"}); err != nil {
				t.Fatal(err)
			}
			save := cryptFileGlobal236(t, filepath.Join(t.TempDir(), "save.bin"), cryptfile.WriteOnly, -1)
			setObjectMapRuntimeGlobals4F4530(t, save, 1)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: world} }
			noxflags.SetGame(test.startMode)

			oldQueue := importantQueue
			importantQueue = ImportantPacketQueue{world: world}
			t.Cleanup(func() {
				importantQueue.ReleaseOwned()
				importantQueue = oldQueue
			})
			const currentPlayerIndex = 17
			player := &server.Player{PlayerInd: 5}
			update := &server.PlayerUpdateData{Player: player}
			unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
			var items [10]server.Object
			typeIndex := uint16(world.Types.IndByID("RedPotion"))
			for i := range items {
				items[i] = server.Object{TypeInd: typeIndex, Xfer: callback, InvNextItem: unit.InvFirstItem}
				unit.InvFirstItem = &items[i]
			}
			transferred := 0
			transfer = func(file *cryptfile.CryptFile, item *server.Object, context unsafe.Pointer) int32 {
				if file != save || context != nil {
					t.Fatalf("transfer arguments = (%p, %p), want (%p, nil)", file, context, save)
				}
				transferred++
				if item.InvNextItem == nil {
					noxflags.UnsetGame(test.startMode)
					noxflags.SetGame(test.finishMode)
					update.Player = &server.Player{PlayerInd: currentPlayerIndex}
					if test.removeLink {
						update.Player = nil
					}
					unit.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: &server.Player{PlayerInd: 23}})
				}
				return -7
			}

			err := TransferSaveInventory_41AC30(save, unit, &server.PlayerInfo{})
			if transferred != len(items) {
				t.Fatalf("transferred %d items, want %d", transferred, len(items))
			}
			packet := importantQueue.first
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) || packet != nil {
					t.Fatalf("save = %v, notification = %p", err, packet)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if packet == nil {
					t.Fatal("inventory loaded notification was not queued")
				}
				if packet.recipient != currentPlayerIndex || packet.payload[0] != 113 {
					t.Fatalf("notification = player %d, opcode %d, want player %d, opcode 113",
						packet.recipient, packet.payload[0], currentPlayerIndex)
				}
			}
		})
	}
}
