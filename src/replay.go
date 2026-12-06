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

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	replayOpClientPacket   = 1 // GAME.EXE reads this opcode from 005B7339.
	replayOpMapStart       = 2 // GAME.EXE reads this opcode from 005B733A.
	replayOpConsoleCommand = 3 // GAME.EXE reads this opcode from 005B7338.
	replayOpSessionEnd     = 4 // GAME.EXE reads this opcode from 005B733B.

	replayObserverPlayerID    = 0xFF // GAME.EXE 004D34EE and 004D3551.
	replayOpcodeOffset_74E748 = 0x74E748 - 0x5D4594
	replayFrameOffset_74E74C  = 0x74E74C - 0x5D4594

	replayVersionFamilyMask_4D3751  = 0xFF0000
	replayStockVersionFamily_4D3757 = 0x10000
)

var (
	replayLog = log.New("replay")
	replay    struct {
		recordingWriter        io.Writer
		recordingHandle_5B7330 io.Closer // PE32 data file offset 0x1B7330.
		playbackReader         io.Reader
		playbackHandle_5B7334  io.Closer // PE32 data file offset 0x1B7334.
		openError              error
		playbackOpcode_74E748  byte
		playbackFrame_74E74C   uint32
		playbackHeaderReady    bool // The original tracks the frame and opcode separately at 0074E750 and 0074E754.
	}
)

// startReplayRecording_4D3370 opens the replay recording stream.
// GAME.EXE PE32 file offset 0xD3370.
func (s *Server) startReplayRecording_4D3370(name string) error {
	replayLog.Printf("writing replay to: %q", name)
	f, err := os.Create(name)
	if err != nil {
		replay.openError = err
		return err
	}
	replay.openError = nil
	replay.recordingWriter = f
	replay.recordingHandle_5B7330 = f
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	return nil
}

// openReplayPlayback_4D34C0 opens a replay and enters the playback observer.
// GAME.EXE PE32 file offset 0xD34C0.
func (s *Server) openReplayPlayback_4D34C0(name string) error {
	replayLog.Printf("replaying file: %q", name)
	f, err := os.Open(name)
	if err != nil {
		replay.openError = err
		return err
	}
	replay.openError = nil
	replay.playbackReader = f
	replay.playbackHandle_5B7334 = f
	replay.playbackHeaderReady = false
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

// recordReplayConsoleCommand_4D33E0 writes an OpenNox console record.
// GAME.EXE PE32 file offset 0xD33E0.
func recordReplayConsoleCommand_4D33E0(command string) {
	if replay.recordingWriter == nil || len(command) == 0 {
		return
	}
	var recordHeader [9]byte
	binary.LittleEndian.PutUint32(recordHeader[:4], noxServer.Frame())
	recordHeader[4] = replayOpConsoleCommand
	binary.LittleEndian.PutUint32(recordHeader[5:], uint32(len(command)))
	replay.recordingWriter.Write(recordHeader[:])
	// OpenNox uses UTF-8. The original writer at 004D3436 counts two bytes per UTF-16 code unit.
	replay.recordingWriter.Write([]byte(command))
}

// recordReplayClientPacket_4D3450 writes the frame, player slot and packet.
// GAME.EXE PE32 file offset 0xD3450.
func (s *Server) recordReplayClientPacket_4D3450(player *server.Player, packet []byte) {
	if replay.recordingWriter == nil {
		return
	}
	var recordHeader [10]byte
	binary.LittleEndian.PutUint32(recordHeader[:4], s.Frame())
	recordHeader[4] = replayOpClientPacket
	recordHeader[5] = byte(player.Index()) // Original player slot at PE32 record offset 0x810.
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
		logicIndex, err := readReplayLogicIndex_415F50(replay.playbackReader)
		if err != nil {
			return fmt.Errorf("read logic RNG index: %w", err)
		}
		var playerOptions [0x99]byte // GAME.EXE 004D38B9 reads the options after the index.
		if _, err := io.ReadFull(replay.playbackReader, playerOptions[:]); err != nil {
			return fmt.Errorf("read replay player options: %w", err)
		}
		var decodedOptions PlayerOpts
		if err := decodedOptions.UnmarshalBinary(playerOptions[:]); err != nil {
			return err
		}
		s.Rand.Logic.Reset(int(logicIndex))
		*options = decodedOptions
	}
	return nil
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
		record := make([]byte, 0, 6+filenameBytes+4)
		record = binary.LittleEndian.AppendUint32(record, frame)
		record = append(record, replayOpMapStart, byte(filenameBytes))
		record = append(record, mapFilename...)
		record = append(record, 0)
		record = binary.LittleEndian.AppendUint32(record, uint32(NOX_CLIENT_VERS_CODE))
		_, _ = replay.recordingWriter.Write(record)
		return nil
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.playbackReader != nil {
		return s.playReplayFrame_4D3580(false)
	}
	return nil
}

// recordReplaySessionEnd_4D39B0 writes the gameplay exit marker.
// GAME.EXE PE32 file offset 0xD39B0.
func recordReplaySessionEnd_4D39B0() {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		var buf [5]byte
		binary.LittleEndian.PutUint32(buf[0:4], noxServer.Frame())
		buf[4] = replayOpSessionEnd
		replay.recordingWriter.Write(buf[:])
	}
}

// dispatchReplayFrame_4D359E reads and applies records for the current tick.
// GAME.EXE PE32 file offset 0xD359E. The frame check is at 004D361D.
func (s *Server) dispatchReplayFrame_4D359E(consolePass bool) error {
	if err := replay.openError; err != nil {
		return err
	}
	ctx := context.Background()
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
		case replayOpClientPacket:
			if consolePass {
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
			s.processClientPacket_51BAD0(playerIndex, payload)
		case replayOpMapStart:
			if consolePass {
				return nil
			}
			if _, err := io.ReadFull(replay.playbackReader, recordHeader[:1]); err != nil {
				return fmt.Errorf("cannot read init header: %w", err)
			}
			filenameSize := int(recordHeader[0])
			if cap(payload) < filenameSize {
				payload = make([]byte, filenameSize)
			} else {
				payload = payload[:filenameSize]
			}
			if _, err := io.ReadFull(replay.playbackReader, payload); err != nil {
				return fmt.Errorf("cannot read map name: %w", err)
			}
			filename := payload
			if terminator := bytes.IndexByte(filename, 0); terminator >= 0 {
				filename = filename[:terminator]
			}
			s.setCurrentMapFilename_409D70(string(filename))
			if _, err := io.ReadFull(replay.playbackReader, recordHeader[:4]); err != nil {
				return fmt.Errorf("cannot read version: %w", err)
			}
			versionWord := binary.LittleEndian.Uint32(recordHeader[:4])
			if versionWord&replayVersionFamilyMask_4D3751 != replayStockVersionFamily_4D3757 &&
				versionWord != uint32(NOX_CLIENT_VERS_CODE) {
				nox_game_exit_xxx2()
				return errors.New("replay playback error")
			}
		case replayOpConsoleCommand:
			if consolePass {
				if _, err := io.ReadFull(replay.playbackReader, recordHeader[:4]); err != nil {
					return fmt.Errorf("cannot cmd header: %w", err)
				}
				commandSize := int(binary.LittleEndian.Uint32(recordHeader[:4]))
				if cap(payload) < commandSize {
					payload = make([]byte, commandSize)
				} else {
					payload = payload[:commandSize]
				}
				// OpenNox console payloads use UTF-8.
				if _, err := io.ReadFull(replay.playbackReader, payload); err != nil {
					return fmt.Errorf("cannot cmd: %w", err)
				}
				execConsoleCmd(ctx, string(payload))
			}
		case replayOpSessionEnd:
			if consolePass {
				return nil
			}
			nox_game_exit_xxx2()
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
func (s *Server) playReplayFrame_4D3580(consolePass bool) error {
	if err := s.dispatchReplayFrame_4D359E(consolePass); err != nil {
		replayLog.Println(err)
		s.stopReplayPlayback_4D3530()
		nox_game_exit_xxx2()
		return err
	}
	return nil
}
