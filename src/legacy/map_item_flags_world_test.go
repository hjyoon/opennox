package legacy

import (
	"bytes"
	"io"
	"log/slog"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestMapChangeReadsItemFlagsFromThePlayersWorld(t *testing.T) {
	active, owner := mapItemFlagTestWorlds(t)
	activeRestore, ownerRestore := SoloMapRestoreInWorld(active), SoloMapRestoreInWorld(owner)
	previousRestore := *activeRestore
	t.Cleanup(func() { *activeRestore = previousRestore })
	SetQuestDefaultItemFlagsInWorld_4CFDF0(active, 0x2)
	SetQuestDefaultItemFlagsInWorld_4CFDF0(owner, 0x8)
	player := owner.Players.ResetInd(0)
	owner.SetFrame(93)
	update := &server.PlayerUpdateData{Player: player}
	player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	activePlayer := active.Players.ResetInd(0)
	activePlayer.PlayerUnit = &server.Object{StateFrame: 17}
	activePlayer.DefaultItemsInitialized = 1
	for _, keep := range []int32{0, 1} {
		calls := 0
		restoring := keep == 0
		activeRestore.Pending_751F44 = int32(bool2int(!restoring))
		ownerRestore.Pending_751F44 = activeRestore.Pending_751F44
		player.DefaultItemsInitialized = 1
		rt := PlayerMapChangeRuntime4D22B0{
			Frame: owner.Frame,
			SetPlayerState: func(unit *server.Object, state server.PlayerState) bool {
				if unit != player.PlayerUnit || state != server.PlayerStateIdle {
					t.Fatal("map handoff reset the wrong player")
				}
				// The previous call can update the destination before the game reads the flag.
				SetQuestDefaultItemFlagsInWorld_4CFDF0(owner, keep<<1)
				ownerRestore.Pending_751F44 = int32(bool2int(restoring))
				return true
			},
			MakeDefaultItems: func(unit *server.Object, restoreStats, kept int32) uint8 {
				calls++
				if unit != player.PlayerUnit || kept != keep || player.DefaultItemsInitialized != 0 {
					t.Errorf("map handoff kept gear = %d, want %d after resetting the correct slot", kept, keep)
				}
				if restoreStats != int32(bool2int(!restoring)) {
					t.Errorf("restore stats = %d with a pending saved map of %t", restoreStats, restoring)
				}
				return 0
			},
		}
		ResetPlayersForMapChangeInWorld_4D22B0(owner, rt)
		if calls != 1 || player.PlayerUnit.StateFrame != 93 || activePlayer.PlayerUnit.StateFrame != 17 || activePlayer.DefaultItemsInitialized != 1 {
			t.Errorf("handoff called %d times, owning frame %d, active frame %d", calls, player.PlayerUnit.StateFrame, activePlayer.PlayerUnit.StateFrame)
		}
		if got := QuestDefaultItemFlags_4CFE00(); got != 0x2 {
			t.Errorf("active item flags changed to %#x", uint32(got))
		}
	}
}

func TestQuestDefaultItemsUseThePlayersWorld(t *testing.T) {
	active, owner := mapItemFlagTestWorlds(t)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameHost)
	dataDir := datapath.Data()
	t.Cleanup(func() { datapath.SetData(dataDir) })
	datapath.SetData(t.TempDir())
	var encoded bytes.Buffer
	file, err := crypt.NewWriter(&encoded, crypt.ModifierBin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("ENCHANTMENT\nUserColor1\nCOLOR = 1 2 3;\nEND\nEND\n")); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(datapath.Data("modifier.bin"), encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := owner.Modif.LoadModifierDefinitions_412930("modifier.bin"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Modif.FreeModifierDefinitions_413060)
	owner.FreeObjectTypes()
	t.Cleanup(owner.FreeObjectTypes)
	for _, name := range []string{"Sword", "Longsword", "WoodenShield", "StreetShirt", "StreetPants", "StreetSneakers", "StaffWooden", "WizardRobe"} {
		if err := owner.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	owner.InitializeArmorTypeTable_415AB0()
	owner.InitializeWeaponTypeTable_4157C0()
	if !owner.Objs.Init(4) {
		t.Fatal("initialize object pool")
	}
	t.Cleanup(owner.Objs.FreeObjects)
	owner.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
	player := owner.Players.ResetInd(0)
	player.ArmorEquip = 0x405
	update := &server.PlayerUpdateData{Player: player}
	unit := &server.Object{
		ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update),
		HealthData: &server.HealthData{Cur: 30},
	}
	player.PlayerUnit = unit
	SetQuestDefaultItemFlagsInWorld_4CFDF0(active, 0x2)
	for _, tt := range []struct {
		flags int32
		want  []string
	}{
		{0x2, []string{"Sword"}},
		{math.MinInt32, []string{"Longsword", "WoodenShield"}},
	} {
		SetQuestDefaultItemFlagsInWorld_4CFDF0(owner, tt.flags)
		player.DefaultItemsInitialized = 0
		var got []string
		MakePlayerDefaultItemsInWorld_4EF7D0(&mapgenWallTestServer{srv: owner}, unit, 0, 0, PlayerDefaultItemActions4EF7D0{
			CancelAbilities: func(*server.Object) {},
			SetPlayerState:  func(*server.Object, server.PlayerState) {},
			PlaceInventory: func(recipient, item *server.Object, _, _ int32) bool {
				if recipient != unit || item.Server() != owner {
					t.Fatal("default weapon was allocated for the wrong world")
				}
				got = append(got, owner.Types.ByInd(int(item.TypeInd)).ID())
				return true
			},
		})
		if !slices.Equal(got, tt.want) {
			t.Errorf("item flags %#x gave %v, want %v", uint32(tt.flags), got, tt.want)
		}
	}
}

func mapItemFlagTestWorlds(t *testing.T) (active, owner *server.Server) {
	t.Helper()
	InitBlobData()
	previousServer, previousGame, previousFlags := GetServer, noxflags.GetGame(), QuestDefaultItemFlags_4CFE00()
	t.Cleanup(func() {
		GetServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousGame)
		SetQuestDefaultItemFlags_4CFDF0(int(previousFlags))
	})
	noxflags.ResetGame()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	active, owner = server.New(log, nil, strman.New()), server.New(log, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	GetServer = func() Server { return &mapgenWallTestServer{srv: active} }
	return active, owner
}
