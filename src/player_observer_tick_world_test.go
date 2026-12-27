package opennox

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestObserverTickUsesItsMatch_4E62F0(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer := noxServer
	previousInternet := legacy.InternetGameFlag_85B7B0()
	legacy.SetInternetGameFlag_85B7B0(0)
	t.Cleanup(func() {
		noxServer = previousServer
		legacy.SetInternetGameFlag_85B7B0(previousInternet)
	})
	const slot ntype.PlayerInd = 3
	setup := func(t *testing.T, mode noxflags.GameFlag, code player.CtrlCode, capacity int) (active, match *Server, observer *server.Player) {
		t.Helper()
		active, match = newObserverTestWorld(t), newObserverTestWorld(t)
		noxServer = active
		t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
		active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
		match.GameFlags.Flags_5D53A4 = noxflags.GameHost | mode
		if capacity > 3 && !match.Objs.Init(capacity) {
			t.Fatal("expand the match's object pool")
		}
		outside := addObserverTestPlayer(t, active, slot)
		outside.StatusFlags = server.PlayerStatusObserver
		observer = addObserverTestPlayer(t, match, slot)
		observer.StatusFlags = server.PlayerStatusObserver
		observer.PlayerUnit.SetUpdate(legacy.Get_nox_xxx_updatePlayerObserver_4E62F0())
		outsideControls := active.Players.Control.Player(int(slot))
		outsideControls.Append([]server.PlayerCtrl{{Code: player.CCAction, Active: true}})
		match.Players.Control.Player(int(slot)).Append([]server.PlayerCtrl{{Code: code, Active: true}})
		match.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
		active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
			t.Errorf("observer tick sent packet %x to the active match's recipient %d", packet, recipient)
			return 1
		}
		t.Cleanup(func() {
			if outsideControls.First() == nil || outside.StatusFlags != server.PlayerStatusObserver ||
				len(active.NetList.CopyPacketsA(slot, netlist.Kind1)) != 0 {
				t.Error("observer tick consumed input or updated the active match")
			}
		})
		return active, match, observer
	}

	t.Run("forward cycles the camera to a peer in the match", func(t *testing.T) {
		_, match, observer := setup(t, noxflags.GameModeArena, player.CCMoveForward, 3)
		peer := addObserverTestPlayer(t, match, 5)
		observer.PlayerUnit.CallUpdate()
		if observer.CameraFollowTarget != peer.PlayerUnit || observer.ObserverMoveWasPressed != 1 ||
			match.Players.Control.Player(int(slot)).First() != nil {
			t.Error("directional control did not switch camera to the match peer and get consumed")
		}
	})

	t.Run("action assigns the team and uses the local spawn", func(t *testing.T) {
		_, match, observer := setup(t, noxflags.GameModeArena, player.CCAction, 3)
		match.Map.Init()
		match.FreeObjectTypes()
		if err := match.Types.ReadObjectType(&things.Thing{Name: "PlayerStart"}); err != nil {
			t.Fatal(err)
		}
		start := match.NewObjectByTypeID("PlayerStart")
		if start == nil {
			t.Fatal("allocate a player start")
		}
		start.WorldPosition = types.Pointf{X: 777, Y: 555}
		match.Objs.SetObjects(start)
		team := match.Teams.Create(2)
		observer.PlayerUnit.CallUpdate()
		if observer.StatusFlags&server.PlayerStatusObserver != 0 || observer.PlayerUnit.WorldPosition != start.WorldPosition ||
			!match.Teams.ContainsLinkedObject_419180(&observer.PlayerUnit.TeamVal, team.ID()) ||
			match.Players.Control.Player(int(slot)).First() != nil {
			t.Error("action did not resume play with the match team and start")
		}
	})

	t.Run("ladder denial goes to the match queue as A9 11", func(t *testing.T) {
		_, match, observer := setup(t, noxflags.GameModeArena|noxflags.GameClanLadder, player.CCAction, 3)
		legacy.SetInternetGameFlag_85B7B0(1)
		t.Cleanup(func() { legacy.SetInternetGameFlag_85B7B0(0) })
		observer.PrivateTeamID = 3
		observer.SetWOLLoginName("Observer")
		legacy.RememberQuestPlayerIdentityInWorld_509C30(match.Server, observer)
		observer.PrivateTeamID = 4
		observer.PlayerUnit.CallUpdate()
		stats := match.NetList.CopyPacketsA(slot, netlist.Kind1)
		if !bytes.Equal(stats, []byte{0xa9, 0x11}) || observer.StatusFlags&server.PlayerStatusObserver == 0 ||
			match.Players.Control.Player(int(slot)).First() != nil {
			t.Errorf("ladder rejection = %x, want a911 and a retained observer", stats)
		}
	})

	t.Run("Quest joins and resets the participating match's report slots", func(t *testing.T) {
		active, match, observer := setup(t, noxflags.GameModeQuest, player.CCAction, 3)
		activePeer := addObserverTestPlayer(t, active, 5)
		peer := addObserverTestPlayer(t, match, 5)
		peer.QuestParticipation = 1
		activeReports := activePeer.PlayerUnit.UpdateDataPlayer()
		matchReports := peer.PlayerUnit.UpdateDataPlayer()
		activeReports.ReportedQuestSilverKey[slot] = 0x12
		matchReports.ReportedQuestSilverKey[slot] = 0xab
		var packets []string
		match.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
			packets = append(packets, string(packet))
			return 1
		}
		observer.PlayerUnit.CallUpdate()
		if observer.QuestParticipation != 1 || observer.StatusFlags&server.PlayerStatusObserver != 0 ||
			matchReports.ReportedQuestSilverKey[slot] != 0 || activeReports.ReportedQuestSilverKey[slot] != 0x12 ||
			len(packets) == 0 || packets[0] != "\xf0\x01\x03\x12" {
			t.Errorf("Quest did not join and clear only its peer reports, packets %x", packets)
		}
	})

	t.Run("a full Quest keeps the player observing and sends its message", func(t *testing.T) {
		_, match, observer := setup(t, noxflags.GameModeQuest, player.CCAction, 8)
		for i := range 6 {
			peer := addObserverTestPlayer(t, match, ntype.PlayerInd(8+i))
			peer.QuestParticipation = 1
		}
		observer.PlayerUnit.CallUpdate()
		got := match.NetList.CopyPacketsA(slot, netlist.Kind1)
		want := append([]byte{byte(netmsg.MSG_INFORM), server.InformSign, 0}, "GeneralPrint:QuestGameFull\x00"...)
		if observer.QuestParticipation != 0 || observer.StatusFlags&server.PlayerStatusObserver == 0 ||
			!bytes.Equal(got, want) || match.Players.Control.Player(int(slot)).First() != nil {
			t.Errorf("full Quest behavior = %x, want %x and a retained observer", got, want)
		}
	})

	t.Run("Quest warp return keeps the action record active", func(t *testing.T) {
		_, match, observer := setup(t, noxflags.GameModeQuest, player.CCAction, 3)
		match.Map.Init()
		match.Audio.Init(match.Server)
		t.Cleanup(match.Audio.Free)
		name := sound.SoundPlayerEliminated.String()
		descriptor := binary.LittleEndian.AppendUint32(nil, 1)
		descriptor = append(descriptor, byte(len(name)))
		descriptor = append(descriptor, name...)
		descriptor = binary.LittleEndian.AppendUint16(descriptor, 8)
		descriptor = append(descriptor, 0)
		descriptor = binary.LittleEndian.AppendUint16(descriptor, 40)
		descriptor = append(descriptor, 0, 0, 0, 0, 1, 's', 0)
		if !match.Audio.ReadAUD(luaCompatAudioFile{bytes.NewReader(descriptor)}) {
			t.Fatal("configure the test's warp sound descriptor")
		}
		match.Audio.Reset()
		observer.QuestParticipation = 1
		gateData := &server.ExitCollideData{DestinationX: 700, DestinationY: 443}
		gate := &server.Object{ObjClass: object.ClassExit, CollideData: unsafe.Pointer(gateData)}
		update := observer.PlayerUnit.UpdateDataPlayer()
		update.QuestWarpGate = gate
		observer.PlayerUnit.CallUpdate()
		want := types.Pointf{X: gateData.DestinationX, Y: gateData.DestinationY}
		if update.QuestWarpGate != nil || observer.PlayerUnit.WorldPosition != want ||
			observer.StatusFlags&server.PlayerStatusObserver != 0 || match.Players.Control.Player(int(slot)).First() == nil {
			t.Error("warp did not return the player to the destination with the action still active")
		}
		wantFX := []byte{byte(netmsg.MSG_FX_BLUE_SPARKS), 0xbc, 0x02, 0xbb, 0x01}
		if got := match.NetList.CopyPacketsA(slot, netlist.Kind1); !bytes.Equal(got, wantFX) {
			t.Errorf("warp effect packet = %x, want %x", got, wantFX)
		}
		var sounds int
		match.Audio.EachEvent(func(event *server.AudioEvent) {
			if event.Sound == sound.SoundPlayerEliminated && event.Kind == 2 && event.Obj == observer.PlayerUnit &&
				event.Code == observer.PlayerUnit.NetCode {
				sounds++
			}
		})
		if sounds != 1 {
			t.Errorf("warp audio events in the match = %d, want 1", sounds)
		}
	})
}
