package opennox

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestReplayMapStartRecordAndScheduling(t *testing.T) {
	previousReplay, previousEngineFlags := replay, noxflags.GetEngine()
	previousMap, previousDirty := legacy.CurrentMapFilename_409B30(), legacy.ServerSettingsDirty_40A680()
	previousServer := noxServer
	t.Cleanup(func() {
		replay = previousReplay
		noxServer = previousServer
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngineFlags)
		legacy.SetCurrentMapFilename_409D70(previousMap)
		if previousDirty != 0 {
			legacy.MarkServerSettingsDirty_40A670()
		} else {
			legacy.ClearServerSettingsDirty_40A690()
		}
	})
	gameServer := &Server{Server: &server.Server{}}
	noxServer = gameServer
	const recordedFrame = 42

	var recording bytes.Buffer
	replay.recordingWriter = &recording
	noxflags.UnsetEngine(noxflags.EngineReplayRead)
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	gameServer.SetFrame(recordedFrame)
	legacy.SetCurrentMapFilename_409D70("So_LOD.map")
	if err := gameServer.prepareReplayMapStart_4D38D0(); err != nil {
		t.Fatal(err)
	}
	wantRecord := append([]byte{recordedFrame, 0, 0, 0, 2, 11}, "So_LOD.map\x00"...)
	wantRecord = binary.LittleEndian.AppendUint32(wantRecord, uint32(NOX_CLIENT_VERS_CODE))
	wantRecord = append(wantRecord, recordedFrame, 0, 0, 0, 7)
	if !bytes.Equal(recording.Bytes(), wantRecord) {
		t.Fatalf("map-start record = %x, want %x", recording.Bytes(), wantRecord)
	}

	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
	noxflags.SetEngine(noxflags.EngineReplayRead)
	for _, fixture := range []struct {
		name     string
		filename string
		version  uint32
		nextOp   byte
		marked   bool
		openNox  bool
	}{
		{name: "original", filename: "So_LOD.map\x00", version: 0x0001039a, nextOp: replayOpSessionEnd},
		{name: "unmarked OpenNox", filename: "So_Beach.map", version: uint32(NOX_CLIENT_VERS_CODE), nextOp: replayOpSessionEnd, openNox: noxHighRes},
		{name: "old OpenNox with a later key draw", filename: "So_Beach.map", version: 0x0001039a, nextOp: replayOpStreamKeyRandom, openNox: true},
		{name: "new OpenNox", filename: "So_LOD.map\x00", version: 0x0001039a, nextOp: replayOpSessionEnd, marked: true, openNox: true},
		{name: "last complete record", filename: "So_LOD.map\x00", version: uint32(NOX_CLIENT_VERS_CODE), openNox: noxHighRes},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			record := append([]byte{recordedFrame, 0, 0, 0, 2, byte(len(fixture.filename))}, fixture.filename...)
			record = binary.LittleEndian.AppendUint32(record, fixture.version)
			if fixture.marked {
				record = append(record, recordedFrame, 0, 0, 0, 7)
			}
			if fixture.nextOp != 0 {
				record = append(record, recordedFrame+1, 0, 0, 0, fixture.nextOp)
			}
			stream := bytes.NewReader(record)
			replay.playbackReader = stream
			replay.playbackError = nil
			replay.playbackHeaderReady = false
			replay.playbackOpenNoxInput = false
			legacy.SetCurrentMapFilename_409D70("estate.map")
			gameServer.SetFrame(recordedFrame - 1)
			if err := gameServer.prepareReplayMapStart_4D38D0(); err != nil {
				t.Fatal(err)
			}
			if got := legacy.CurrentMapFilename_409B30(); got != "estate.map" || stream.Len() != len(record)-5 {
				t.Fatalf("map-start payload advanced ahead of frame %d, map = %q", recordedFrame, got)
			}
			gameServer.SetFrame(recordedFrame)
			if err := gameServer.playReplayFrame_4D3580(replayPassConsole); err != nil {
				t.Fatal(err)
			}
			if stream.Len() != len(record)-5 {
				t.Fatal("the console pass consumed the map-start payload")
			}
			if err := gameServer.prepareReplayMapStart_4D38D0(); err != nil {
				t.Fatal(err)
			}
			wantMap := strings.TrimSuffix(fixture.filename, "\x00")
			if got := legacy.CurrentMapFilename_409B30(); got != wantMap {
				t.Fatalf("map at recorded frame = %q, want %q", got, wantMap)
			}
			if replay.playbackOpenNoxInput != fixture.openNox {
				t.Fatalf("OpenNox input = %t, want %t", replay.playbackOpenNoxInput, fixture.openNox)
			}
			if stream.Len() != 0 || replay.playbackHeaderReady != (fixture.nextOp != 0) ||
				(fixture.nextOp != 0 && (replay.playbackFrame_74E74C != recordedFrame+1 || replay.playbackOpcode_74E748 != fixture.nextOp)) {
				t.Fatal("playback did not stop at the next record boundary")
			}
		})
	}
}
