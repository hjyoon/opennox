package opennox

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestConsumeObjectSpecialFlags527E50OrderAndClears(t *testing.T) {
	state := uint32(0x80000000 | 0x04000000 | 0x00800000 | 0x00020000 | 0x000000ab)
	var calls []string
	got := consumeObjectSpecialFlags527E50(&state, objectSpecialHooks527E50{
		reportAnimation: func() { calls = append(calls, "animation") },
		reportHealth:    func() { calls = append(calls, "health") },
		reportHidden:    func() { calls = append(calls, "hidden") },
		reportXStatus:   func() { calls = append(calls, "status") },
		reportHeight:    func() { calls = append(calls, "height") },
		reportEnchant:   func() { calls = append(calls, "enchant") },
		reportTeamBase:  func() { calls = append(calls, "team") },
		reportNPC:       func() { calls = append(calls, "npc") },
	})
	if !got {
		t.Fatal("pending special state was not consumed")
	}
	if want := []string{"health", "enchant", "npc"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("callback order = %v, want %v", calls, want)
	}
	if state != 0x800000ab {
		t.Fatalf("remaining state = %#08x, want %#08x", state, uint32(0x800000ab))
	}
	if consumeObjectSpecialFlags527E50(&state, objectSpecialHooks527E50{}) {
		t.Fatal("unrelated state was reported as consumed")
	}
}

func TestBasicObjectSendersUseOriginalCoordinates5187E0(t *testing.T) {
	obj := &server.Object{
		TypeInd:         0x1234,
		ObjClass:        object.ClassSimple,
		NetCode:         0x2345,
		WorldPosition:   types.Ptf(10.5, 11.5),
		FacingDirection: 0,
	}
	s := &Server{Server: &server.Server{}}
	rt := s.BasicObjectSendRuntimeNative5187E0()
	var packet []byte
	rt.ServerPacket = func(index int32, data []byte) int32 {
		if index != 5 {
			t.Fatalf("recipient = %d, want 5", index)
		}
		packet = append(packet[:0], data...)
		return 1
	}
	server.SimpleObjectSendNative5188A0(5, obj, rt)
	if want := []byte{47, 0x45, 0x23, 0x34, 0x12, 10, 0, 11, 0}; !reflect.DeepEqual(packet, want) {
		t.Fatalf("simple packet = % x, want % x", packet, want)
	}
	obj.ObjClass = object.ClassComplex
	for _, tc := range []struct {
		direction server.Dir16
		facing    byte
	}{
		{0, 4}, {64, 6}, {128, 3}, {192, 1},
	} {
		obj.FacingDirection = tc.direction
		server.PhantomObjectSendNative5187E0(5, obj, rt)
		if want := []byte{48, 0x45, 0x23, 0x34, 0x12, 10, 0, 11, 0, tc.facing << 4, 0xff}; !reflect.DeepEqual(packet, want) {
			t.Fatalf("phantom packet for direction %d = % x, want % x", tc.direction, packet, want)
		}
	}
}

func TestNetSpriteUpdateStateNative518AE0MatchesFixedObjectProtocols(t *testing.T) {
	typeIndices := map[string]int{
		"TeleportPentagram": 11,
		"Spike":             12,
		"PressurePlate":     13,
	}
	hooks := netSpriteUpdateHooks518AE0{
		typeIndex: func(id string) int { return typeIndices[id] },
	}
	tests := []struct {
		name   string
		obj    *server.Object
		opcode netmsg.Op
		value  byte
		direct bool
	}{
		{
			name: "obelisk",
			obj: &server.Object{
				ObjClass:    object.ClassImmobile,
				ObjSubClass: object.SubClass(object.OtherVisibleObelisk),
				UpdateData:  unsafe.Pointer(&server.ObeliskUpdateData{Mana: 0x123}),
			},
			opcode: netmsg.MSG_OBELISK_CHARGE,
			value:  0x23,
			direct: true,
		},
		{
			name: "teleport pentagram",
			obj: &server.Object{
				TypeInd:    11,
				ObjClass:   object.ClassImmobile,
				UpdateData: unsafe.Pointer(&server.PentagramUpdateData{AnimationStep: 7}),
			},
			opcode: netmsg.MSG_DRAW_FRAME,
			value:  7,
		},
		{
			name: "spike raised",
			obj: &server.Object{
				TypeInd:  12,
				ObjClass: object.ClassImmobile,
				ObjFlags: object.FlagEnabled,
			},
			opcode: netmsg.MSG_DRAW_FRAME,
			value:  0,
		},
		{
			name: "spike lowered",
			obj: &server.Object{
				TypeInd:  12,
				ObjClass: object.ClassImmobile,
				ObjFlags: object.FlagEquipped,
			},
			opcode: netmsg.MSG_DRAW_FRAME,
			value:  1,
		},
		{
			name: "pressure plate",
			obj: &server.Object{
				TypeInd:    13,
				ObjClass:   object.ClassImmobile | object.ClassTrigger,
				UpdateData: unsafe.Pointer(&server.TriggerUpdateData{Flags: 3}),
			},
			opcode: netmsg.MSG_PENTAGRAM_ACTIVATE,
			value:  1,
		},
		{
			name: "door",
			obj: &server.Object{
				ObjClass:   object.ClassImmobile | object.ClassDoor,
				UpdateData: unsafe.Pointer(&server.DoorUpdateData{CurrentDirection: 0x123}),
			},
			opcode: netmsg.MSG_DOOR_ANGLE,
			value:  0x23,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := netSpriteUpdateStateNative518AE0(tc.obj, hooks)
			if !ok {
				t.Fatal("fixed-object state was not selected")
			}
			if got.opcode != tc.opcode || got.value != tc.value || got.direct != tc.direct {
				t.Fatalf("state = %+v, want opcode=%d value=%d direct=%t", got, tc.opcode, tc.value, tc.direct)
			}
		})
	}
}

func TestNetSpriteUpdateStateNative518AE0ElevatorFramesAndNativeShaftLink(t *testing.T) {
	for _, tc := range []struct {
		height uint32
		frame  byte
	}{
		{height: 0, frame: 0},
		{height: 2, frame: 0},
		{height: 63, frame: 15},
		{height: 64, frame: 16},
		{height: 0x104, frame: 1},
	} {
		update := &server.ElevatorUpdateData{PlatformHeight: tc.height}
		elevator := &server.Object{
			ObjClass:   object.ClassImmobile | object.ClassElevator,
			UpdateData: unsafe.Pointer(update),
		}
		got, ok := netSpriteUpdateStateNative518AE0(elevator, netSpriteUpdateHooks518AE0{})
		if !ok || got.opcode != netmsg.MSG_DRAW_FRAME || got.value != tc.frame {
			t.Fatalf("height %#x state = %+v, ok=%t; want draw frame %d", tc.height, got, ok, tc.frame)
		}
	}

	elevatorUpdate := &server.ElevatorUpdateData{PlatformHeight: 63}
	elevator := &server.Object{
		ObjClass:   object.ClassImmobile | object.ClassElevator,
		UpdateData: unsafe.Pointer(elevatorUpdate),
	}
	shaftUpdate := &server.ElevatorShaftUpdateData{ElevatorPointerPE32: 0xffffffff}
	shaft := &server.Object{
		ObjClass:   object.ClassImmobile | object.ClassElevatorShaft,
		UpdateData: unsafe.Pointer(shaftUpdate),
	}
	got, ok := netSpriteUpdateStateNative518AE0(shaft, netSpriteUpdateHooks518AE0{
		elevatorLink: func(got *server.Object) *server.Object {
			if got != shaft {
				t.Fatalf("shaft link lookup object = %p, want %p", got, shaft)
			}
			return elevator
		},
	})
	if !ok || got.opcode != netmsg.MSG_DRAW_FRAME || got.value != 15 {
		t.Fatalf("shaft state = %+v, ok=%t; want linked draw frame 15", got, ok)
	}
	if shaftUpdate.ElevatorPointerPE32 != 0xffffffff {
		t.Fatalf("legacy PE32 link slot changed to %#x", shaftUpdate.ElevatorPointerPE32)
	}
}

func TestNetSendObjects2PlayerNative519410QueuesElevatorDrawFrame(t *testing.T) {
	list := netlist.New()
	list.Init()
	defer list.Free()
	base := &server.Server{NetList: list}
	s := &Server{Server: base}
	const playerIndex = 5
	player := &server.Player{PlayerInd: playerIndex}
	playerUpdate := &server.PlayerUpdateData{Player: player}
	recipient := &server.Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(playerUpdate),
	}
	elevatorUpdate := &server.ElevatorUpdateData{PlatformHeight: 64}
	elevator := &server.Object{
		ObjClass:        object.ClassImmobile | object.ClassElevator,
		Extent:          0x1234,
		PendingSyncMask: 1 << playerIndex,
		UpdateData:      unsafe.Pointer(elevatorUpdate),
	}

	if !s.sendWorldObjectToPlayer_519410(recipient, elevator) {
		t.Fatal("elevator state was not sent")
	}
	want := []byte{byte(netmsg.MSG_DRAW_FRAME), 0x34, 0x92, 16}
	if got := base.NetList.CopyPacketsA(playerIndex, netlist.Kind1); !reflect.DeepEqual(got, want) {
		t.Fatalf("elevator packet = % x, want % x", got, want)
	}
	bit := uint32(1 << playerIndex)
	if elevator.KnownPlayerMask&bit == 0 || elevator.PendingSyncMask&bit != 0 {
		t.Fatalf("elevator visibility/dirty bits = %#x/%#x, want visible/clean", elevator.KnownPlayerMask, elevator.PendingSyncMask)
	}
}

func TestNetEquipPacketNative4D82F0MatchesOriginalWireFormat(t *testing.T) {
	weaponOwner := &server.Object{ObjClass: object.ClassMonster, NetCode: 0x1234}
	weapon := &server.Object{
		ObjClass:  object.ClassWeapon,
		InvHolder: weaponOwner,
	}
	got, n, ok := netEquipPacketNative4D82F0(weapon, netEquipPacketHooks4D82F0{
		weaponFlags: func(got *server.Object) uint32 {
			if got != weapon {
				t.Fatalf("weapon flag lookup object = %p, want %p", got, weapon)
			}
			return 0x00000400
		},
	})
	wantWeapon := []byte{byte(netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP), 0x34, 0x12, 0x00, 0x04, 0x00, 0x00}
	if !ok || n != len(wantWeapon) || !reflect.DeepEqual(got[:n], wantWeapon) {
		t.Fatalf("mundane NPC weapon packet = % x, n=%d ok=%t; want % x", got[:n], n, ok, wantWeapon)
	}

	mods := [4]*server.ModifierEff{new(server.ModifierEff), nil, new(server.ModifierEff), nil}
	modifierData := &server.ModifierInitData{Modifiers: mods}
	armorOwner := &server.Object{ObjClass: object.ClassPlayer, NetCode: 0x2345}
	armor := &server.Object{
		ObjClass:  object.ClassArmor,
		InvHolder: armorOwner,
		InitData:  unsafe.Pointer(modifierData),
	}
	got, n, ok = netEquipPacketNative4D82F0(armor, netEquipPacketHooks4D82F0{
		armorFlags: func(got *server.Object) uint32 {
			if got != armor {
				t.Fatalf("armor flag lookup object = %p, want %p", got, armor)
			}
			return 0x11223344
		},
		modifierIndex: func(mod *server.ModifierEff) int {
			switch mod {
			case mods[0]:
				return 7
			case mods[2]:
				return 9
			default:
				t.Fatalf("unexpected modifier %p", mod)
				return 0
			}
		},
	})
	wantArmor := []byte{byte(netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP), 0x45, 0xa3, 0x44, 0x33, 0x22, 0x11, 7, 0xff, 9, 0xff}
	if !ok || n != len(wantArmor) || !reflect.DeepEqual(got[:n], wantArmor) {
		t.Fatalf("modifiable player armor packet = % x, n=%d ok=%t; want % x", got[:n], n, ok, wantArmor)
	}

	for name, item := range map[string]*server.Object{
		"nil":              nil,
		"missing holder":   {ObjClass: object.ClassWeapon},
		"ineligible class": {ObjClass: object.ClassFood, InvHolder: weaponOwner},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, ok := netEquipPacketNative4D82F0(item, netEquipPacketHooks4D82F0{}); ok {
				t.Fatal("ineligible item produced an equipment packet")
			}
		})
	}
}

func TestNetSendReportNPCNative4D93A0ReplaysEquippedInventory(t *testing.T) {
	base := &server.Server{}
	type sentPacket struct {
		recipient int
		data      []byte
		remove    int
		sequence  int
	}
	var sent []sentPacket
	base.NetSendPacketXxx = func(recipient int, data []byte, _ *server.Object, remove, sequence int) int {
		sent = append(sent, sentPacket{
			recipient: recipient,
			data:      append([]byte(nil), data...),
			remove:    remove,
			sequence:  sequence,
		})
		return 1
	}

	update := new(server.MonsterUpdateData)
	for i := range update.Color {
		update.Color[i] = server.Color3{R: byte(3*i + 1), G: byte(3*i + 2), B: byte(3*i + 3)}
	}
	owner := &server.Object{
		ObjClass:   object.ClassMonster,
		NetCode:    0x1234,
		UpdateData: unsafe.Pointer(update),
	}
	weapon := &server.Object{
		ObjClass:  object.ClassWeapon,
		ObjFlags:  object.FlagEquipped,
		InvHolder: owner,
	}
	unequipped := &server.Object{
		ObjClass:  object.ClassArmor,
		InvHolder: owner,
	}
	ineligible := &server.Object{
		ObjClass:  object.ClassFood,
		ObjFlags:  object.FlagEquipped,
		InvHolder: owner,
	}
	armor := &server.Object{
		ObjClass:  object.ClassArmor,
		ObjFlags:  object.FlagEquipped,
		InvHolder: owner,
	}
	weapon.InvNextItem = unequipped
	unequipped.InvNextItem = ineligible
	ineligible.InvNextItem = armor
	owner.InvFirstItem = weapon

	(&Server{Server: base}).netSendReportNPCNative4D93A0(3, owner)

	if len(sent) != 3 {
		t.Fatalf("sent %d packets, want NPC report plus two equipped-item reports: %v", len(sent), sent)
	}
	if got := sent[0]; got.recipient != 3 || got.remove != 1 || got.sequence != 1 {
		t.Fatalf("NPC report mode = recipient:%d remove:%d sequence:%d; want 3/1/1",
			got.recipient, got.remove, got.sequence)
	}
	if got := sent[0].data; len(got) != 21 || got[0] != byte(netmsg.MSG_REPORT_NPC) ||
		binary.LittleEndian.Uint16(got[1:]) != 0x1234 {
		t.Fatalf("NPC report = % x, want 21-byte report for 0x1234", got)
	}
	if got, want := sent[0].data[3:], []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}; !reflect.DeepEqual(got, want) {
		t.Fatalf("NPC colors = % x, want % x", got, want)
	}
	wantEquipment := [][]byte{
		{byte(netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP), 0x34, 0x12, 0, 0, 0, 0},
		{byte(netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP), 0x34, 0x12, 0, 0, 0, 0},
	}
	for i, want := range wantEquipment {
		got := sent[i+1]
		if got.recipient != 3 || got.remove != 0 || got.sequence != 1 || !reflect.DeepEqual(got.data, want) {
			t.Fatalf("equipment packet %d = recipient:%d data:% x remove:%d sequence:%d; want 3/% x/0/1",
				i, got.recipient, got.data, got.remove, got.sequence, want)
		}
	}
}

func TestNPCAppearanceReportMatchesGAMEEXE(t *testing.T) {
	type queuedPacket struct {
		Bytes  string
		Remove int
	}
	var reference struct {
		OriginalSHA string         `json:"original_sha256"`
		Entries     map[string]int `json:"entry_counts"`
		RGBHex      string         `json:"rgb_hex"`
		Rows        []struct {
			Name        string
			ObjectClass object.Class `json:"object_class"`
			NetCode     uint32       `json:"net_code"`
			Extent      uint32
			Poison      byte
			Inventory   string
			Packets     []queuedPacket
		}
	}
	data, err := os.ReadFile("testdata/npc_appearance_report_original_4d93a0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.OriginalSHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(reference.Rows) != 13 || reference.Entries["0x4d93a0"] != 13 || reference.Entries["0x4e5390"] != 35 {
		t.Fatal("missing original NPC report cases")
	}
	rgb, err := hex.DecodeString(reference.RGBHex)
	if err != nil || len(rgb) != 6*3 {
		t.Fatalf("invalid reference colors %q: %v", reference.RGBHex, err)
	}
	update := new(server.MonsterUpdateData)
	for i := range update.Color {
		update.Color[i] = server.Color3{R: rgb[3*i], G: rgb[3*i+1], B: rgb[3*i+2]}
	}

	const swordType, plateLeggingsType = 7, 14
	base := &server.Server{}
	base.Types.ClientTypeByID = func(name string) int {
		switch name {
		case "Sword":
			return swordType
		case "PlateLeggings":
			return plateLeggingsType
		default:
			return 1
		}
	}
	const lookupFlags = noxflags.GameHost | noxflags.GameMapEditor
	previousLookupFlags := noxflags.GetGame() & lookupFlags
	noxflags.UnsetGame(lookupFlags)
	t.Cleanup(func() { noxflags.SetGame(previousLookupFlags) })
	base.InitializeWeaponTypeTable_4157C0()
	base.InitializeArmorTypeTable_415AB0()
	game := &Server{Server: base}

	for _, tc := range reference.Rows {
		t.Run(tc.Name, func(t *testing.T) {
			npc := &server.Object{ObjClass: tc.ObjectClass, NetCode: tc.NetCode, Extent: tc.Extent,
				PoisonLevel: tc.Poison, UpdateData: unsafe.Pointer(update)}
			modifiers := new(server.ModifierInitData)
			weapon := &server.Object{ObjClass: object.ClassWeapon, ObjFlags: object.FlagEquipped,
				TypeInd: swordType, InvHolder: npc, InitData: unsafe.Pointer(modifiers)}
			armor := &server.Object{ObjClass: object.ClassArmor, ObjFlags: object.FlagEquipped,
				TypeInd: plateLeggingsType, InvHolder: npc, InitData: unsafe.Pointer(modifiers)}
			weapon.InvNextItem = &server.Object{ObjClass: object.ClassArmor, InvHolder: npc, InvNextItem: armor}
			if tc.Inventory != "empty" && tc.Inventory != "publish-after-report" {
				npc.InvFirstItem = weapon
			}
			var packets []queuedPacket
			base.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				if recipient != 3 || sequence != server.ImportantPacketSequenced || related != nil {
					t.Errorf("unexpected queue arguments recipient=%d sequence=%d related=%p", recipient, sequence, related)
				}
				packets = append(packets, queuedPacket{Bytes: hex.EncodeToString(packet), Remove: remove})
				switch {
				case tc.Inventory == "publish-after-report" && netmsg.Op(packet[0]) == netmsg.MSG_REPORT_NPC:
					npc.InvFirstItem = armor
				case tc.Inventory == "truncate-after-weapon" && netmsg.Op(packet[0]) == netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP:
					weapon.InvNextItem = nil
				}
				return 0x1234
			}
			game.netSendReportNPCNative4D93A0(3, npc)
			if !reflect.DeepEqual(packets, tc.Packets) {
				t.Errorf("queued NPC packets = %+v, want original %+v", packets, tc.Packets)
			}
		})
	}
}

func TestHealthDeltaPacketNative4D8760DamageHealingAndDelay(t *testing.T) {
	obj := &server.Object{
		NetCode:     0x2345,
		DamageFrame: 100,
		HealthData:  &server.HealthData{Cur: 80, Max: 120},
	}
	cached := uint16(100)
	if _, ok := healthDeltaPacketNative4D8760(102, obj, &cached); ok || cached != 100 {
		t.Fatalf("two-frame report = sent:%t cache:%d, want false/100", ok, cached)
	}
	packet, ok := healthDeltaPacketNative4D8760(103, obj, &cached)
	if !ok {
		t.Fatal("damage report was not emitted after three frames")
	}
	if packet[0] != byte(netmsg.MSG_REPORT_HEALTH_DELTA) ||
		binary.LittleEndian.Uint16(packet[1:]) != 0x2345 ||
		int16(binary.LittleEndian.Uint16(packet[3:])) != -20 {
		t.Fatalf("damage packet = % x, want opcode/id/delta 66/0x2345/-20", packet)
	}
	if cached != 80 {
		t.Fatalf("damage cache = %d, want 80", cached)
	}

	obj.HealthData.Cur = 90
	if _, ok := healthDeltaPacketNative4D8760(104, obj, &cached); ok || cached != 90 {
		t.Fatalf("healing report = sent:%t cache:%d, want false/90", ok, cached)
	}
	if _, ok := healthDeltaPacketNative4D8760(105, obj, &cached); ok || cached != 90 {
		t.Fatalf("unchanged report = sent:%t cache:%d, want false/90", ok, cached)
	}
}

func TestUnitHealthSampleNative4D8760UsesRecipientCaches(t *testing.T) {
	monsterUpdate := new(server.MonsterUpdateData)
	monster := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(monsterUpdate)}
	monsterSample := unitHealthSampleNative4D8760(monster, 7)
	if monsterSample != &monsterUpdate.HealthSamples[7] {
		t.Fatalf("monster sample = %p, want %p", monsterSample, &monsterUpdate.HealthSamples[7])
	}

	playerUpdate := new(server.PlayerUpdateData)
	player := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(playerUpdate)}
	playerSample := unitHealthSampleNative4D8760(player, 9)
	if playerSample != &playerUpdate.HealthSamples[9] {
		t.Fatalf("player sample = %p, want %p", playerSample, &playerUpdate.HealthSamples[9])
	}

	generatorUpdate := new(server.MonsterGenUpdateData)
	generator := &server.Object{ObjClass: object.ClassMonsterGenerator, UpdateData: unsafe.Pointer(generatorUpdate)}
	generatorSample := unitHealthSampleNative4D8760(generator, 11)
	if generatorSample != &generatorUpdate.HealthSamples[11] {
		t.Fatalf("generator sample = %p, want %p", generatorSample, &generatorUpdate.HealthSamples[11])
	}
	if got := unitHealthSampleNative4D8760(player, 32); got != nil {
		t.Fatalf("out-of-range sample = %p, want nil", got)
	}
}

func TestReportUnitHealthDeltaNative4D8760SendsOriginalPacketMode(t *testing.T) {
	base := &server.Server{}
	base.SetFrame(50)
	var (
		recipient, remove, sequence int
		packet                      []byte
		related                     *server.Object
	)
	base.NetSendPacketXxx = func(gotRecipient int, gotPacket []byte, gotRelated *server.Object, gotRemove, gotSequence int) int {
		recipient, remove, sequence = gotRecipient, gotRemove, gotSequence
		packet = append(packet[:0], gotPacket...)
		related = gotRelated
		return 1
	}

	update := new(server.MonsterUpdateData)
	update.HealthSamples[4] = 70
	obj := &server.Object{
		ObjClass:    object.ClassMonster,
		NetCode:     0x3456,
		DamageFrame: 47,
		HealthData:  &server.HealthData{Cur: 55, Max: 100},
		UpdateData:  unsafe.Pointer(update),
	}
	(&Server{Server: base}).reportUnitHealthDeltaNative4D8760(4, obj)

	want := []byte{byte(netmsg.MSG_REPORT_HEALTH_DELTA), 0x56, 0x34, 0xf1, 0xff}
	if recipient != 4 || remove != 1 || sequence != 0 || related != nil || !reflect.DeepEqual(packet, want) {
		t.Fatalf("health report = recipient:%d packet:% x related:%p remove:%d sequence:%d; want 4/% x/nil/1/0",
			recipient, packet, related, remove, sequence, want)
	}
	if update.HealthSamples[4] != 55 {
		t.Fatalf("health cache = %d, want 55", update.HealthSamples[4])
	}
}

func TestMonsterGeneratorHealthDeltaNative4D8760UsesRecipientCache(t *testing.T) {
	base := &server.Server{}
	base.SetFrame(80)
	var packet []byte
	base.NetSendPacketXxx = func(_ int, gotPacket []byte, _ *server.Object, _, _ int) int {
		packet = append(packet[:0], gotPacket...)
		return 1
	}

	update := new(server.MonsterGenUpdateData)
	update.HealthSamples[6] = 90
	obj := &server.Object{
		ObjClass:    object.ClassSimple | object.ClassMonsterGenerator,
		NetCode:     0x4567,
		DamageFrame: 77,
		HealthData:  &server.HealthData{Cur: 72, Max: 100},
		UpdateData:  unsafe.Pointer(update),
	}
	(&Server{Server: base}).reportUnitHealthDeltaNative4D8760(6, obj)

	want := []byte{byte(netmsg.MSG_REPORT_HEALTH_DELTA), 0x67, 0x45, 0xee, 0xff}
	if !reflect.DeepEqual(packet, want) {
		t.Fatalf("generator health report = % x, want % x", packet, want)
	}
	if update.HealthSamples[6] != 72 {
		t.Fatalf("generator health cache = %d, want 72", update.HealthSamples[6])
	}
}

func TestComplexObjectVisualStateNative519410(t *testing.T) {
	data := []byte{48, 2, 0, 4, 0, 10, 0, 20, 0, 0x75, 9}
	state, ok := decodeComplexObjectVisualState519410(data)
	if !ok {
		t.Fatal("valid complex-object packet was rejected")
	}
	if state.Code != 2 || state.TypeID != 4 || state.X != 10 || state.Y != 20 || state.FacingIndex != 8 || state.AnimationIndex != 5 || state.FrameIndex != 9 {
		t.Fatalf("decoded state = %+v", state)
	}
	dr := &client.Drawable{AnimationFrame: 3, AnimationState: 4, AnimationStartFrame: 5}
	applyComplexObjectVisualState519410(dr, state, 100)
	if dr.LastNetworkUpdateFrame != 100 || dr.AnimationFrame != 9 || dr.PreviousAnimationFrame != 3 || dr.AnimationDirection != 8 || dr.AnimationState != 5 || dr.AnimationStartFrame != 100 {
		t.Fatalf("drawable state was not applied through native fields: %+v", dr)
	}
	if _, ok := decodeSimpleObjectVisualState519410(data[:8]); ok {
		t.Fatal("short simple-object packet was accepted")
	}
	if _, ok := decodeComplexObjectVisualState519410(data[:10]); ok {
		t.Fatal("short complex-object packet was accepted")
	}
}

func TestObjectEnchantVisualStateNative48EA70(t *testing.T) {
	state, ok := decodeObjectEnchantVisualState48EA70([]byte{90, 0x34, 0x92, 0x00, 0x80, 0x00, 0x00})
	if !ok || state.Code != 0x9234 || state.Buffs != 0x8000 {
		t.Fatalf("decoded enchant state = %+v, ok=%t", state, ok)
	}
	if _, ok := decodeObjectEnchantVisualState48EA70(make([]byte, 6)); ok {
		t.Fatal("short enchant packet was accepted")
	}

	dr := &client.Drawable{Buffs: 1 << server.ENCHANT_LIGHT, LightIntensity: 200}
	if !applyObjectEnchantVisualState48EA70(dr, 0, nil, 0, 37.5) {
		t.Fatal("removed light enchant did not restore the thing intensity")
	}
	if dr.Buffs != 0 || dr.LightIntensity != 37.5 {
		t.Fatalf("drawable enchant/light state = %#x/%v", dr.Buffs, dr.LightIntensity)
	}
	dr.Buffs = 1 << server.ENCHANT_LIGHT
	dr.LightIntensity = 200
	if applyObjectEnchantVisualState48EA70(dr, 0, dr, 8, 10) || dr.LightIntensity != 200 {
		t.Fatal("local item-light override did not preserve enchanted intensity")
	}
}

func TestPlayerMapTracksObjectNative519410CircularList(t *testing.T) {
	s := server.New(nil, nil, strMan)
	t.Cleanup(s.Close)
	want := &server.Object{}
	first := &server.MinimapItem{Object: &server.Object{}}
	second := &server.MinimapItem{Object: want}
	first.Next = second
	second.Next = first
	s.Players.ByIndRaw(31).MinimapTrackHead = first
	if !s.Players.PlayerMinimapTracksObject_4173D0(31, want) {
		t.Fatal("tracked object was not found")
	}
	if s.Players.PlayerMinimapTracksObject_4173D0(31, &server.Object{}) {
		t.Fatal("untracked object was found")
	}
	if got := s.Players.MinimapTrackedObjectCount_417270(31); got != 2 {
		t.Fatalf("tracked count = %d, want 2", got)
	}
	if s.Players.MinimapTrackedObjectCount_417270(0) != 0 {
		t.Fatal("empty tracked list has a nonzero count")
	}
}

func TestOrdinaryObjectDispatchTracksByOriginalPlayerSlot_4173F8(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strMan)}
	t.Cleanup(s.Server.Close)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	if s.Walls.Init() == 0 {
		t.Fatal("initialize empty wall grid")
	}
	t.Cleanup(s.Walls.Free)

	const recipientIndex = 3
	const recipientBit = 1 << recipientIndex
	unit := &server.Object{
		ObjClass:        object.ClassSimple,
		TypeInd:         37,
		NetCode:         0x2345,
		PendingSyncMask: recipientBit,
		WorldPosition:   types.Ptf(80, 80),
	}
	track := &server.MinimapItem{Object: unit}
	track.Next = track
	s.Players.ByIndRaw(recipientIndex).MinimapTrackHead = track
	// 004173F8 reads the list from the indexed slot. The update record
	// supplies a separate player record for the ray's camera position.
	viewPlayer := &server.Player{PlayerInd: recipientIndex, ViewCenterPos: types.Ptf(-1000, 64)}
	update := &server.PlayerUpdateData{Player: viewPlayer}
	recipient := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}

	if !s.sendWorldObjectToPlayer_519410(recipient, unit) {
		t.Fatal("indexed minimap target was omitted from the ordinary send queue")
	}
	want := []byte{47, 0x45, 0x23, 37, 0, 80, 0, 80, 0}
	if got := s.NetList.CopyPacketsB(recipientIndex); !reflect.DeepEqual(got, want) {
		t.Fatalf("simple object packet = % x, want % x", got, want)
	}
	if unit.KnownPlayerMask != recipientBit || unit.PendingSyncMask != 0 {
		t.Fatalf("seen/pending masks = %#x/%#x", unit.KnownPlayerMask, unit.PendingSyncMask)
	}
}

func TestNetTrackedObjectRefreshDueNative519710(t *testing.T) {
	if server.TrackedRefreshDue519710(100, 80, 0) {
		t.Fatal("zero tracked objects requested a refresh")
	}
	if !server.TrackedRefreshDue519710(100, 80, 4) {
		t.Fatal("elapsed refresh window was not detected")
	}
	if server.TrackedRefreshDue519710(95, 80, 4) {
		t.Fatal("the strict GAME.EXE time comparison became inclusive")
	}
	if !server.TrackedRefreshDue519710(1, 1, 61) {
		t.Fatal("more than sixty tracked objects did not force a refresh")
	}
}

func TestOrdinaryTrackedRefreshCountsOriginalPlayerSlot519710(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strMan)}
	t.Cleanup(s.Server.Close)
	ring := func(count int) *server.MinimapItem {
		if count == 0 {
			return nil
		}
		items := make([]server.MinimapItem, count)
		for i := range items {
			items[i].Next = &items[(i+1)%count]
		}
		return &items[0]
	}
	for _, tc := range []struct {
		name       string
		index      uint8
		registered int
		view       int
		last       uint32
		frame      uint32
		due        bool
	}{
		{"registered-list-only", 31, 4, 0, 80, 96, true},
		{"view-list-only", 31, 0, 4, 80, 96, false},
		{"registered-count-at-limit", 31, 2, 4, 80, 110, false},
		{"registered-count-after-limit", 31, 2, 1, 80, 111, true},
		{"registered-count-above-sixty", 31, 61, 1, 80, 80, true},
		{"wrapped-frame", 31, 30, 0, 0xfffffffe, 1, true},
		{"out-of-range", 32, 0, 61, 80, 145, false},
		{"last-byte-out-of-range", 255, 0, 61, 80, 145, false},
		{"first-slot", 0, 2, 0, 0, 31, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if slot := s.Players.ByIndRaw(ntype.PlayerInd(tc.index)); slot != nil {
				slot.MinimapTrackHead = ring(tc.registered)
			}
			view := &server.Player{PlayerInd: tc.index, MinimapTrackHead: ring(tc.view)}
			update := &server.PlayerUpdateData{Player: view, LastTrackedObjectRefreshFrame: tc.last}
			s.SetFrame(tc.frame)
			if got := s.netTrackedObjectRefreshDueNative519710(update); got != tc.due {
				t.Fatalf("tracked refresh due = %v, want %v for slot count %d and view count %d", got, tc.due, tc.registered, tc.view)
			}
		})
	}
}
