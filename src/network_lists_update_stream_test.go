package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func TestWriteObjectUpdateKeepsRecordQueuedWithShortOutput4DF8F0(t *testing.T) {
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
			stream := serverUpdateStream4DF630{
				aliases:   new([netalias.Count]server.PlayerObjectAlias),
				previousX: 100,
				previousY: 200,
			}
			packet := []byte{byte(netmsg.MSG_PLAYER_OBJ), 0x34, 0x12, 7, 0, 0, 0, 0, 0, 0x30, 5, 8}
			copy(packet[5:9], test.position)
			if !srv.NetList.AddToMsgListSrv(recipient, packet, nil) {
				t.Fatal("player record was rejected")
			}
			short := bytes.Repeat([]byte{0xa5}, test.short)
			before := bytes.Clone(short)
			if n := srv.writeNextObjectUpdate_4DF8F0(recipient, short, &stream); n != 0 ||
				!bytes.Equal(short, before) || updates.Count() != 1 ||
				stream.previousX != 100 || stream.previousY != 200 {
				t.Fatalf("short output wrote %d bytes, output=% x, queued=%d", n, short, updates.Count())
			}
			output := make([]byte, len(test.want))
			if n := srv.writeNextObjectUpdate_4DF8F0(recipient, output, &stream); n != len(test.want) ||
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
	previousBytesWritten := getServerUpdateBytesWritten_4DFB20()
	t.Cleanup(func() { serverUpdateBytesWritten_752044 = previousBytesWritten })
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

func TestUpdateStreamStateUsesRecipientAliasesAndOrigin4DF630(t *testing.T) {
	srv := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(srv.Server.Close)
	srv.SetFrame(77)
	// Camera and object bytes captured from GAME.EXE 004DF810 and 004DF9B0.
	cases := []struct {
		name                           string
		cameraPos, objectPos           [2]uint16
		cameraAlias, objectAlias       byte
		cameraDeadline, objectDeadline uint32
		absolute                       bool
		cameraHex, objectHex           string
	}{
		{
			name:      "first recipient",
			cameraPos: [2]uint16{101, 201}, objectPos: [2]uint16{110, 190},
			cameraAlias: 0x21, cameraDeadline: 60, objectAlias: 0x34, objectDeadline: 90,
			cameraHex: "ff010002006400c800b00304", objectHex: "340af6b00508",
		},
		{
			name:      "second recipient",
			cameraPos: [2]uint16{401, 501}, objectPos: [2]uint16{410, 530},
			cameraAlias: 0x33, cameraDeadline: 90, objectAlias: 0xe2, objectDeadline: 90,
			cameraHex: "339001f401b00304", objectHex: "e20a1eb00508",
		},
		{
			name: "expired fallback", absolute: true,
			cameraPos: [2]uint16{101, 201}, objectPos: [2]uint16{360, 600},
			cameraAlias: 0x35, cameraDeadline: 76, objectAlias: 0x34, objectDeadline: 76,
			cameraHex: "ff010002006400c800b00304", objectHex: "ff3412070068015802b00508",
		},
		{
			name: "inclusive deadline", absolute: true,
			cameraPos: [2]uint16{401, 501}, objectPos: [2]uint16{1024, 767},
			cameraAlias: 0x55, cameraDeadline: 77, objectAlias: 0x66, objectDeadline: 77,
			cameraHex: "559001f401b00304", objectHex: "660004ff02b00508",
		},
	}
	streams := make([]serverUpdateStream4DF630, len(cases))
	for i, test := range cases {
		aliases := new([netalias.Count]server.PlayerObjectAlias)
		aliases[test.cameraAlias] = server.PlayerObjectAlias{NetCode: 1, TypeID: 2, ValidThroughFrame: test.cameraDeadline}
		aliases[test.objectAlias] = server.PlayerObjectAlias{NetCode: 0x1234, TypeID: 7, ValidThroughFrame: test.objectDeadline}
		streams[i].aliases = aliases

		camera := []byte{byte(netmsg.MSG_PLAYER_OBJ), 1, 0, 2, 0, 0, 0, 0, 0, 0x30, 3, 4}
		binary.LittleEndian.PutUint16(camera[5:], test.cameraPos[0])
		binary.LittleEndian.PutUint16(camera[7:], test.cameraPos[1])
		var output [16]byte
		n := srv.writePlayerUpdateStreamStart_4DF810(output[:], camera, &streams[i])
		if got := hex.EncodeToString(output[:n]); got != test.cameraHex {
			t.Errorf("%s: camera bytes = %s, want %s", test.name, got, test.cameraHex)
		}
	}
	// Each object must use its own stream after the other anchors have been written.
	for i, test := range cases {
		object := []byte{byte(netmsg.MSG_PLAYER_OBJ), 0x34, 0x12, 7, 0, 0, 0, 0, 0, 0x30, 5, 8}
		binary.LittleEndian.PutUint16(object[5:], test.objectPos[0])
		binary.LittleEndian.PutUint16(object[7:], test.objectPos[1])
		var output [16]byte
		n := srv.writeObjectUpdateRecord_4DF9B0(output[:], object, test.absolute, &streams[i])
		if n < 0 {
			t.Fatalf("%s: object should fit in %d bytes", test.name, len(output))
		}
		if got := hex.EncodeToString(output[:n]); got != test.objectHex {
			t.Errorf("%s: object bytes = %s, want %s", test.name, got, test.objectHex)
		}
		if got := [2]uint16{streams[i].previousX, streams[i].previousY}; got != test.objectPos {
			t.Errorf("%s: next delta origin = %v, want %v", test.name, got, test.objectPos)
		}
	}
}
