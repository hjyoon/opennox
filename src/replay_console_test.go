package opennox

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	noxplayer "github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestReplayConsoleWriterMatchesGAMEEXE(t *testing.T) {
	previousReplay, previousServer := replay, noxServer
	t.Cleanup(func() { replay, noxServer = previousReplay, previousServer })
	gameServer := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(gameServer.Server.Close)
	noxServer = gameServer
	gameServer.SetFrame(41)
	for _, tc := range []struct{ command, hex string }{
		// Records produced by GAME.EXE 004D33E0 with the frame set to 41.
		{"", "2900000003010000000000"},
		{"show info", "29000000030a000000730068006f007700200069006e0066006f000000"},
		{"한글😀", "2900000003050000005cd500ae3dd800de0000"},
	} {
		var recording bytes.Buffer
		replay.recordingWriter = &recording
		recordReplayConsoleCommand_4D33E0(tc.command)
		if got := hex.EncodeToString(recording.Bytes()); got != tc.hex {
			t.Errorf("record for %q = %s, want %s", tc.command, got, tc.hex)
		}
	}
}

func TestReplayConsolePlaybackKeepsFollowingPacketAndFrame(t *testing.T) {
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	noxflags.SetEngine(noxflags.EngineReplayRead)
	previousReplay, previousConsole, previousServer := replay, noxConsole, noxServer
	t.Cleanup(func() { replay, noxConsole, noxServer = previousReplay, previousConsole, previousServer })
	gameServer := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(gameServer.Server.Close)
	noxServer = gameServer
	c, _ := consoleCommandTestConsole(t)
	noxConsole = c
	var calls []string
	c.Register(&console.Command{Token: "replayprobe", Flags: console.ClientServer, Func: func(_ context.Context, _ *console.Console, args []string) bool {
		if len(args) != 1 {
			t.Fatalf("unexpected console arguments: %q", args)
		}
		calls = append(calls, args[0])
		return true
	}})
	const frame = 41
	const index = 5
	player := gameServer.Players.ResetInd(index)
	for _, tc := range []struct {
		name     string
		encoding replayConsoleEncoding
	}{
		{"original UTF-16LE", replayConsoleUTF16LE},
		{"earlier OpenNox UTF-8", replayConsoleUTF8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			player.LastPacketFrame = 0
			calls = nil
			const command = `replayprobe "한글 😀"`
			var recording bytes.Buffer
			gameServer.SetFrame(frame)
			replay.recordingWriter = &recording
			if tc.encoding == replayConsoleUTF16LE {
				recordReplayConsoleCommand_4D33E0(command)
			} else {
				// The older writer stored the number of UTF-8 bytes and no NUL.
				recording.Write(binary.LittleEndian.AppendUint32(nil, frame))
				recording.WriteByte(replayOpConsoleCommand)
				recording.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(command))))
				recording.WriteString(command)
			}
			gameServer.recordReplayClientPacket_4D3450(index, []byte{byte(netmsg.MSG_CODE37)}, noxplayer.InputWireOpenNox)
			replay.playbackReader = bytes.NewReader(recording.Bytes())
			replay.playbackHeaderReady, replay.playbackConsoleEncoding = false, replayConsoleUnknown
			replay.playbackError = nil
			gameServer.SetFrame(frame - 1)
			if err := gameServer.dispatchReplayFrame_4D359E(true); err != nil || len(calls) != 0 {
				t.Fatalf("console command before the recorded frame: calls=%q, err=%v", calls, err)
			}
			gameServer.SetFrame(frame)
			if err := gameServer.dispatchReplayFrame_4D359E(true); err != nil {
				t.Fatal(err)
			}
			if len(calls) != 1 || calls[0] != "한글 😀" || replay.playbackConsoleEncoding != tc.encoding {
				t.Fatalf("console calls=%q, encoding=%d, want %q and %d", calls, replay.playbackConsoleEncoding, "한글 😀", tc.encoding)
			}
			if player.LastPacketFrame != 0 || replay.playbackOpcode_74E748 != replayOpClientPacket {
				t.Fatal("console processing consumed the following client packet")
			}
			if err := gameServer.dispatchReplayFrame_4D359E(false); err != nil || player.LastPacketFrame != frame {
				t.Fatalf("following client packet received on frame %d: %v", player.LastPacketFrame, err)
			}
		})
	}
}

func TestReplayConsoleEncodingChecksAmbiguousRecordBoundaries(t *testing.T) {
	// In these fixtures, both candidate lengths give well-formed text.
	// The following record boundary separates the formats.
	packet := []byte{0x41, 0x42, 0, 0, replayOpClientPacket, 5, 1, 0, 0, 0, byte(netmsg.MSG_CODE37)}
	marker := []byte{0x41, 0x42, 0, 0, replayOpOpenNoxInputLayout}
	end := []byte{42, 0, 0, 0, replayOpSessionEnd}
	wide := []byte{'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', replayOpMapStart, 0xff, 0, 0}
	wideWithEnd := bytes.Clone(wide)
	wideWithEnd[12] = replayOpSessionEnd
	for _, tc := range []struct {
		name         string
		length       uint32
		body, tail   []byte
		wantEncoding replayConsoleEncoding
		wantCommand  string
	}{
		{"UTF-8 followed by a header containing a wide NUL", 4, []byte("abcd"), packet, replayConsoleUTF8, "abcd"},
		{"UTF-8 followed by an input layout marker", 4, []byte("abcd"), append(marker, packet...), replayConsoleUTF8, "abcd"},
		{"UTF-16 text with a valid UTF-8 prefix and apparent map header", 8, wide, end, replayConsoleUTF16LE,
			string([]rune{0x4241, 0x4443, 0x4645, 0x4847, 0x4a49, 0x4c4b, 0xff02})},
		{"two valid boundaries prefer original encoding", 8, wideWithEnd, end, replayConsoleUTF16LE,
			string([]rune{0x4241, 0x4443, 0x4645, 0x4847, 0x4a49, 0x4c4b, 0xff04})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := binary.LittleEndian.AppendUint32(nil, tc.length)
			data = append(data, tc.body...)
			data = append(data, tc.tail...)
			stream := bytes.NewReader(data)
			encoding := replayConsoleUnknown
			got, err := readReplayConsoleCommand_4D36B3(stream, &encoding)
			if err != nil || got != tc.wantCommand || encoding != tc.wantEncoding {
				t.Fatalf("command=%q, encoding=%d, err=%v; want %q, %d", got, encoding, err, tc.wantCommand, tc.wantEncoding)
			}
			if stream.Len() != len(tc.tail) {
				t.Errorf("lookahead consumed %d bytes of the following records", len(tc.tail)-stream.Len())
			}
		})
	}
}

func TestReplayConsoleRejectsIncompletePayload(t *testing.T) {
	encoding := replayConsoleUnknown
	data := []byte{10, 0, 0, 0, 's', 0, 'h', 0, 'o', 0}
	if _, err := readReplayConsoleCommand_4D36B3(bytes.NewReader(data), &encoding); err == nil {
		t.Fatal("accepted a truncated console command")
	}
}
