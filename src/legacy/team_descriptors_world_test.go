package legacy

import (
	"bytes"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestTeamDescriptorAndImportantPoolUseTheirMatch_4197C0(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)

	for _, tc := range []struct {
		name             string
		activeMode, mode noxflags.GameFlag
		capacity         uint32
		autoJoin         byte
		dynamic          bool
	}{
		{"Arena host alongside Coop", noxflags.GameHost | noxflags.GameModeCoop | noxflags.GameModeCoopTeam, noxflags.GameHost | noxflags.GameModeArena, 3072, 0, false},
		{"Coop host alongside Arena", noxflags.GameHost | noxflags.GameModeArena, noxflags.GameHost | noxflags.GameModeCoop | noxflags.GameModeCoopTeam, 512, 1, true},
		{"client alongside a host", noxflags.GameHost, 0, 256, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := noxflags.GameFlagState{Flags_5D53A4: tc.activeMode}
			defer noxflags.BindGameFlagState(&active, nil)()
			world := &server.Server{}
			world.GameFlags.Flags_5D53A4 = tc.mode
			world.SetFrame(0x81234567)
			world.SetTickRate(30)
			var owned ImportantPacketQueue
			q := ImportantPacketsForWorld(world, &owned)
			t.Cleanup(q.ReleaseOwned)

			team := &server.Team{IDVal: 2, ColorInd: 6, Score: -2}
			team.SetNameAndMode_418800("ģ", 0xEF)
			team.SetPrivateTeamID(0x76543210)
			const recipient = 3
			q.SetRecipientMask_85B404(1 << recipient)

			for sequence := range 2 {
				if sequence == 1 {
					// The descriptor observes a new mode. The existing pool is reused.
					world.GameFlags.Flags_5D53A4 ^= noxflags.GameHost | noxflags.GameModeCoop | noxflags.GameModeCoopTeam
				}
				q.sendTeamDescriptor_4197C0(team, recipient)
				if q.first == nil {
					t.Fatal("team packet was not enqueued")
				}
				want := []byte{0xC4, 0, 2, 0, 0, 0, 0x10, 0x32, 0x54, 0x76, 0xFE, 0xFF, 0xFF, 0xFF,
					tc.autoJoin ^ byte(sequence), 1, 6, 0xEF, 0x23, 0x01}
				if got := q.first.payload[:q.first.payloadSize]; !bytes.Equal(got, want) {
					t.Errorf("team packet = %x, want %x", got, want)
				}
				if q.first.createdFrame != world.Frame() || q.first.recipient != recipient ||
					q.first.removeIfDisconnected != 1 || q.first.sequenceMode != server.ImportantPacketSequenced || q.first.sequence[recipient] != uint16(sequence) {
					t.Errorf("team packet queue metadata did not match frame %d, recipient %d and sequence %d", world.Frame(), recipient, sequence)
				}
			}
			if q.capacity != tc.capacity {
				t.Fatalf("queue capacity = %d, want %d", q.capacity, tc.capacity)
			}
			pool := alloc.AsClassT[importantPacket](q.pool)
			for range tc.capacity - 2 {
				if pool.NewObject() == nil {
					t.Fatal("pool filled before its initial capacity")
				}
			}
			if grew := pool.NewObject() != nil; grew != tc.dynamic {
				t.Fatalf("pool expansion = %v, want %v", grew, tc.dynamic)
			}
		})
	}
}

func TestTeamDescriptorWithNoTeamDoesNotEnqueue_4197C0(t *testing.T) {
	q := &ImportantPacketQueue{}
	q.sendTeamDescriptor_4197C0(nil, 3)
	if q.pool != nil || q.first != nil {
		t.Fatal("absent team enqueued a descriptor")
	}
}
