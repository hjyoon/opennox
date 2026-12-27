package opennox

import (
	"bytes"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapReadyUsesQuestUnlockMarker_4DF1E0(t *testing.T) {
	world := &Server{Server: &server.Server{}}
	world.Walls.AddBreakable(&server.Wall{ReplicationID: 0x4567})
	world.Walls.AddBreakable(&server.Wall{ReplicationID: 0x1234, WallFlags: wall.FlagBroken})
	t.Cleanup(world.Walls.ClearBreakable)

	closedDoor := server.DoorUpdateData{LockCode: 1}
	unlockedDoor := server.DoorUpdateData{QuestUnlockSync: 0x80}
	pendingDoor := server.DoorUpdateData{QuestUnlockSync: 1}
	objects := []server.Object{
		{ObjClass: object.ClassDoor, Extent: 0x2345, UpdateData: unsafe.Pointer(&closedDoor)},
		{ObjClass: object.ClassDoor, Extent: 0x3456, UpdateData: unsafe.Pointer(&unlockedDoor)},
		{ObjClass: object.ClassWeapon, Extent: 0x4567, UpdateData: unsafe.Pointer(&unlockedDoor)},
		{ObjClass: object.ClassDoor, Extent: 0x5678, UpdateData: unsafe.Pointer(&pendingDoor)},
	}
	for i := 0; i+1 < len(objects); i++ {
		objects[i].ObjNext = &objects[i+1]
	}
	world.Objs.SetObjects(&objects[0])

	type report struct {
		payload []byte
		mode    int
	}
	const recipient = 7
	for _, scenario := range []struct {
		name  string
		quest bool
		word  uint32
	}{
		{name: "arena", word: 1},
		{name: "quest with sharing", quest: true, word: 1},
		{name: "quest with inactive sharing word", quest: true, word: 2},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			world.GameFlags.Flags_5D53A4 = 0
			if scenario.quest {
				world.GameFlags.Flags_5D53A4 = noxflags.GameModeQuest
			}
			world.Doors.SetQuestSilverKeySharingWord_4D72B0(scenario.word)
			pendingDoor.QuestUnlockSync = 1
			var reports []report
			world.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, mode int) int {
				if index != recipient || related != nil || remove != 1 {
					t.Fatalf("ready report recipient=%d related=%p remove=%d", index, related, remove)
				}
				if bytes.Equal(packet, []byte{0xf0, 15, 0x56, 0x34}) {
					pendingDoor.QuestUnlockSync = 0
				}
				reports = append(reports, report{bytes.Clone(packet), mode})
				return 1
			}
			world.SendWallAndDoorState_4DF1E0(recipient)

			want := []report{{[]byte{0x3a, 0x34, 0x12}, server.ImportantPacketUnsequenced}}
			if world == noxServer && legacy.HasActiveVote_5071C0() {
				want = append(want, report{[]byte{0xee, 6, 1}, server.ImportantPacketSequenced})
			}
			if scenario.quest {
				want = append(want, report{[]byte{0xf0, 15, 0x56, 0x34}, server.ImportantPacketUnsequenced})
				if scenario.word == 1 {
					want = append(want, report{[]byte{0xf0, 24, 1}, server.ImportantPacketSequenced})
				}
			}
			if len(reports) != len(want) {
				t.Fatalf("ready reports = %+v, want %+v", reports, want)
			}
			for i, got := range reports {
				if got.mode != want[i].mode || !bytes.Equal(got.payload, want[i].payload) {
					t.Errorf("ready report %d = % x mode %d, want % x mode %d", i, got.payload, got.mode, want[i].payload, want[i].mode)
				}
			}
		})
	}
}

func TestRemoteMapReadyUsesItsMatch_51C7BA(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer := noxServer
	t.Cleanup(func() { noxServer = previousServer })
	const slot ntype.PlayerInd = 7
	const buff = server.ENCHANT_INVULNERABLE
	const stats = "\xef\x00\x00\x00\x40\x00\x00\x40\x40\x00\x00\x80\x40\x00\x00\xa0\x40"

	for _, tc := range []struct {
		name             string
		activeMode, mode noxflags.GameFlag
	}{
		{"Quest ready alongside Chat", noxflags.GameModeChat, noxflags.GameModeQuest},
		{"Chat ready alongside Quest", noxflags.GameModeQuest, noxflags.GameModeChat},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, match := newObserverTestWorld(t), newObserverTestWorld(t)
			noxServer = active
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameOnline | tc.activeMode
			match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameOnline | tc.mode
			match.GameFlags.CountdownOverride_5D539C = true
			match.SetTickRate(37)
			active.Players.Mult.Warrior = server.ClassStats{Health: 12, Mana: 13, Strength: 14, Speed: 15}
			match.Players.Mult.Warrior = server.ClassStats{Health: 2, Mana: 3, Strength: 4, Speed: 5}
			outside := addObserverTestPlayer(t, active, slot)
			outside.StatusFlags = server.PlayerStatusObserver
			outside.PlayerUnit.WorldPosition = types.Ptf(17, 19)
			arriving := addObserverTestPlayer(t, match, slot)
			arriving.StatusFlags = server.PlayerStatusObserver
			arriving.PlayerUnit.WorldPosition = types.Ptf(43, 47)

			match.Walls.AddBreakable(&server.Wall{ReplicationID: 0x1234, WallFlags: wall.FlagBroken})
			t.Cleanup(match.Walls.ClearBreakable)
			doorData := &server.DoorUpdateData{QuestUnlockSync: 1}
			door := &server.Object{ObjClass: object.ClassDoor, Extent: 0x3456, UpdateData: unsafe.Pointer(doorData)}
			flag := &server.Object{ObjClass: object.ClassFlag, ObjNext: door}
			match.Objs.SetObjects(flag)
			t.Cleanup(func() { match.Players.UnmarkMinimapObject_417300(slot, flag, ^uint32(0)) })
			match.Doors.SetQuestSilverKeySharingWord_4D72B0(1)
			wantQuest := tc.mode.Has(noxflags.GameModeQuest)
			var reports []observerWorldReport
			active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("ready sent to the active match: %d %x", recipient, packet)
				return 1
			}
			match.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				if arriving.StatusFlags&server.PlayerStatusMapReady == 0 || arriving.ViewCenterPos != arriving.PlayerUnit.WorldPosition {
					t.Error("arrival reports preceded readiness or observer placement")
				}
				reports = append(reports, observerWorldReport{recipient, string(packet)})
				return 1
			}
			if !match.processClientPacket_51BAD0(slot, []byte{byte(netmsg.MSG_CLIENT_READY)}) {
				t.Fatal("match rejected the client's ready packet")
			}
			if outside.StatusFlags != server.PlayerStatusObserver || outside.ViewCenterPos != (types.Pointf{}) || outside.PlayerUnit.HasEnchant(buff) {
				t.Error("ready packet changed the active match's player")
			}
			if arriving.StatusFlags&server.PlayerStatusMapReady == 0 || arriving.PlayerUnit.HasEnchant(buff) != wantQuest || arriving.MinimapTracks(flag) != wantQuest {
				t.Error("readiness, arrival protection or flag markers did not follow the match mode")
			}
			if wantQuest && (arriving.PlayerUnit.BuffsDur[buff] != 185 || arriving.PlayerUnit.BuffsPower[buff] != 5) {
				t.Error("arrival protection did not use five seconds of the match's ticks")
			}
			want := []observerWorldReport{{int(slot), "\x3a\x34\x12"}}
			if wantQuest {
				want = append(want, observerWorldReport{int(slot), "\xf0\x0f\x56\x34"}, observerWorldReport{int(slot), "\xf0\x18\x01"}, observerWorldReport{int(slot), "\xf0\x14"})
			}
			want = append(want, observerWorldReport{int(slot), stats})
			if !slices.Equal(reports, want) {
				t.Fatalf("ready reports = %v, want %v", reports, want)
			}
		})
	}
}
