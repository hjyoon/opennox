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
	const frame, firstIndex, followingIndex = 41, 4, 5
	firstPlayer := gameServer.Players.ResetInd(firstIndex)
	followingPlayer := gameServer.Players.ResetInd(followingIndex)
	type consoleCall struct {
		text                                   string
		firstPacketFrame, followingPacketFrame uint32
	}
	var calls []consoleCall
	c.Register(&console.Command{Token: "replayprobe", Flags: console.ClientServer, Func: func(_ context.Context, _ *console.Console, args []string) bool {
		if len(args) != 1 {
			t.Fatalf("unexpected console arguments: %q", args)
		}
		calls = append(calls, consoleCall{args[0], firstPlayer.LastPacketFrame, followingPlayer.LastPacketFrame})
		return true
	}})
	for _, tc := range []struct {
		name        string
		encoding    replayConsoleEncoding
		packetFirst bool
	}{
		{"UTF-16LE command first", replayConsoleUTF16LE, false},
		{"UTF-16LE packet first", replayConsoleUTF16LE, true},
		{"UTF-8 command first", replayConsoleUTF8, false},
		{"UTF-8 packet first", replayConsoleUTF8, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			firstPlayer.LastPacketFrame, followingPlayer.LastPacketFrame = 0, 0
			calls = nil
			const command = `replayprobe "한글 😀"`
			keepAlive := []byte{byte(netmsg.MSG_CODE37)}
			var recording bytes.Buffer
			gameServer.SetFrame(frame)
			replay.recordingWriter = &recording
			want := consoleCall{text: "한글 😀"}
			if tc.packetFirst {
				gameServer.recordReplayClientPacket_4D3450(firstIndex, keepAlive, noxplayer.InputWireOpenNox)
				want.firstPacketFrame = frame
			}
			if tc.encoding == replayConsoleUTF16LE {
				recordReplayConsoleCommand_4D33E0(command)
			} else {
				// The older writer stored the number of UTF-8 bytes and no NUL.
				recording.Write(binary.LittleEndian.AppendUint32(nil, frame))
				recording.WriteByte(replayOpConsoleCommand)
				recording.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(command))))
				recording.WriteString(command)
			}
			gameServer.recordReplayClientPacket_4D3450(followingIndex, keepAlive, noxplayer.InputWireOpenNox)
			gameServer.SetFrame(frame + 1)
			gameServer.recordReplayClientPacket_4D3450(followingIndex, keepAlive, noxplayer.InputWireOpenNox)
			replay.playbackReader = bytes.NewReader(recording.Bytes())
			replay.playbackHeaderReady, replay.playbackConsoleEncoding = false, replayConsoleUnknown
			replay.playbackError = nil
			gameServer.SetFrame(frame - 1)
			if err := gameServer.dispatchReplayFrame_4D359E(replayPassConsole); err != nil || len(calls) != 0 {
				t.Fatalf("console command before the recorded frame: calls=%v, err=%v", calls, err)
			}
			gameServer.SetFrame(frame)
			if !tc.packetFirst {
				if err := gameServer.dispatchReplayFrame_4D359E(replayPassMapSetup); err != nil || len(calls) != 0 ||
					replay.playbackOpcode_74E748 != replayOpConsoleCommand {
					t.Fatalf("map setup consumed the console record: calls=%v, err=%v", calls, err)
				}
			}
			if err := gameServer.dispatchReplayFrame_4D359E(replayPassConsole); err != nil {
				t.Fatal(err)
			}
			wantEarly := 1
			if tc.packetFirst {
				wantEarly = 0
			}
			if len(calls) != wantEarly || firstPlayer.LastPacketFrame != 0 || followingPlayer.LastPacketFrame != 0 ||
				replay.playbackOpcode_74E748 != replayOpClientPacket {
				t.Fatalf("console pass calls=%v, first packet=%d, following packet=%d", calls, firstPlayer.LastPacketFrame, followingPlayer.LastPacketFrame)
			}
			if err := gameServer.dispatchReplayFrame_4D359E(replayPassPackets); err != nil {
				t.Fatal(err)
			}
			if len(calls) != 1 || calls[0] != want || replay.playbackConsoleEncoding != tc.encoding {
				t.Fatalf("console calls=%v, encoding=%d, want %+v and %d", calls, replay.playbackConsoleEncoding, want, tc.encoding)
			}
			if followingPlayer.LastPacketFrame != frame || replay.playbackFrame_74E74C != frame+1 {
				t.Fatalf("following client packet received on frame %d, next record is at frame %d", followingPlayer.LastPacketFrame, replay.playbackFrame_74E74C)
			}
			gameServer.SetFrame(frame + 1)
			if err := gameServer.dispatchReplayFrame_4D359E(replayPassPackets); err != nil || followingPlayer.LastPacketFrame != frame+1 || len(calls) != 1 {
				t.Fatalf("next frame packet=%d, console calls=%v, error=%v", followingPlayer.LastPacketFrame, calls, err)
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

func TestProbeReplayOpenNoxInputUsesRecordBoundaries(t *testing.T) {
	const frame, index = 41, 5
	packet := func(kind byte, payload []byte) []byte {
		record := []byte{frame, 0, 0, 0, kind, index}
		record = binary.LittleEndian.AppendUint32(record, uint32(len(payload)))
		return append(record, payload...)
	}
	command := func(count uint32, body []byte) []byte {
		record := []byte{frame, 0, 0, 0, replayOpConsoleCommand}
		record = binary.LittleEndian.AppendUint32(record, count)
		return append(record, body...)
	}
	end := []byte{frame + 1, 0, 0, 0, replayOpSessionEnd}
	marker := []byte{frame, 0, 0, 0, replayOpOpenNoxInputLayout}
	wide := command(3, []byte{'g', 0, 'o', 0, 0, 0})
	narrow := command(2, []byte("go"))
	// The narrower interpretation can reach an apparent end record in the
	// command body. The valid wide command still takes precedence.
	ambiguous := command(8, []byte{'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', replayOpSessionEnd, 0xff, 0, 0})
	for _, tc := range []struct {
		name string
		tail []byte
		want bool
	}{
		{"original with marker bytes inside a packet", append(packet(replayOpClientPacket, marker), end...), false},
		{"original UTF-16 command", append(bytes.Clone(wide), end...), false},
		{"two plausible console formats", append(ambiguous, end...), false},
		{"old UTF-8 console format", append(narrow, end...), true},
		{"original packet followed by an OpenNox-only record", append(packet(replayOpClientPacket, []byte{0x37}), packet(replayOpWestwoodClientPacket, []byte{0x37})...), true},
		{"OpenNox marker after a UTF-16 command", append(bytes.Clone(wide), marker...), true},
		{"truncated OpenNox-only packet", packet(replayOpWestwoodClientPacket, []byte{0x37})[:10], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = "previous records"
			reader := bytes.NewReader(append([]byte(prefix), tc.tail...))
			if _, err := reader.Seek(int64(len(prefix)), 0); err != nil {
				t.Fatal(err)
			}
			got, err := probeReplayOpenNoxInput(reader)
			if err != nil || got != tc.want || reader.Len() != len(tc.tail) {
				t.Fatalf("OpenNox input=%t, unread=%d, err=%v; want %t and %d", got, reader.Len(), err, tc.want, len(tc.tail))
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
