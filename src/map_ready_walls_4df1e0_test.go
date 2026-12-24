package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapReadyUsesQuestUnlockMarker_4DF1E0(t *testing.T) {
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})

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
			noxflags.ResetGame()
			if scenario.quest {
				noxflags.SetGame(noxflags.GameModeQuest)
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
			if legacy.HasActiveVote_5071C0() {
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
