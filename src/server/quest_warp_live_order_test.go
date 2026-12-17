package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

func TestQuestLeaveWarpGate4D7480ReadsOriginalDestinationAtEachCall(t *testing.T) {
	f := newQuestWarpGateFixture4D71F0(1)
	playerUnit := &f.units[0]
	playerUpdate := &f.updates[0]
	gate := &f.gates[0]
	gateData := &f.destinations[0]
	replacement := &ExitCollideData{DestinationX: 900, DestinationY: 950}
	var movedTo, sparksAt types.Pointf
	var audioNetCode uint32

	f.server.QuestLeaveWarpGate4D7480(playerUnit, QuestWarpGateRuntime4D71F0{
		LeaveObserver: func(*Player) {
			gate.CollideData = unsafe.Pointer(replacement)
			gateData.DestinationX, gateData.DestinationY = 110, 210
		},
		CameraUnlock: func(*Object) {
			gateData.DestinationX, gateData.DestinationY = 120, 220
		},
		Move: func(unit *Object, destination types.Pointf) {
			if unit != playerUnit || playerUpdate.QuestWarpGate != nil {
				t.Fatal("warp gate must be cleared before moving this player")
			}
			movedTo = destination
			gateData.DestinationX, gateData.DestinationY = 130, 230
			playerUnit.NetCode = 770
		},
		Audio: func(id sound.ID, _ *Object, kind int, netCode uint32) {
			if id != sound.SoundPlayerEliminated || kind != 2 {
				t.Fatalf("warp leave played sound %d of kind %d", id, kind)
			}
			audioNetCode = netCode
			gateData.DestinationX, gateData.DestinationY = 140, 240
		},
		PointFX: func(op netmsg.Op, destination types.Pointf) {
			if op != netmsg.MSG_FX_BLUE_SPARKS {
				t.Fatalf("warp leave emitted effect %v", op)
			}
			sparksAt = destination
		},
	})
	if movedTo != types.Ptf(120, 220) || sparksAt != types.Ptf(140, 240) || audioNetCode != 770 {
		t.Fatalf("move = %v, sparks = %v, sound's netcode = %d", movedTo, sparksAt, audioNetCode)
	}
}

func TestQuestCheckWarpGate4D7600ReadsEntryFrameBeforeSamplingGameFrame(t *testing.T) {
	preserveQuestWarpGateFlags4D71F0(t)
	for _, tc := range []struct {
		name    string
		players int
		want    bool
	}{
		{"30 frames reached while reading entry frame", 1, true},
		{"empty roster still reads the entry frame", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newQuestWarpGateFixture4D71F0(tc.players)
			f.server.SetFrame(129)
			reads, warps := 0, 0
			f.server.QuestCheckWarpGate4D7600(QuestWarpGateRuntime4D71F0{
				WarpFrame: func() uint32 {
					reads++
					f.server.SetFrame(130)
					return 100
				},
				MaybeWarp: func() int32 {
					warps++
					return 1
				},
			})
			if reads != 1 || (warps == 1) != tc.want || warps > 1 {
				t.Fatalf("entry frame read %d times, warp attempted %d times, want warp %t", reads, warps, tc.want)
			}
		})
	}
}
