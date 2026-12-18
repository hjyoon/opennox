package opennox

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	replayOpClientPacket   = 1 // GAME.EXE reads this opcode from 005B7339.
	replayOpMapStart       = 2 // GAME.EXE reads this opcode from 005B733A.
	replayOpConsoleCommand = 3 // GAME.EXE reads this opcode from 005B7338.
	replayOpSessionEnd     = 4 // GAME.EXE reads this opcode from 005B733B.
	// OpenNox records the wire format of legacy peers for offline playback.
	replayOpWestwoodClientPacket = 5
	replayOpStreamKeyRandom      = 6
	replayOpOpenNoxInputLayout   = 7

	replayObserverPlayerID    = 0xFF // GAME.EXE 004D34EE and 004D3551.
	replayOpcodeOffset_74E748 = 0x74E748 - 0x5D4594
	replayFrameOffset_74E74C  = 0x74E74C - 0x5D4594

	replayVersionFamilyMask_4D3751  = 0xFF0000
	replayStockVersionFamily_4D3757 = 0x10000

	// The startup PlayerOpts in a dedicated recording describe an empty
	// local slot. This bit is only written to replay files.
	replayNoLocalPlayer = 0x40
	replayQuestHost     = 0x80
)

type replayPass uint8

const (
	replayPassMapSetup replayPass = iota
	replayPassConsole
	replayPassPackets
)

type replayInitialPlayer struct {
	logicIndex uint32
	options    PlayerOpts
}

func (p replayInitialPlayer) dedicated() bool {
	flags := p.options.JoinFlags
	return flags&^replayQuestHost == replayNoLocalPlayer && p.options == (PlayerOpts{JoinFlags: flags})
}

var (
	replayLog = log.New("replay")
	replay    struct {
		recordingWriter         io.Writer
		recordingHandle_5B7330  io.Closer // PE32 data file offset 0x1B7330.
		playbackReader          io.Reader
		playbackHandle_5B7334   io.Closer // PE32 data file offset 0x1B7334.
		playbackError           error
		playbackOpcode_74E748   byte
		playbackFrame_74E74C    uint32
		playbackHeaderReady     bool // The original tracks the frame and opcode separately at 0074E750 and 0074E754.
		playbackConsoleEncoding replayConsoleEncoding
		playbackOpenNoxInput    bool
	}
)

// startReplayRecording_4D3370 opens the replay recording stream.
// GAME.EXE PE32 file offset 0xD3370.
func (s *Server) startReplayRecording_4D3370(name string) error {
	replayLog.Printf("writing replay to: %q", name)
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	replay.playbackError = nil
	replay.recordingWriter = f
	replay.recordingHandle_5B7330 = f
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	return nil
}

// openReplayPlayback_4D34C0 opens a replay and enters the playback observer.
// GAME.EXE PE32 file offset 0xD34C0.
func (s *Server) openReplayPlayback_4D34C0(name string, oldOpenNoxInput bool) error {
	replayLog.Printf("replaying file: %q", name)
	f, err := os.Open(name)
	if err != nil {
		replay.playbackError = err
		return err
	}
	replay.playbackError = nil
	replay.playbackReader = f
	replay.playbackHandle_5B7334 = f
	replay.playbackHeaderReady = false
	replay.playbackConsoleEncoding = replayConsoleUnknown
	replay.playbackOpenNoxInput = oldOpenNoxInput
	replay.playbackFrame_74E74C = 0
	replay.playbackOpcode_74E748 = 0
	*memmap.PtrUint32(0x5D4594, replayFrameOffset_74E74C) = 0
	*memmap.PtrUint8(0x5D4594, replayOpcodeOffset_74E748) = 0
	noxflags.SetEngine(noxflags.EngineReplayRead)
	observer := s.Players.ByID(replayObserverPlayerID)
	s.PlayerGoObserver(observer, false, true)
	return nil
}

// stopReplayRecording_4D33B0 closes the recording stream and clears its mode.
// GAME.EXE PE32 file offset 0xD33B0.
func (s *Server) stopReplayRecording_4D33B0() {
	if replay.recordingHandle_5B7330 != nil {
		replayLog.Println("recording stopped")
		replay.recordingHandle_5B7330.Close()
		replay.recordingHandle_5B7330 = nil
	}
	replay.recordingWriter = nil
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
}

// recordReplayClientPacket_4D3450 writes the frame, player slot and packet.
// GAME.EXE PE32 file offset 0xD3450.
func (s *Server) recordReplayClientPacket_4D3450(index ntype.PlayerInd, packet []byte, layout player.InputWireLayout) {
	if replay.recordingWriter == nil {
		return
	}
	var recordHeader [10]byte
	binary.LittleEndian.PutUint32(recordHeader[:4], s.Frame())
	recordHeader[4] = replayOpClientPacket
	if layout == player.InputWireWestwood {
		recordHeader[4] = replayOpWestwoodClientPacket
	}
	// GAME.EXE reads the slot from player +0x810. The connection already
	// knows the same slot before the player record is active.
	recordHeader[5] = byte(index)
	binary.LittleEndian.PutUint32(recordHeader[6:], uint32(len(packet)))
	replay.recordingWriter.Write(recordHeader[:])
	replay.recordingWriter.Write(packet)
}

// stopReplayPlayback_4D3530 releases the playback stream and leaves observer
// mode. GAME.EXE PE32 file offset 0xD3530.
func (s *Server) stopReplayPlayback_4D3530() {
	if replay.playbackHandle_5B7334 != nil {
		replayLog.Println("replay stopped")
		replay.playbackHandle_5B7334.Close()
		replay.playbackHandle_5B7334 = nil
	}
	replay.playbackReader = nil
	replay.playbackHeaderReady = false
	replay.playbackConsoleEncoding = replayConsoleUnknown
	replay.playbackOpenNoxInput = false
	noxflags.UnsetEngine(noxflags.EngineReplayRead)
	observer := s.Players.ByID(replayObserverPlayerID)
	legacy.LeaveObserverMode_4E6AA0(observer)
}

// syncReplayPlayerOptions_4D3860 transfers the logic RNG index and the initial
// player options. GAME.EXE PE32 file offset 0xD3860.
func (s *Server) syncReplayPlayerOptions_4D3860(options *PlayerOpts) error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		playerOptions, err := options.MarshalBinary()
		if err != nil {
			return err
		}
		if err := s.writeReplayLogicIndex_415F30(replay.recordingWriter); err != nil {
			return fmt.Errorf("write logic RNG index: %w", err)
		}
		_, err = replay.recordingWriter.Write(playerOptions)
		return err
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.playbackReader != nil {
		initial, err := readReplayInitialPlayer(replay.playbackReader)
		if err != nil {
			return err
		}
		if initial.dedicated() {
			return errors.New("play a dedicated-server recording with opennox-server -replay")
		}
		s.Rand.Logic.Reset(int(initial.logicIndex))
		*options = initial.options
	}
	return nil
}

func readReplayInitialPlayer(reader io.Reader) (replayInitialPlayer, error) {
	logicIndex, err := readReplayLogicIndex_415F50(reader)
	if err != nil {
		return replayInitialPlayer{}, fmt.Errorf("read replay logic RNG index: %w", err)
	}
	var raw [0x99]byte // GAME.EXE 004D38B9 reads the options after the index.
	if _, err := io.ReadFull(reader, raw[:]); err != nil {
		return replayInitialPlayer{}, fmt.Errorf("read replay player options: %w", err)
	}
	initial := replayInitialPlayer{logicIndex: logicIndex}
	if err := initial.options.UnmarshalBinary(raw[:]); err != nil {
		return replayInitialPlayer{}, err
	}
	return initial, nil
}

// writeReplayLogicIndex_415F30 writes the DWORD at original address 0062EFD0.
// GAME.EXE PE32 file offset 0x15F30.
func (s *Server) writeReplayLogicIndex_415F30(writer io.Writer) error {
	var encodedIndex [4]byte
	binary.LittleEndian.PutUint32(encodedIndex[:], uint32(s.Rand.Logic.Index()))
	_, err := writer.Write(encodedIndex[:])
	return err
}

// readReplayLogicIndex_415F50 reads the DWORD serialized for address 0062EFD0.
// GAME.EXE PE32 file offset 0x15F50.
func readReplayLogicIndex_415F50(reader io.Reader) (uint32, error) {
	var encodedIndex [4]byte
	if _, err := io.ReadFull(reader, encodedIndex[:]); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(encodedIndex[:]), nil
}

// prepareReplayMapStart_4D38D0 writes or plays the map-start record before the
// first live server map loads. GAME.EXE PE32 file offset 0xD38D0.
func (s *Server) prepareReplayMapStart_4D38D0() error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		frame := s.Frame()
		mapFilename := legacy.CurrentMapFilename_409B30()
		// GAME.EXE 004D3933 stores the byte count including the C terminator.
		filenameBytes := len(mapFilename) + 1
		record := make([]byte, 0, 6+filenameBytes+4+5)
		record = binary.LittleEndian.AppendUint32(record, frame)
		record = append(record, replayOpMapStart, byte(filenameBytes))
		record = append(record, mapFilename...)
		record = append(record, 0)
		record = binary.LittleEndian.AppendUint32(record, uint32(NOX_CLIENT_VERS_CODE))
		// Westwood and standard OpenNox share a version code. GAME.EXE
		// skips unknown opcodes that have no payload.
		record = binary.LittleEndian.AppendUint32(record, frame)
		record = append(record, replayOpOpenNoxInputLayout)
		_, err := replay.recordingWriter.Write(record)
		return err
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.playbackReader != nil {
		return s.playReplayFrame_4D3580(replayPassMapSetup)
	}
	return nil
}

// readDedicatedReplayMapStart consumes the pre-map record before the first
// dedicated tick. An old packet-only recording lacks this information.
func (s *Server) readDedicatedReplayMapStart() error {
	var recordHeader [5]byte
	if _, err := io.ReadFull(replay.playbackReader, recordHeader[:]); err != nil {
		return fmt.Errorf("read first replay record: %w", err)
	}
	if binary.LittleEndian.Uint32(recordHeader[:4]) != s.Frame() || recordHeader[4] != replayOpMapStart {
		return errors.New("dedicated replay is missing the first map record")
	}
	return s.applyReplayMapStart_4D36FE(replay.playbackReader)
}

// applyReplayMapStart_4D36FE reads the name and version from a map-start record.
func (s *Server) applyReplayMapStart_4D36FE(reader io.Reader) error {
	var field [4]byte
	if _, err := io.ReadFull(reader, field[:1]); err != nil {
		return fmt.Errorf("cannot read init header: %w", err)
	}
	var nameBuffer [255]byte
	filename := nameBuffer[:int(field[0])]
	if _, err := io.ReadFull(reader, filename); err != nil {
		return fmt.Errorf("cannot read map name: %w", err)
	}
	if terminator := bytes.IndexByte(filename, 0); terminator >= 0 {
		filename = filename[:terminator]
	}
	s.setCurrentMapFilename_409D70(string(filename))
	if _, err := io.ReadFull(reader, field[:]); err != nil {
		return fmt.Errorf("cannot read version: %w", err)
	}
	version := binary.LittleEndian.Uint32(field[:])
	if version&replayVersionFamilyMask_4D3751 != replayStockVersionFamily_4D3757 {
		if version != uint32(NOX_CLIENT_VERS_CODE) {
			return errors.New("replay playback error")
		}
		// An accepted non-Westwood version comes from an OpenNox build.
		replay.playbackOpenNoxInput = true
	}
	if stream, ok := reader.(io.ReadSeeker); ok && !replay.playbackOpenNoxInput {
		openNox, err := probeReplayOpenNoxInput(stream)
		if err != nil {
			return fmt.Errorf("restore replay position after checking input format: %w", err)
		}
		replay.playbackOpenNoxInput = openNox
	}
	return nil
}

// recordReplaySessionEnd_4D39B0 writes the gameplay exit marker.
// GAME.EXE PE32 file offset 0xD39B0.
func (s *Server) recordReplaySessionEnd_4D39B0() error {
	return s.recordReplayFrameMarker(replayOpSessionEnd)
}

// generateStreamKey_553B3F preserves the original draw from the game logic RNG.
// The live handshake precedes the recorded game packets and is absent on replay.
func (s *Server) generateStreamKey_553B3F(min, max int) int {
	key := s.Rand.Logic.IntClamp(min, max)
	if err := s.recordReplayFrameMarker(replayOpStreamKeyRandom); err != nil {
		replayLog.Println("recording stream key RNG draw:", err)
	}
	return key
}

func (s *Server) recordReplayFrameMarker(op byte) error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		var buf [5]byte
		binary.LittleEndian.PutUint32(buf[0:4], s.Frame())
		buf[4] = op
		_, err := replay.recordingWriter.Write(buf[:])
		return err
	}
	return nil
}

// dispatchReplayFrame_4D359E reads and applies records for the current tick.
// GAME.EXE PE32 file offset 0xD359E. The frame check is at 004D361D.
func (s *Server) dispatchReplayFrame_4D359E(pass replayPass) error {
	if err := replay.playbackError; err != nil {
		return err
	}
	var recordHeader [5]byte
	if !replay.playbackHeaderReady {
		if _, err := io.ReadFull(replay.playbackReader, recordHeader[:]); err == io.EOF {
			s.stopReplayPlayback_4D3530()
			nox_game_exit_xxx2()
			return nil
		} else if err != nil {
			return fmt.Errorf("cannot read header: %w", err)
		}
		replay.playbackHeaderReady = true
		replay.playbackFrame_74E74C = binary.LittleEndian.Uint32(recordHeader[:4])
		replay.playbackOpcode_74E748 = recordHeader[4]
	}
	var payload []byte
	for s.Frame() == replay.playbackFrame_74E74C {
		switch replay.playbackOpcode_74E748 {
		case replayOpClientPacket, replayOpWestwoodClientPacket:
			if pass == replayPassConsole {
				return nil
			}
			if _, err := io.ReadFull(replay.playbackReader, recordHeader[:]); err != nil {
				return fmt.Errorf("cannot read packet header: %w", err)
			}
			playerIndex := ntype.PlayerInd(recordHeader[0])
			packetSize := int(binary.LittleEndian.Uint32(recordHeader[1:]))
			if cap(payload) < packetSize {
				payload = make([]byte, packetSize)
			} else {
				payload = payload[:packetSize]
			}
			if _, err := io.ReadFull(replay.playbackReader, payload); err != nil {
				return fmt.Errorf("cannot read packet: %w", err)
			}
			// GAME.EXE 004D369D gives the original packet bytes and length to the server.
			layout := player.InputWireWestwood
			if replay.playbackOpcode_74E748 == replayOpClientPacket && replay.playbackOpenNoxInput {
				layout = player.InputWireOpenNox
			}
			s.processClientPacketWithTrace(playerIndex, payload, layout, nil)
		case replayOpMapStart:
			if pass == replayPassConsole {
				return nil
			}
			if err := s.applyReplayMapStart_4D36FE(replay.playbackReader); err != nil {
				return err
			}
		case replayOpConsoleCommand:
			if pass == replayPassMapSetup {
				return nil
			}
			// GAME.EXE 004D36AA skips the body during the packet pass.
			// A frozen frame can record packets before a console command.
			command, err := readReplayConsoleCommand_4D36B3(replay.playbackReader, &replay.playbackConsoleEncoding)
			if err != nil {
				return fmt.Errorf("cannot read replay console command: %w", err)
			}
			execConsoleCmd(context.Background(), command)
		case replayOpSessionEnd:
			if pass == replayPassConsole {
				return nil
			}
			nox_game_exit_xxx2()
		case replayOpStreamKeyRandom:
			if pass == replayPassConsole {
				return nil
			}
			s.Rand.Logic.IntClamp(1, 255)
		case replayOpOpenNoxInputLayout:
			replay.playbackOpenNoxInput = true
		}
		if _, err := io.ReadFull(replay.playbackReader, recordHeader[:]); err != nil {
			replay.playbackHeaderReady = false
			if err == io.EOF {
				return nil // GAME.EXE 004D3803 returns after the last complete record.
			}
			return fmt.Errorf("cannot read header: %w", err)
		}
		replay.playbackFrame_74E74C = binary.LittleEndian.Uint32(recordHeader[:4])
		replay.playbackOpcode_74E748 = recordHeader[4]
	}
	return nil
}

// playReplayFrame_4D3580 runs one playback pass and releases the file on error.
// GAME.EXE PE32 file offset 0xD3580.
func (s *Server) playReplayFrame_4D3580(pass replayPass) error {
	if err := s.dispatchReplayFrame_4D359E(pass); err != nil {
		replayLog.Println(err)
		replay.playbackError = err
		s.stopReplayPlayback_4D3530()
		nox_game_exit_xxx2()
		return err
	}
	return nil
}
