package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func preserveOutgoingUpdateEncoder(t *testing.T) {
	t.Helper()
	aliases := outgoingObjectAliases_75203C
	previousX, previousY := outgoingUpdatePreviousX_752030, outgoingUpdatePreviousY_752034
	bytesWritten := serverUpdateBytesWritten_752044
	t.Cleanup(func() {
		outgoingObjectAliases_75203C = aliases
		outgoingUpdatePreviousX_752030, outgoingUpdatePreviousY_752034 = previousX, previousY
		serverUpdateBytesWritten_752044 = bytesWritten
	})
}

func TestWriteObjectUpdateKeepsRecordQueuedWithShortOutput4DF8F0(t *testing.T) {
	preserveOutgoingUpdateEncoder(t)
	outgoingObjectAliases_75203C = new([netalias.Count]server.PlayerObjectAlias)
	srv := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(srv.Server.Close)
	srv.NetList.Init()
	t.Cleanup(srv.NetList.Free)
	const recipient = 7
	updates := srv.NetList.ByInd(recipient, netlist.Kind2)

	for _, test := range []struct {
		name     string
		position []byte
		short    int
		want     []byte
	}{
		{
			name: "relative position", position: []byte{110, 0, 190, 0}, short: 8,
			want: []byte{0xff, 0x34, 0x12, 7, 0, 10, 246, 0xb0, 5, 8},
		},
		{
			name: "absolute position", position: []byte{0x90, 1, 0x58, 2}, short: 11,
			want: []byte{0, 0xff, 0x34, 0x12, 7, 0, 0x90, 1, 0x58, 2, 0xb0, 5, 8},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			srv.NetList.InitByInd(recipient)
			outgoingUpdatePreviousX_752030, outgoingUpdatePreviousY_752034 = 100, 200
			packet := []byte{byte(netmsg.MSG_PLAYER_OBJ), 0x34, 0x12, 7, 0, 0, 0, 0, 0, 0x30, 5, 8}
			copy(packet[5:9], test.position)
			if !srv.NetList.AddToMsgListSrv(recipient, packet, nil) {
				t.Fatal("player record was rejected")
			}
			short := bytes.Repeat([]byte{0xa5}, test.short)
			before := bytes.Clone(short)
			if n := srv.writeNextObjectUpdate_4DF8F0(recipient, short); n != 0 ||
				!bytes.Equal(short, before) || updates.Count() != 1 ||
				outgoingUpdatePreviousX_752030 != 100 || outgoingUpdatePreviousY_752034 != 200 {
				t.Fatalf("short output wrote %d bytes, output=% x, queued=%d", n, short, updates.Count())
			}
			output := make([]byte, len(test.want))
			if n := srv.writeNextObjectUpdate_4DF8F0(recipient, output); n != len(test.want) ||
				!bytes.Equal(output, test.want) || updates.Count() != 0 {
				t.Fatalf("retry wrote %d bytes, output=% x, queued=%d", n, output, updates.Count())
			}
		})
	}
}

type updateStreamTestRecipient struct {
	netlib.StreamID
	index ntype.PlayerInd
}

func (recipient updateStreamTestRecipient) Player() ntype.PlayerInd { return recipient.index }

func TestWriteServerUpdateKeepsCompleteStreamTerminator4DF630(t *testing.T) {
	preserveOutgoingUpdateEncoder(t)
	srv := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(srv.Server.Close)
	srv.NetList.Init()
	t.Cleanup(srv.NetList.Free)
	previousServer := noxServer
	noxServer = srv
	t.Cleanup(func() { noxServer = previousServer })
	const recipientIndex = 7
	srv.Players.ByIndRaw(recipientIndex).Active = 1

	timestamp := []byte{byte(netmsg.MSG_TIMESTAMP), 1, 0}
	camera := []byte{byte(netmsg.MSG_PLAYER_OBJ), 1, 0, 2, 0, 101, 0, 201, 0, 0x30, 3, 4}
	object := []byte{byte(netmsg.MSG_PLAYER_OBJ), 3, 0, 2, 0, 0x90, 1, 0x58, 2, 0x30, 5, 8}
	for _, packet := range [][]byte{timestamp, camera, object} {
		if !srv.NetList.AddToMsgListSrv(recipientIndex, packet, nil) {
			t.Fatal("update queue rejected a packet")
		}
	}

	const cameraOnlyLength = 19
	output := make([]byte, cameraOnlyLength+10)
	written := srv.writeServerUpdate_4DF630(updateStreamTestRecipient{index: recipientIndex}, output)
	if written != cameraOnlyLength || srv.NetList.ByInd(recipientIndex, netlist.Kind2).Count() != 1 {
		t.Fatalf("wrote %d bytes, queued %d records", written, srv.NetList.ByInd(recipientIndex, netlist.Kind2).Count())
	}
	hooks := updateStreamTestHooks494A60(new([netalias.Count]netalias.Entry), 77)
	hooks.updateCamera = func(x, y int) {
		if x != 100 || y != 200 {
			t.Fatalf("camera position = (%d,%d), want (100,200)", x, y)
		}
	}
	stream := output[len(timestamp):written]
	if consumed := handleUpdateStreamNative494A60(stream, hooks); consumed != len(stream) {
		t.Fatalf("client consumed %d bytes of %d", consumed, len(stream))
	}
}
