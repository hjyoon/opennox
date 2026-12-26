package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"image"
	"testing"
	"testing/iotest"
	"unsafe"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestReplayPlaybackDeliversClientPacketsAtRecordedFrame(t *testing.T) {
	previousReplay, previousEngine := replay, noxflags.GetEngine()
	t.Cleanup(func() {
		replay = previousReplay
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngine)
	})
	noxflags.ResetEngine()
	noxflags.SetEngine(noxflags.EngineReplayRead)

	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	const keepaliveIndex, mouseIndex, emptyIndex = 3, 7, 15
	keepalivePlayer := s.Players.ResetInd(keepaliveIndex)
	mousePlayer := s.Players.ResetInd(mouseIndex)
	emptyPlayer := s.Players.ResetInd(emptyIndex)
	unit, freeUnit := alloc.NewHigh(server.Object{})
	unit.ObjClass = object.ClassPlayer
	mousePlayer.PlayerUnit = unit
	t.Cleanup(func() {
		mousePlayer.PlayerUnit = nil
		freeUnit()
	})

	wantCursor := image.Pt(1035, 517)
	mousePacket, err := netmsg.Append(nil, &noxnet.MsgMouse{X: uint16(wantCursor.X), Y: uint16(wantCursor.Y)})
	if err != nil {
		t.Fatal(err)
	}
	keepalivePacket := []byte{byte(netmsg.MSG_CODE37)} // GAME.EXE 0051CE77 updates the receive frame.
	var recording []byte
	appendPacket := func(frame uint32, playerIndex ntype.PlayerInd, packet []byte) {
		recording = binary.LittleEndian.AppendUint32(recording, frame)
		recording = append(recording, replayOpClientPacket, byte(playerIndex))
		recording = binary.LittleEndian.AppendUint32(recording, uint32(len(packet)))
		recording = append(recording, packet...)
	}
	const recordedFrame, frameHeaderSize = 42, 5
	appendPacket(recordedFrame, keepaliveIndex, keepalivePacket)
	appendPacket(recordedFrame, mouseIndex, mousePacket)
	firstFrameEnd := len(recording)
	appendPacket(recordedFrame+1, mouseIndex, keepalivePacket)
	secondFrameEnd := len(recording)
	appendPacket(recordedFrame+2, emptyIndex, nil)

	stream := bytes.NewReader(recording)
	replay.playbackReader, replay.playbackError, replay.playbackHeaderReady = stream, nil, false
	s.SetFrame(recordedFrame - 1)
	if err := s.playReplayFrame_4D3580(replayPassPackets); err != nil {
		t.Fatal(err)
	}
	if stream.Len() != len(recording)-frameHeaderSize || keepalivePlayer.LastPacketFrame != 0 {
		t.Fatal("the packet pass consumed input before the recorded frame")
	}

	s.SetFrame(recordedFrame)
	if err := s.playReplayFrame_4D3580(replayPassConsole); err != nil {
		t.Fatal(err)
	}
	if stream.Len() != len(recording)-frameHeaderSize {
		t.Fatal("the console pass consumed a client packet")
	}
	if err := s.playReplayFrame_4D3580(replayPassPackets); err != nil {
		t.Fatal(err)
	}
	if got := keepalivePlayer.LastPacketFrame; got != recordedFrame {
		t.Errorf("replayed keepalive set last packet frame to %d, want %d", got, recordedFrame)
	}
	if got := mousePlayer.CursorVec; got != wantCursor {
		t.Errorf("replayed mouse packet set cursor to %v, want %v", got, wantCursor)
	}
	if replay.playbackFrame_74E74C != recordedFrame+1 || stream.Len() != len(recording)-firstFrameEnd-frameHeaderSize {
		t.Fatal("playback did not stop at the following packet header")
	}

	s.SetFrame(recordedFrame + 1)
	if err := s.playReplayFrame_4D3580(replayPassPackets); err != nil {
		t.Fatal(err)
	}
	if mousePlayer.LastPacketFrame != recordedFrame+1 || stream.Len() != len(recording)-secondFrameEnd-frameHeaderSize {
		t.Error("playback did not deliver the next packet on the following frame")
	}
	s.SetFrame(recordedFrame + 2)
	if err := s.playReplayFrame_4D3580(replayPassPackets); err != nil {
		t.Fatal(err)
	}
	if emptyPlayer.LastPacketFrame != recordedFrame+2 || stream.Len() != 0 {
		t.Error("playback did not deliver the empty packet on its recorded frame")
	}
}

func TestReplayPlaybackPreservesMixedInputLayouts(t *testing.T) {
	previousReplay, previousEngine := replay, noxflags.GetEngine()
	t.Cleanup(func() {
		replay = previousReplay
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngine)
	})
	noxflags.ResetEngine()
	noxflags.SetEngine(noxflags.EngineReplayRead)
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	const recordedFrame = 42
	s.SetFrame(recordedFrame)
	var recording bytes.Buffer
	recording.Write([]byte{recordedFrame, 0, 0, 0, replayOpOpenNoxInputLayout})
	replay.recordingWriter = &recording
	cases := []struct {
		layout       player.InputWireLayout
		body         string
		kind         byte
		spellEndData uint32
		target       uint32
	}{
		{player.InputWireWestwood, westwoodInputBody, replayOpWestwoodClientPacket, 0x1234, 0},
		{player.InputWireOpenNox, openNoxInputBody, replayOpClientPacket, 0x34, 0x1234},
	}
	for i, tc := range cases {
		pl := s.Players.ResetInd(ntype.PlayerInd(i))
		pl.StatusFlags = server.PlayerStatusMapReady
		update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
		unit, free := alloc.NewHigh(server.Object{})
		*update = server.PlayerUpdateData{Player: pl}
		*unit = server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
		pl.PlayerUnit = unit
		t.Cleanup(func() {
			pl.PlayerUnit = nil
			free()
			freeUpdate()
		})
		body, err := hex.DecodeString(tc.body)
		if err != nil {
			t.Fatal(err)
		}
		packet := append([]byte{byte(netmsg.MSG_PLAYER_INPUT), byte(len(body))}, body...)
		packet = append(packet, byte(netmsg.MSG_KEEP_ALIVE))
		start := recording.Len()
		s.recordReplayClientPacket_4D3450(pl.PlayerIndex(), packet, tc.layout)
		if raw := recording.Bytes()[start:]; raw[4] != tc.kind || !bytes.Equal(raw[10:], packet) {
			t.Fatalf("layout %d was recorded as %x", tc.layout, raw)
		}
	}
	replay.playbackReader = bytes.NewReader(recording.Bytes())
	replay.playbackError, replay.playbackHeaderReady = nil, false
	replay.playbackOpenNoxInput = false
	if err := s.dispatchReplayFrame_4D359E(replayPassPackets); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		queue := s.Players.Control.Player(i)
		values := make(map[player.CtrlCode]uint32)
		for control := queue.First(); control != nil; control = queue.Next() {
			values[control.Code] = control.Data
		}
		if len(values) != 7 || values[player.CCSpellPatternEnd] != tc.spellEndData || values[player.CCCastQueuedSpell] != tc.target || values[player.CCCastMostRecentSpell] != tc.target {
			t.Fatalf("replayed layout %d = %v", tc.layout, values)
		}
	}
}

func TestReplayPlaybackSelectsInputLayoutForOverlappingSpellBytes(t *testing.T) {
	previousReplay := replay
	t.Cleanup(func() { replay = previousReplay })
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	const frame, index = 42, 6
	s.SetFrame(frame)
	pl := s.Players.ResetInd(index)
	pl.StatusFlags = server.PlayerStatusMapReady
	update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	unit, freeUnit := alloc.NewHigh(server.Object{})
	*update = server.PlayerUpdateData{Player: pl}
	*unit = server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	pl.PlayerUnit = unit
	t.Cleanup(func() {
		pl.PlayerUnit = nil
		freeUnit()
		freeUpdate()
	})
	// GAME.EXE's decoder 0051AAA0 delivers CastQueuedSpell and Action.
	// The OpenNox layout instead has a single CastQueuedSpell with target 6.
	packet := []byte{byte(netmsg.MSG_PLAYER_INPUT), 8, 29, 0, 0, 0, 6, 0, 0, 0}
	for _, tc := range []struct {
		name           string
		kind           byte
		legacyOverride bool
		target         uint32
		action         bool
	}{
		{name: "original", kind: replayOpClientPacket, action: true},
		{name: "older OpenNox", kind: replayOpClientPacket, legacyOverride: true, target: 6},
		{name: "explicit Westwood packet", kind: replayOpWestwoodClientPacket, legacyOverride: true, action: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queue := s.Players.Control.Player(index)
			queue.Reset()
			recording := []byte{frame, 0, 0, 0, tc.kind, index, byte(len(packet)), 0, 0, 0}
			replay.playbackReader = bytes.NewReader(append(recording, packet...))
			replay.playbackError, replay.playbackHeaderReady = nil, false
			replay.playbackOpenNoxInput = tc.legacyOverride
			if err := s.dispatchReplayFrame_4D359E(replayPassPackets); err != nil {
				t.Fatal(err)
			}
			first := queue.First()
			if first == nil || first.Code != player.CCCastQueuedSpell || first.Data != tc.target {
				t.Fatalf("queued spell = %+v, want target %d", first, tc.target)
			}
			next := queue.Next()
			if tc.action {
				if next == nil || next.Code != player.CCAction || next.Data != 0 {
					t.Fatalf("second control = %+v, want Action", next)
				}
				next = queue.Next()
			}
			if next != nil {
				t.Fatalf("unexpected extra control %+v", next)
			}
		})
	}
}

func TestReplayRecordsSlotBeforePlayerCreation(t *testing.T) {
	previousReplay, previousEngine := replay, noxflags.GetEngine()
	previousServer := noxServer
	t.Cleanup(func() {
		replay = previousReplay
		noxServer = previousServer
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngine)
	})
	noxflags.ResetEngine()
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	var recording bytes.Buffer
	replay.recordingWriter = &recording
	s := &Server{Server: new(server.Server)}
	noxServer = s
	const index, frame = 6, 42
	s.SetFrame(frame)
	packet := []byte{byte(netmsg.MSG_CODE37)}
	if s.Players.ByInd(index) != nil || !s.processClientPacket_51BAD0(index, packet) {
		t.Fatal("the pre-admission packet did not reach the recorder")
	}
	want := binary.LittleEndian.AppendUint32(nil, frame)
	want = append(want, replayOpClientPacket, index)
	want = binary.LittleEndian.AppendUint32(want, uint32(len(packet)))
	want = append(want, packet...)
	if !bytes.Equal(recording.Bytes(), want) {
		t.Fatalf("recorded %x, want %x", recording.Bytes(), want)
	}
}

func TestReplayRecordsStreamKeyDrawAtRecordedFrame(t *testing.T) {
	previousReplay, previousEngine := replay, noxflags.GetEngine()
	t.Cleanup(func() {
		replay = previousReplay
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngine)
	})
	noxflags.ResetEngine()
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	const frame, seed = 42, 4095
	s.SetFrame(frame)
	s.Rand.Logic.Reset(seed)
	var recording bytes.Buffer
	replay.recordingWriter = &recording
	if key := s.generateStreamKey_553B3F(1, 255); key < 1 || key > 255 || s.Rand.Logic.Index() != 0 {
		t.Fatalf("live key %d, RNG index %d", key, s.Rand.Logic.Index())
	}
	if want := []byte{frame, 0, 0, 0, replayOpStreamKeyRandom}; !bytes.Equal(recording.Bytes(), want) {
		t.Fatalf("stream key record = %x, want %x", recording.Bytes(), want)
	}
	const slot = 3
	pl := s.Players.ResetInd(slot)
	s.recordReplayClientPacket_4D3450(slot, []byte{byte(netmsg.MSG_CODE37)}, player.InputWireOpenNox)
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
	noxflags.SetEngine(noxflags.EngineReplayRead)
	s.Rand.Logic.Reset(seed)
	replay.playbackReader = bytes.NewReader(recording.Bytes())
	replay.playbackError, replay.playbackHeaderReady = nil, false
	s.SetFrame(frame - 1)
	if err := s.dispatchReplayFrame_4D359E(replayPassPackets); err != nil || s.Rand.Logic.Index() != seed {
		t.Fatalf("draw applied ahead of its frame, index=%d, err=%v", s.Rand.Logic.Index(), err)
	}
	s.SetFrame(frame)
	if err := s.dispatchReplayFrame_4D359E(replayPassConsole); err != nil || s.Rand.Logic.Index() != seed {
		t.Fatalf("console pass consumed the draw, index=%d, err=%v", s.Rand.Logic.Index(), err)
	}
	if err := s.dispatchReplayFrame_4D359E(replayPassPackets); err != nil || s.Rand.Logic.Index() != 0 || pl.LastPacketFrame != frame {
		t.Fatalf("draw or following packet was lost, index=%d frame=%d err=%v", s.Rand.Logic.Index(), pl.LastPacketFrame, err)
	}
}

func TestReplayPlaybackAppliesCompletePlayerOptions(t *testing.T) {
	previousReplay, previousEngine := replay, noxflags.GetEngine()
	t.Cleanup(func() {
		replay = previousReplay
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngine)
	})
	noxflags.ResetEngine()
	noxflags.SetEngine(noxflags.EngineReplayRead)

	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	const initialIndex, recordedIndex = 7, 4095
	want := PlayerOpts{Screen: image.Pt(1024, 768), Serial: "test-serial", JoinFlags: 0x81}
	optionsBytes, err := want.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	record := binary.LittleEndian.AppendUint32(nil, recordedIndex)
	record = append(record, optionsBytes...)

	for _, truncatedSize := range []int{3, len(record) - 1} {
		options := PlayerOpts{Serial: "current-serial"}
		s.Rand.Logic.Reset(initialIndex)
		replay.playbackReader = bytes.NewReader(record[:truncatedSize])
		if err := s.syncReplayPlayerOptions_4D3860(&options); err == nil {
			t.Fatalf("accepted a replay prelude with %d of %d bytes", truncatedSize, len(record))
		}
		if options.Serial != "current-serial" || s.Rand.Logic.Index() != initialIndex {
			t.Fatalf("applied an incomplete replay prelude of %d bytes", truncatedSize)
		}
	}

	var options PlayerOpts
	replay.playbackReader = iotest.OneByteReader(bytes.NewReader(record))
	if err := s.syncReplayPlayerOptions_4D3860(&options); err != nil {
		t.Fatal(err)
	}
	if options.Screen != want.Screen || options.Serial != want.Serial || options.JoinFlags != want.JoinFlags ||
		s.Rand.Logic.Index() != recordedIndex {
		t.Fatalf("unexpected options or logic RNG index from the complete replay prelude: %+v, %d", options, s.Rand.Logic.Index())
	}
}
