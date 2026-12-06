package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"
	"testing/iotest"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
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
	replay.playbackReader, replay.openError, replay.playbackHeaderReady = stream, nil, false
	s.SetFrame(recordedFrame - 1)
	if err := s.playReplayFrame_4D3580(false); err != nil {
		t.Fatal(err)
	}
	if stream.Len() != len(recording)-frameHeaderSize || keepalivePlayer.LastPacketFrame != 0 {
		t.Fatal("the packet pass consumed input before the recorded frame")
	}

	s.SetFrame(recordedFrame)
	if err := s.playReplayFrame_4D3580(true); err != nil {
		t.Fatal(err)
	}
	if stream.Len() != len(recording)-frameHeaderSize {
		t.Fatal("the console pass consumed a client packet")
	}
	if err := s.playReplayFrame_4D3580(false); err != nil {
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
	if err := s.playReplayFrame_4D3580(false); err != nil {
		t.Fatal(err)
	}
	if mousePlayer.LastPacketFrame != recordedFrame+1 || stream.Len() != len(recording)-secondFrameEnd-frameHeaderSize {
		t.Error("playback did not deliver the next packet on the following frame")
	}
	s.SetFrame(recordedFrame + 2)
	if err := s.playReplayFrame_4D3580(false); err != nil {
		t.Fatal(err)
	}
	if emptyPlayer.LastPacketFrame != recordedFrame+2 || stream.Len() != 0 {
		t.Error("playback did not deliver the empty packet on its recorded frame")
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
