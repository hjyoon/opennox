package opennox

import (
	"bytes"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapRespawnUsesLoadingMatch(t *testing.T) {
	legacy.InitBlobData()
	oldServer := noxServer
	oldSightFrame := server.MonsterSightScanOverrideFrame_833B18()
	t.Cleanup(func() {
		noxServer = oldServer
		server.SetMonsterSightScanOverrideFrame_833B18(oldSightFrame)
	})

	const (
		arena    = noxflags.GameModeArena
		chat     = noxflags.GameModeChat
		coop     = noxflags.GameModeCoop
		coopTeam = noxflags.GameModeCoopTeam
		auto     = noxflags.GameplayAutoAssignTeams
		frame    = 0x12345678
	)
	normalStart := types.Ptf(220, 240)
	teamCenter := types.Ptf(410, 435)
	// GAME.EXE 004D1B16, using the same logic RNG index and a clear ray.
	teamStart := types.Ptf(396.45294189453125, 483.1297912597656)

	for _, test := range []struct {
		name                    string
		activeMode, loadingMode noxflags.GameFlag
		activeAuto, loadingAuto noxflags.GameplayFlag
		wantTeamStart           bool
		hasSpawnFlag            bool
	}{
		{name: "manual Chat uses its team flag", activeMode: arena | coop, loadingMode: chat, activeAuto: auto,
			wantTeamStart: true, hasSpawnFlag: true},
		{name: "manual Chat without a team flag uses PlayerStart", activeMode: arena, loadingMode: chat},
		{name: "Arena ignores another match's Chat rules", activeMode: chat, loadingMode: arena, hasSpawnFlag: true},
		{name: "automatic teams use the default start", activeMode: chat, loadingMode: chat, loadingAuto: auto, hasSpawnFlag: true},
		{name: "clan ladder uses the default start", activeMode: chat, loadingMode: chat | noxflags.GameClanLadder, hasSpawnFlag: true},
		{name: "CoopTeam keeps scores but recounts glyphs", activeMode: arena | coop, loadingMode: coopTeam},
		{name: "Coop keeps the entire glyph count word", activeMode: arena | coopTeam, loadingMode: coop},
	} {
		t.Run(test.name, func(t *testing.T) {
			active := &Server{Server: server.New(nil, nil, strman.New())}
			loading := NewServer(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(active.Server.Close)
			t.Cleanup(loading.Close)
			noxServer = active
			active.GameFlags.Flags_5D53A4, active.GameFlags.GameplayFlags_654D60 = test.activeMode, test.activeAuto
			loading.GameFlags.Flags_5D53A4, loading.GameFlags.GameplayFlags_654D60 = test.loadingMode, test.loadingAuto
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			loading.Map.Init()
			t.Cleanup(loading.Map.Free)
			if loading.Walls.Init() == 0 || !loading.Objs.Init(3) {
				t.Fatal("could not initialize the wall and object pools")
			}
			t.Cleanup(loading.Walls.Free)
			loading.FreeObjectTypes()
			t.Cleanup(loading.FreeObjectTypes)
			for _, name := range []string{"PlayerStart", "Glyph"} {
				if err := loading.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
					t.Fatal(err)
				}
			}
			loading.Objs.SetObjects(&server.Object{
				TypeInd: uint16(loading.Types.IndByID("PlayerStart")), WorldPosition: normalStart,
			})
			team := loading.Teams.GetOrCreate(1)
			if test.hasSpawnFlag {
				team.ChatSpawnFlag = &server.Object{WorldPosition: teamCenter}
			}
			loading.SetFrame(frame)
			loading.Rand.Logic.Reset(11)
			active.Rand.Logic.Reset(51)
			activePlayer := active.Players.ResetInd(4)
			activePlayer.Active, activePlayer.Score, activePlayer.DeathCount = 1, 91, 19
			activePlayer.PlayerUnit = &server.Object{WorldPosition: types.Ptf(50, 60)}
			glyphType := uint16(loading.Types.IndByID("Glyph"))
			glyphs := &server.Object{TypeInd: glyphType, InvNextItem: &server.Object{TypeInd: glyphType}}
			units := make([]*server.Object, 0, 2)
			var updates [2]*server.PlayerUpdateData
			for i, slot := range []ntype.PlayerInd{4, 11} {
				unit := loading.Objs.NewObject(&server.ObjectType{})
				player := loading.Players.ResetInd(slot)
				update := &server.PlayerUpdateData{Player: player, ActiveGlyphCount: 0xabcdef55, CrownPickupFrame: 3}
				unit.ObjClass, unit.UpdateData = object.ClassPlayer, unsafe.Pointer(update)
				unit.NetCode, unit.InvFirstItem, unit.DamageSource = uint32(0x42+i), glyphs, &server.Object{}
				player.Active, player.PlayerInd, player.PlayerUnit = 1, byte(slot), unit
				player.Score, player.DeathCount, player.LastScoreReportFrame = int32(71+i), uint32(17+i), uint32(23+i)
				units = append(units, unit)
				updates[i] = update
			}
			units[0].TeamVal.ID = team.ID()
			active.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
				t.Error("active match received a respawn score")
				return 0
			}
			var scorePackets int
			loading.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				t.Helper()
				if scorePackets >= len(units) {
					t.Fatalf("unexpected score packet %x", packet)
				}
				unit := units[scorePackets]
				want := []byte{0x4e, byte(unit.NetCode), 0, 0, 0, 0, 0, 0, 0, 0, 0}
				if recipient != 0xff || related != nil || remove != 1 || sequence != 1 || !bytes.Equal(packet, want) ||
					unit.ControllingPlayer().LastScoreReportFrame != frame || unit.WorldPosition == (types.Pointf{}) {
					t.Errorf("score packet %x recipient %d after move %v", packet, recipient, unit.WorldPosition)
				}
				scorePackets++
				return 1
			}
			loading.respawnPlayersForMap_4D1A9A()
			wantPackets, wantRNG := 2, 11
			if test.loadingMode.Has(coopTeam) {
				wantPackets = 0
			}
			if test.wantTeamStart {
				wantRNG++
			}
			if scorePackets != wantPackets || loading.Rand.Logic.Index() != wantRNG || active.Rand.Logic.Index() != 51 ||
				activePlayer.Score != 91 || activePlayer.DeathCount != 19 || activePlayer.PlayerUnit.WorldPosition != types.Ptf(50, 60) {
				t.Errorf("score packets = %d, loading/active RNG = %d/%d or active player changed", scorePackets, loading.Rand.Logic.Index(), active.Rand.Logic.Index())
			}
			for i, unit := range units {
				wantPosition, wantGlyphCount := normalStart, uint32(0xabcdef02)
				if i == 0 && test.wantTeamStart {
					wantPosition = teamStart
				}
				if test.loadingMode.Has(coop) {
					wantGlyphCount = 0xabcdef55
				}
				update := updates[i]
				if unit.WorldPosition != wantPosition || unit.NextPosition != wantPosition || update.Player.ViewCenterPos != wantPosition {
					t.Errorf("player %d location %v, view center %v, want %v", i, unit.WorldPosition, update.Player.ViewCenterPos, wantPosition)
				}
				if update.ActiveGlyphCount != wantGlyphCount || update.CrownPickupFrame != 0 || unit.DamageSource != nil {
					t.Errorf("player %d glyph count %#x, want %#x, or reset left crown and attacker state", i, update.ActiveGlyphCount, wantGlyphCount)
				}
				wantScore, wantDeaths, wantFrame := int32(0), uint32(0), uint32(frame)
				if test.loadingMode.Has(coopTeam) {
					wantScore, wantDeaths, wantFrame = int32(71+i), uint32(17+i), uint32(23+i)
				}
				if player := update.Player; player.Score != wantScore || player.DeathCount != wantDeaths || player.LastScoreReportFrame != wantFrame {
					t.Errorf("player %d score state = %d/%d/%d, want %d/%d/%d", i, player.Score, player.DeathCount,
						player.LastScoreReportFrame, wantScore, wantDeaths, wantFrame)
				}
			}
			runtime.KeepAlive(glyphs)
		})
	}
}
