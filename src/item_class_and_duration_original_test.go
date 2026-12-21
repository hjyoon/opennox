package opennox

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type originalItemClassCase struct {
	Name                          string
	Flags, Subclass, TypeIndex    uint32
	Target, LocalDrawable, Player bool
	GlyphAvailable                bool
	SeedPickup, SeedAccess        uint32
	AfterPickup                   uint32
	Mask                          byte
	PickupResults, ServerResults  []byte
}

type originalDurationMatchCase struct {
	Name          string
	Spell, Caster uint32
	Records       [][4]uint32
	Result        int32
}

func TestItemClassAndDurationPredicatesAgainstGAMEEXE(t *testing.T) {
	const isolated = "OPENNOX_TEST_ITEM_CLASS_AND_DURATION"
	if os.Getenv(isolated) != "1" {
		child := exec.Command(os.Args[0], "-test.run=^TestItemClassAndDurationPredicatesAgainstGAMEEXE$", "-test.count=1")
		child.Env = append(os.Environ(), isolated+"=1")
		if output, err := child.CombinedOutput(); err != nil {
			t.Fatalf("isolated item class and duration predicates: %v\n%s", err, output)
		}
		return
	}
	data, err := os.ReadFile("testdata/item_class_and_duration_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		ExecutableSHA256                    string
		WeaponDefinitions, ArmorDefinitions [][2]uint32
		Pickup                              []originalItemClassCase
		Duration                            []originalDurationMatchCase
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(reference.Pickup) != 16 || len(reference.Duration) != 99 {
		t.Fatal("unexpected GAME.EXE reference")
	}

	legacy.InitBlobData()
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	noxServer = &Server{Server: world}
	bindDefinitions := func(data [][2]uint32) *server.Modifier {
		var head *server.Modifier
		for i := len(data) - 1; i >= 0; i-- {
			head = &server.Modifier{TypeInd: data[i][0], AllowedClassMask: byte(data[i][1]), Next: head}
		}
		return head
	}
	world.Modif.WeaponDefinitions_611C64 = bindDefinitions(reference.WeaponDefinitions)
	world.Modif.ArmorDefinitions_611C6C = bindDefinitions(reference.ArmorDefinitions)

	for _, tc := range reference.Pickup {
		t.Run(tc.Name, func(t *testing.T) {
			checkOriginalItemClass(t, tc)
		})
	}
	for _, tc := range reference.Duration {
		t.Run(tc.Name, func(t *testing.T) {
			checkOriginalDurationMatch(t, tc)
		})
	}
}

func checkOriginalItemClass(t *testing.T, tc originalItemClassCase) {
	t.Helper()
	if len(tc.PickupResults) != 256 || len(tc.ServerResults) != 256 {
		t.Fatal("incomplete class-byte sequence")
	}
	front := &client.Client{}
	noxClient = &Client{Client: front}
	front.Things.Nox_things_free_44C580_B()
	t.Cleanup(front.Things.Nox_things_free_44C580_B)
	if tc.GlyphAvailable {
		payload, _ := alloc.CloneSlice([]byte{5, 'G', 'l', 'y', 'p', 'h', 0})
		file := binfile.NewMemFile(unsafe.Pointer(&payload[0]), len(payload))
		err := front.Things.ReadType(file, nil)
		file.Free()
		if err != nil || front.Things.IndByID("Glyph") != 1 {
			t.Fatalf("load Glyph at original fixture index 1: %v", err)
		}
	}
	target := &client.Drawable{TypeIDVal: tc.TypeIndex,
		ObjClass: object.Class(tc.Flags), ObjSubClass: object.SubClass(tc.Subclass)}
	item := &server.Object{TypeInd: uint16(tc.TypeIndex), ObjClass: target.ObjClass, ObjSubClass: target.ObjSubClass}
	if got := itemAllowedClassMask_57B370(item.ObjClass, item.ObjSubClass, int(int32(tc.TypeIndex))); got != tc.Mask {
		t.Errorf("allowed class mask %#x, want %#x", got, tc.Mask)
	}
	if !tc.Target {
		target = nil
	}
	localDrawable := memmap.PtrPtr(0x852978, 0x852980-0x852978)
	localPlayer := new(server.Player)
	*localDrawable = nil
	if tc.LocalDrawable {
		*localDrawable = unsafe.Pointer(new(client.Drawable))
	}
	legacy.SetLocalClientPlayer_853BB0(nil)
	if tc.Player {
		legacy.SetLocalClientPlayer_853BB0(localPlayer)
	}
	t.Cleanup(func() {
		*localDrawable = nil
		legacy.SetLocalClientPlayer_853BB0(nil)
	})
	pickupCache := memmap.PtrUint32(0x5D4594, 0x83C87C-0x5D4594)
	accessCache := memmap.PtrUint32(0x5D4594, 0x83C878-0x5D4594)
	for index, want := range tc.PickupResults {
		class := player.Class(index)
		localPlayer.Info().SetPlayerClass(class)
		*pickupCache, *accessCache = tc.SeedPickup, tc.SeedAccess
		if got := legacy.CanShowPickupCursor_57B450(target); got != (want == 1) {
			t.Fatalf("pickup cursor class %d = %t, want %t", index, got, want == 1)
		}
		if *pickupCache != tc.AfterPickup || *accessCache != tc.SeedAccess {
			t.Fatalf("glyph caches after pickup class %d = %#x, %#x; want %#x, %#x",
				index, *pickupCache, *accessCache, tc.AfterPickup, tc.SeedAccess)
		}
		if got := playerClassCanUseItem_57B3D0(item, class); got != (tc.ServerResults[index] == 1) {
			t.Fatalf("ordinary equipment class %d = %t, want %t", index, got, tc.ServerResults[index] == 1)
		}
	}
	if tc.Name == "mana potion" {
		legacy.CheatEquipAll(true)
		t.Cleanup(func() { legacy.CheatEquipAll(false) })
		localPlayer.Info().SetPlayerClass(player.Warrior)
		if !legacy.CanShowPickupCursor_57B450(target) {
			t.Fatal("equip.all no longer overrides the pickup cursor class mask")
		}
		target.TypeIDVal = 1
		if legacy.CanShowPickupCursor_57B450(target) {
			t.Fatal("equip.all bypassed the non-wizard glyph check")
		}
	}
}

func checkOriginalDurationMatch(t *testing.T, tc originalDurationMatchCase) {
	t.Helper()
	casters := [3]*server.Object{nil, new(server.Object), new(server.Object)}
	records := make([]server.DurSpell, len(tc.Records))
	var list server.SpellsDuration
	for i, row := range tc.Records {
		record := &records[i]
		record.Spell, record.Caster = row[0], casters[row[1]]
		record.GlyphCastMode, record.StateFlags = row[2], row[3]
		if i+1 < len(records) {
			record.Next = &records[i+1]
		}
	}
	if len(records) != 0 {
		list.ListHead_753954 = &records[0]
	}
	before := slices.Clone(records)
	if got := list.SpellDurationDuplicate4FEE50(int32(tc.Spell), casters[tc.Caster]); got != tc.Result {
		t.Errorf("active duration match = %d, want %d", got, tc.Result)
	}
	if !slices.Equal(records, before) {
		t.Fatal("duration lookup modified a record")
	}
}
