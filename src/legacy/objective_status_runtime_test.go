package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectiveStatusWorldRecordsAreIndependent(t *testing.T) {
	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	active := server.New(nil, console.NewMultiPrinter(), strman.New())
	next := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(next.Close)
	oldServer := GetServer
	GetServer = func() Server { return &chatLegacyServer528AC0{srv: active} }
	t.Cleanup(func() { GetServer = oldServer })
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()

	flag, ball := teamFlagStatusRecordInWorld_4E8320(active, 1), gameBallStatusRecordInWorld_4E8310(active)
	oldFlag, oldBall := *flag, *ball
	t.Cleanup(func() { *flag, *ball = oldFlag, oldBall })
	next.Teams.GetOrCreate(1)
	for i, world := range []*server.Server{active, next} {
		var calls [][]byte
		world.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, cleanup, sequence int) int {
			if recipient != server.ImportantBroadcastRecipient || cleanup != 1 || sequence != server.ImportantPacketSequenced {
				t.Errorf("objective broadcast to %d, cleanup %d, sequence %d", recipient, cleanup, sequence)
			}
			calls = append(calls, bytes.Clone(packet))
			return 17
		}
		flagState, ballState := uint8(server.TeamFlagCarried+i), uint8(server.GameBallCarriedByRed+2*i)
		carrier, material := 0xabcd+uint16(i), 4+uint8(i)
		if got := teamFlagStatusPublisher_4E82C0(world)(1, flagState, material, carrier); got != 17 {
			t.Errorf("flag publish result = %d", got)
		}
		if got := UpdateGameBallStatusInWorld_4E8290(world, ballState, carrier); got != 17 {
			t.Errorf("ball publish result = %d", got)
		}
		wantFlag := server.EncodeTeamFlagStatusPacket_4D95A0(1, flagState, material, carrier)
		wantBall := server.EncodeGameBallStatusPacket_4D95F0(ballState, carrier)
		if len(calls) != 2 || !bytes.Equal(calls[0], wantFlag[:]) || !bytes.Equal(calls[1], wantBall[:]) {
			t.Errorf("world %d broadcasts: %x", i, calls)
		}
	}
	if flag.State != server.TeamFlagCarried || flag.FlagMaterialIndex != 4 || flag.CarrierNetCode != 0xabcd {
		t.Errorf("active team's flag status was overwritten: %+v", *flag)
	}
	if ball.State != server.GameBallCarriedByRed || ball.CarrierNetCode != 0xabcd {
		t.Errorf("active game's ball status was overwritten: %+v", *ball)
	}

	flagPacket := server.EncodeTeamFlagStatusPacket_4D95A0(1, server.TeamFlagDropped, 5, 0xabce)
	ballPacket := server.EncodeGameBallStatusPacket_4D95F0(server.GameBallCarriedByBlue, 0xabce)
	for _, test := range []struct {
		mode noxflags.GameFlag
		want []byte
	}{
		{noxflags.GameModeCTF, flagPacket[:]},
		{noxflags.GameModeCTF | noxflags.GameModeFlagBall, ballPacket[:]},
	} {
		next.GameFlags.Flags_5D53A4 = noxflags.GameHost | test.mode
		q := ImportantPacketQueue{world: next}
		q.sendJoiningPlayerObjectiveStatus_4DE15F(next, 4)
		packet := q.first
		if packet == nil || packet.next != nil || packet.recipient != 4 ||
			!bytes.Equal(packet.payload[:packet.payloadSize], test.want) {
			t.Errorf("flags %#x: expected one joining-player packet %x", test.mode, test.want)
		}
		q.ReleaseOwned()
	}
}
