package legacy

import (
	"bytes"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

type alternatePickupTestClient struct {
	Client
	item *client.Drawable
}

func (c alternatePickupTestClient) NewDrawableForThing_45A240(index int) *client.Drawable {
	if index == int(c.item.TypeIDVal) {
		return c.item
	}
	return nil
}

type alternatePickupTestServer struct {
	Server
	core *server.Server
}

func (s alternatePickupTestServer) S() *server.Server { return s.core }

func TestInventoryAlternateHammerRejectionRestoresWeaponAndShield(t *testing.T) {
	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.NetList.Init()
	t.Cleanup(srv.NetList.Free)
	srv.FreeObjectTypes()
	for _, name := range []string{"WarHammer", "Longsword"} {
		if err := srv.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}

	oldGrid, oldEquipment, oldHands := *inventoryGrid, inventoryOwner.equipped, inventoryAlternateHands
	oldStorage := *clientItemStorageNative
	oldDequip, oldClient, oldServer, oldFlags := weaponAwaitingDequip_6D7BF0, GetClient, GetServer, noxflags.GetGame()
	oldConsole, oldFrame, oldFPS, oldMessageMemory := GetConsole, gameFrameHook, gameFPSHook, centerMessageMemory
	oldColumn, oldRow, oldDraggingEquipped := legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C, legacyWords.inventoryDraggingEquippedItem_6D4A94
	t.Cleanup(func() {
		*inventoryGrid, inventoryOwner.equipped, inventoryAlternateHands = oldGrid, oldEquipment, oldHands
		*clientItemStorageNative = oldStorage
		weaponAwaitingDequip_6D7BF0, GetClient, GetServer = oldDequip, oldClient, oldServer
		GetConsole, gameFrameHook, gameFPSHook, centerMessageMemory = oldConsole, oldFrame, oldFPS, oldMessageMemory
		legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C, legacyWords.inventoryDraggingEquippedItem_6D4A94 = oldColumn, oldRow, oldDraggingEquipped
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	noxflags.SetGame(noxflags.GameHost)
	srv.InitializeWeaponTypeTable_4157C0()
	clear(inventoryGrid[:])
	inventoryOwner.equipped = [9]*client.Drawable{}
	clientItemStorageNative.secondarySelected = 0
	weaponAwaitingDequip_6D7BF0, inventoryAlternateHands.pending = nil, nil
	clearInventoryAlternateShield()
	GetServer = func() Server { return alternatePickupTestServer{core: srv} }
	con := console.New(console.NewMultiPrinter())
	GetConsole = func() *console.Console { return con }
	gameFrameHook = func() uint32 { return 1 }
	gameFPSHook = func() uint32 { return 30 }
	var messages [3 * 644]byte
	centerMessageMemory = func(_, offset uintptr) unsafe.Pointer {
		return unsafe.Pointer(&messages[offset-823804])
	}

	weapon := saveInventoryCell(0, 0)
	weapon.drawable = &client.Drawable{
		NetCode32: 12, TypeIDVal: uint32(srv.Types.IndByID("Longsword")), ObjClass: object.ClassWeapon,
	}
	weapon.codes[0], weapon.count = 12, 1
	shield := saveInventoryCell(0, 1)
	shield.drawable = &client.Drawable{NetCode32: 13, ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorShield)}
	shield.codes[0], shield.count = 13, 1
	hammer := &client.Drawable{
		NetCode32: 14, TypeIDVal: uint32(srv.Types.IndByID("WarHammer")),
		ObjClass: object.ClassWeapon, ObjSubClass: object.SubClass(object.WeaponHammer),
	}
	GetClient = func() Client { return alternatePickupTestClient{item: hammer} }
	if !inventoryAlternateWeaponBlocksShield(hammer) {
		t.Fatal("fixture must use the two-handed WarHammer")
	}
	setInventoryAlternate(weapon)
	selectInventoryAlternateShield(shield.codes[0])
	if inventoryAlternateWeaponDrawable() != weapon.drawable || InventoryAlternateShieldDrawable() != shield.drawable {
		t.Fatal("fixture must start with a one-handed weapon and shield selected together")
	}
	legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C = 2, 0
	legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
	srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0)

	const requiredStrength = 70
	player := new(server.Player)
	hammerObject := &server.Object{NetCode: hammer.NetCode32, TypeInd: uint16(hammer.TypeIDVal), ObjClass: object.ClassWeapon}
	host := &server.Object{
		ObjClass:     object.ClassPlayer,
		UpdateData:   unsafe.Pointer(&server.PlayerUpdateData{Player: player}),
		InvFirstItem: hammerObject,
	}
	srv.Players.SetHost(player, host)
	srv.Modif.WeaponDefinitions_611C64 = &server.Modifier{TypeInd: hammer.TypeIDVal, RequiredStrength: requiredStrength}
	player.Info().SetStrength(requiredStrength - 1)
	if !clientInventoryReleaseOnAlternate(hammer) || inventoryAlternateWeaponDrawable() != weapon.drawable || InventoryAlternateShieldDrawable() != shield.drawable {
		t.Fatal("dropping the under-strength hammer changed the alternate weapon or shield before the host response")
	}
	if got := srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); len(got) != 0 {
		t.Fatalf("under-strength hammer queued a replacement: %x", got)
	}
	hammerCell := saveInventoryCell(0, 2)
	if hammerCell.count != 1 || hammerCell.codes[0] != hammer.NetCode32 || hammerCell.alternate != 0 {
		t.Fatal("rejected hammer must return to its inventory cell")
	}

	t.Run("joining a host", func(t *testing.T) {
		remotePlayer := new(server.Player)
		remotePlayer.Info().SetStrength(requiredStrength - 1)
		oldPlayer := LocalClientPlayer_853BB0()
		SetLocalClientPlayer_853BB0(remotePlayer)
		noxflags.UnsetGame(noxflags.GameHost)
		t.Cleanup(func() {
			SetLocalClientPlayer_853BB0(oldPlayer)
			noxflags.SetGame(noxflags.GameHost)
		})
		previousQueue := importantQueue
		if previousQueue.pool == nil {
			handles.Init()
			t.Cleanup(handles.Release)
		}
		t.Cleanup(func() {
			for importantQueue.first != previousQueue.first {
				removeImportantPacket_4E4FC0(importantQueue.first)
			}
			if importantQueue.pool != previousQueue.pool {
				alloc.AsClass(importantQueue.pool).Free()
				setImportantAllocClassC(previousQueue.pool)
				setImportantCapacityC(previousQueue.capacity)
			}
		})
		for range 2 {
			*hammerCell = inventoryCell{}
			if !clientInventoryReleaseOnAlternate(hammer) || inventoryAlternateWeaponDrawable() != weapon.drawable || InventoryAlternateShieldDrawable() != shield.drawable {
				t.Fatal("dropping an under-strength hammer must preserve both alternate items while joined to a host")
			}
			if importantQueue.first != previousQueue.first {
				t.Fatal("under-strength hammer queued a remote replacement")
			}
			if hammerCell.count != 1 || hammerCell.codes[0] != hammer.NetCode32 || hammerCell.alternate != 0 {
				t.Fatal("rejected hammer must return to its inventory cell")
			}
		}
		remotePlayer.Info().SetStrength(requiredStrength)
		*hammerCell = inventoryCell{}
		if !clientInventoryReleaseOnAlternate(hammer) || inventoryAlternateWeaponDrawable() != hammer || InventoryAlternateShieldDrawable() != nil {
			t.Fatal("dropping a usable hammer must select the hammer alone")
		}
		packet := importantQueue.first
		if packet == previousQueue.first || !bytes.Equal(packet.payload[:packet.payloadSize], []byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 14, 0}) {
			t.Fatal("usable hammer did not queue a remote selection")
		}
		// The actual host can still reject the request after its stats report.
		clientInventoryReportPacket(netmsg.MSG_REPORT_SECONDARY_WEAPON, []byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 0, 0, 1})
		if inventoryAlternateWeaponDrawable() != weapon.drawable || InventoryAlternateShieldDrawable() != shield.drawable {
			t.Fatal("remote rejection must restore both alternate items")
		}
	})
	if t.Failed() {
		return
	}

	// Starting the next drag removes the inventory entry until release.
	*hammerCell = inventoryCell{}
	player.Info().SetStrength(requiredStrength)

	if !clientInventoryReleaseOnAlternate(hammer) || inventoryAlternateWeaponDrawable() != hammer {
		t.Fatal("drag at the required strength did not select the hammer")
	}
	if InventoryAlternateShieldDrawable() != nil {
		t.Fatal("a two-handed hammer selection should not show a shield")
	}
	if got := srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, []byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 14, 0}) {
		t.Fatalf("hammer at the required strength queued %x, want a secondary-weapon selection", got)
	}
	// A host can still reject a request if strength changes before validation.
	packet := []byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 0, 0, 1}
	if got := clientInventoryReportPacket(netmsg.MSG_REPORT_SECONDARY_WEAPON, packet); got != len(packet) {
		t.Fatalf("rejection packet consumed %d bytes", got)
	}
	if inventoryAlternateWeaponDrawable() != weapon.drawable || InventoryAlternateShieldDrawable() != shield.drawable {
		t.Fatalf("rejected hammer restored weapon=%v shield=%v, want both",
			inventoryAlternateWeaponDrawable() == weapon.drawable, InventoryAlternateShieldDrawable() == shield.drawable)
	}
	if cell := saveInventoryCell(0, 2); cell.count != 1 || cell.codes[0] != 14 || cell.alternate != 0 {
		t.Fatal("rejected hammer must remain in inventory without the alternate marker")
	}
}

func TestInventoryPickupFillsEmptyAlternateHandsAfterSwap(t *testing.T) {
	hammer, freeHammer := alloc.New(client.Drawable{})
	t.Cleanup(freeHammer)
	*hammer = client.Drawable{
		TypeIDVal: 302, ObjClass: object.ClassWeapon, ObjSubClass: object.SubClass(object.WeaponHammer),
	}
	weapon, freeWeapon := alloc.New(client.Drawable{})
	t.Cleanup(freeWeapon)
	*weapon = client.Drawable{NetCode32: 12, ObjClass: object.ClassWeapon}
	shield, freeShield := alloc.New(client.Drawable{})
	t.Cleanup(freeShield)
	*shield = client.Drawable{NetCode32: 13, ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorShield)}
	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.NetList.Init()
	t.Cleanup(srv.NetList.Free)

	oldGrid, oldEquipment, oldHands := *inventoryGrid, inventoryOwner.equipped, inventoryAlternateHands
	oldSelected, oldPrevious := clientItemStorageNative.secondarySelected, clientItemStorageNative.secondaryPrevious
	oldDequip, oldClient, oldServer, oldFlags := weaponAwaitingDequip_6D7BF0, GetClient, GetServer, noxflags.GetGame()
	t.Cleanup(func() {
		*inventoryGrid, inventoryOwner.equipped, inventoryAlternateHands = oldGrid, oldEquipment, oldHands
		clientItemStorageNative.secondarySelected, clientItemStorageNative.secondaryPrevious = oldSelected, oldPrevious
		weaponAwaitingDequip_6D7BF0, GetClient, GetServer = oldDequip, oldClient, oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	clear(inventoryGrid[:])
	inventoryOwner.equipped = [9]*client.Drawable{7: weapon, 8: shield}
	clientItemStorageNative.secondarySelected = 0
	weaponAwaitingDequip_6D7BF0, inventoryAlternateHands.pending = nil, nil
	clearInventoryAlternateShield()
	inventoryAlternateHands.shieldSelected = true
	inventoryAlternateHands.emptyWeapon = true
	GetClient = func() Client { return alternatePickupTestClient{item: hammer} }
	GetServer = func() Server { return alternatePickupTestServer{core: srv} }
	noxflags.SetGame(noxflags.GameHost)

	const hammerCode = 499
	if !insertNewInventoryPickup_4617C0(hammerCode, hammer.TypeIDVal, &itemAmountAttributes{}, nil) {
		t.Fatal("failed to insert picked-up hammer")
	}
	if cell := savedAlternateWeaponCell(); cell == nil || cell.drawable != hammer || cell.codes[0] != hammerCode || cell.alternate == 0 {
		t.Fatal("picked-up hammer was not selected as the alternate weapon")
	}
	if inventoryAlternateHands.shieldSelected || inventoryAlternateHands.emptyWeapon {
		t.Fatal("selected alternate retained empty-hand state")
	}
	if inventoryOwner.equipped[7] != weapon || inventoryOwner.equipped[8] != shield {
		t.Fatal("picking up the alternate weapon changed the equipped weapon or shield")
	}
	if got := srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, []byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 0xf3, 0x01}) {
		t.Fatalf("secondary weapon packet = %x, want code %d", got, hammerCode)
	}
}

func TestInventoryAlternateHandsWaitsForWeaponBeforeChangingShield(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{18, 31},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 18 || done {
		t.Fatalf("first request = %v %d done=%t, want equip weapon 18", op, code, done)
	}
	if op, code, done := swap.next(swap.previous, start.Add(time.Second)); op != 0 || code != 0 || done {
		t.Fatalf("request while waiting for weapon = %v %d done=%t", op, code, done)
	}
	current := inventoryHandCodes{18, 30}
	if op, code, done := swap.next(current, start.Add(time.Second)); op != netmsg.MSG_TRY_EQUIP || code != 31 || done {
		t.Fatalf("second request = %v %d done=%t, want equip shield 31", op, code, done)
	}
	if op, code, done := swap.next(current, start.Add(4*time.Second)); op != 0 || code != 0 || !done {
		t.Fatalf("rejected shield request should expire: %v %d done=%t", op, code, done)
	}
	if !swap.changed(inventoryWeaponHand, current) || swap.changed(inventoryShieldHand, current) {
		t.Fatal("only the confirmed weapon change can replace an alternate item")
	}
}

func TestInventoryAlternateHandsCanReturnToEmptyShieldHand(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{17, 0},
		selected: [inventoryHandCount]bool{false, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_DEQUIP || code != 30 || done {
		t.Fatalf("shield-only request = %v %d done=%t, want dequip shield 30", op, code, done)
	}
	if op, code, done := swap.next(swap.target, start); op != 0 || code != 0 || !done {
		t.Fatalf("after shield report = %v %d done=%t", op, code, done)
	}
	if swap.changed(inventoryWeaponHand, swap.target) || !swap.changed(inventoryShieldHand, swap.target) {
		t.Fatal("the main weapon should stay in hand during a shield-only switch")
	}
}

func TestInventoryAlternateHandsKeepSharedShieldEquipped(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{18, 30},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 18 || done {
		t.Fatalf("first request = %v %d done=%t, want equip weapon 18", op, code, done)
	}
	if op, code, done := swap.next(swap.target, start); op != 0 || code != 0 || !done {
		t.Fatalf("after weapon report = %v %d done=%t, want no request for the shared shield", op, code, done)
	}
	if !swap.changed(inventoryWeaponHand, swap.target) || swap.changed(inventoryShieldHand, swap.target) {
		t.Fatal("the shared shield should stay assigned to the alternate slot")
	}
}

func TestInventoryAlternateHandsKeepSharedWeaponEquipped(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{17, 31},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 31 || done {
		t.Fatalf("first request = %v %d done=%t, want equip shield 31", op, code, done)
	}
	if op, code, done := swap.next(swap.target, start); op != 0 || code != 0 || !done {
		t.Fatalf("after shield report = %v %d done=%t, want no request for the shared weapon", op, code, done)
	}
	if swap.changed(inventoryWeaponHand, swap.target) || !swap.changed(inventoryShieldHand, swap.target) {
		t.Fatal("the shared weapon should stay assigned to the alternate slot")
	}
}

func TestInventoryAlternateHandsKeepsWeaponUntilShieldIsAccepted(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 0}, target: inventoryHandCodes{0, 30},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 30 || done {
		t.Fatalf("first request = %v %d done=%t, want equip shield 30 without dequipping the weapon", op, code, done)
	}
	if op, code, done := swap.next(swap.previous, start.Add(time.Second)); op != 0 || code != 0 || done {
		t.Fatalf("request while waiting for shield = %v %d done=%t", op, code, done)
	}
	if op, code, done := swap.next(swap.previous, start.Add(4*time.Second)); op != 0 || code != 0 || !done {
		t.Fatalf("rejected shield must leave the weapon in hand: %v %d done=%t", op, code, done)
	}
	if swap.changed(inventoryWeaponHand, swap.previous) || swap.changed(inventoryShieldHand, swap.previous) {
		t.Fatal("a rejected shield should not change either hand or the alternate slot")
	}
}
