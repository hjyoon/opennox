package opennox

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapChangePlayerResetReadsTheWorldsLiveQuestAndCoopFlags(t *testing.T) {
	consoleCommandTestFlags(t)
	oldServer := noxServer
	t.Cleanup(func() { noxServer = oldServer })
	active, loading := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(loading.Close)
	noxServer = active
	t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))

	for _, tc := range []struct {
		name                                               string
		quest, coopTeam, accepted, keep, saved, eliminated bool
	}{
		{name: "Quest enables the secret rollover during trade cancellation", quest: true, accepted: true},
		{name: "CoopTeam skips default equipment after a successful state change", coopTeam: true, accepted: true},
		{name: "a rejected idle change still grants default equipment in CoopTeam", quest: true, coopTeam: true, keep: true, saved: true},
		{name: "the returning observer unlocks the replacement unit", accepted: true, keep: true, eliminated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
			if !tc.quest {
				active.GameFlags.Flags_5D53A4 |= noxflags.GameModeQuest
			}
			if !tc.coopTeam {
				active.GameFlags.Flags_5D53A4 |= noxflags.GameModeCoopTeam
			}
			activeFlags := active.GameFlags.Flags_5D53A4
			loading.GameFlags.Flags_5D53A4 = activeFlags
			legacy.SetQuestDefaultItemFlagsInWorld_4CFDF0(loading.Server, 2*int32(bool2int(tc.keep)))
			legacy.SoloMapRestoreInWorld(loading.Server).Pending_751F44 = int32(bool2int(tc.saved))

			const slot = 11
			player := loading.Players.ResetInd(slot)
			player.QuestParticipation, player.DefaultItemsInitialized = 1, 0x1234
			for i := 0; i < 4; i++ {
				player.RecordSecretFound()
			}
			player.StoreQuestStageSecrets()
			for i := 0; i < 17; i++ {
				player.RecordSecretFound()
			}
			if tc.eliminated {
				player.StatusFlags |= server.PlayerStatusEliminated
			}
			trade, decoy := &server.TradeSession{}, &server.TradeSession{}
			firstUpdate := &server.PlayerUpdateData{Player: player, TradeSession: trade}
			secondUpdate := &server.PlayerUpdateData{Player: player, TradeSession: decoy}
			first := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(firstUpdate)}
			second := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(secondUpdate)}
			last := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(secondUpdate)}
			player.PlayerUnit, player.CameraFollowTarget = first, first
			order := make([]string, 0, 4)
			const frame = 0x12345678
			legacy.ResetPlayersForMapChangeInWorld_4D22B0(loading.Server, legacy.PlayerMapChangeRuntime4D22B0{
				CancelTrade: func(session *server.TradeSession) {
					order = append(order, "cancel")
					if session != trade {
						t.Errorf("cancelled trade %p, want %p", session, trade)
					}
					player.PlayerUnit = second
					loading.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
					if tc.quest {
						loading.GameFlags.Flags_5D53A4 |= noxflags.GameModeQuest
					}
				},
				SetPlayerState: func(unit *server.Object, state server.PlayerState) bool {
					order = append(order, "idle")
					if unit != second || state != server.PlayerStateIdle {
						t.Errorf("idle unit/state = %p/%d, want %p/%d", unit, state, second, server.PlayerStateIdle)
					}
					if tc.coopTeam {
						loading.GameFlags.Flags_5D53A4 |= noxflags.GameModeCoopTeam
					}
					return tc.accepted
				},
				MakeDefaultItems: func(unit *server.Object, restore, keep int32) uint8 {
					order = append(order, "items")
					if unit != second || restore != int32(bool2int(!tc.saved)) || keep != int32(bool2int(tc.keep)) {
						t.Errorf("default equipment unit/restore/keep = %p/%d/%d", unit, restore, keep)
					}
					return 1
				},
				LeaveObserver: func(got *server.Player) {
					order = append(order, "observer")
					if got != player {
						t.Errorf("observer player = %p, want %p", got, player)
					}
					player.PlayerUnit = last
				},
				Frame: func() uint32 { return frame },
			})
			wantOrder := []string{"cancel", "idle"}
			wantInit := uint32(0x1234)
			if !tc.accepted || !tc.coopTeam {
				wantOrder = append(wantOrder, "items")
				wantInit = 0
			}
			expectedUnit := second
			if tc.eliminated {
				wantOrder = append(wantOrder, "observer")
				expectedUnit = last
			}
			if !slices.Equal(order, wantOrder) || player.DefaultItemsInitialized != wantInit {
				t.Errorf("reset order/init = %v/%#x, want %v/%#x", order, player.DefaultItemsInitialized, wantOrder, wantInit)
			}
			if firstUpdate.TradeSession != nil || secondUpdate.TradeSession != decoy || player.PlayerUnit != expectedUnit ||
				expectedUnit.StateFrame != frame || (player.CameraFollowTarget == nil) != tc.eliminated ||
				active.GameFlags.Flags_5D53A4 != activeFlags {
				t.Error("the reset used the wrong trade, unit, frame, camera, or active game flags")
			}

			var secrets uint16
			loading.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
				secrets = binary.LittleEndian.Uint16(packet[questwire.ScoreboardRowsOffset+questwire.RowCoopSecretsOffset:])
				return 1
			}
			loading.SendQuestStats4D6770(slot, 0, 1)
			wantSecrets := uint16(4)
			if tc.quest {
				wantSecrets = 17
			}
			if secrets != wantSecrets {
				t.Errorf("secret count sent = %d, want %d", secrets, wantSecrets)
			}
		})
	}
}

func TestPreparingMapExitUsesTheLoadingWorldsCursorAndCoopMode(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer, oldClient := noxServer, noxClient
	const journalMapNameOffset = 0x753A6C - 0x5D4594
	journal := memmap.Slice(0x5D4594, journalMapNameOffset)[:132]
	oldJournal := bytes.Clone(journal)
	t.Cleanup(func() {
		noxServer, noxClient = oldServer, oldClient
		copy(journal, oldJournal)
	})
	active, loading := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(loading.Close)
	noxServer = active
	noxClient = &Client{Client: &client.Client{}, srv: active}
	noxClient.Nox_client_setCursorType(gui.CursorGrab)
	t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
	loading.spells.Init(loading)
	loading.Map.Init()
	t.Cleanup(loading.Map.Free)
	if loading.Walls.Init() == 0 {
		t.Fatal("could not initialize the wall grid")
	}
	t.Cleanup(loading.Walls.Free)
	loading.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
	loading.FreeObjectTypes()
	t.Cleanup(loading.FreeObjectTypes)
	const hammerName = "WarHammer"
	if err := loading.Types.ReadObjectType(&things.Thing{Name: hammerName}); err != nil {
		t.Fatal(err)
	}
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost
	loading.InitializeWeaponTypeTable_4157C0()
	hammer := loading.Types.ByID(hammerName)

	active.GameFlags.Flags_5D53A4 = noxflags.GameClient | noxflags.GameModeCoop
	loading.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	hammer.SetAllowed(false)
	loading.prepareServerMapExit_4D1860()
	if got := noxClient.Nox_client_getCursorType(); got != gui.CursorGrab {
		t.Errorf("the loading world changed the active cursor to %d", got)
	}
	if hammer.Allowed() {
		t.Error("the loading Arena world unlocked equipment because the active world is Coop")
	}

	active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	loading.GameFlags.Flags_5D53A4 = noxflags.GameModeCoop
	hammer.SetAllowed(false)
	loading.prepareServerMapExit_4D1860()
	if !hammer.Allowed() {
		t.Error("the loading Coop world did not unlock equipment")
	}
}
