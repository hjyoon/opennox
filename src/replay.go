package opennox

import (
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
	replayOpMsg     = 1
	replayOpInit    = 2
	replayOpConsole = 3
	replayOpFrame   = 4

	replayObserverPlayerID    = 0xFF // GAME.EXE 004D34EE and 004D3551.
	replayOpcodeOffset_74E748 = 0x74E748 - 0x5D4594
	replayFrameOffset_74E74C  = 0x74E74C - 0x5D4594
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
		headerReady            bool // The original tracks the frame and opcode separately at 0074E750 and 0074E754.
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
	replay.headerReady = false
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

func nox_xxx_replaySaveConsole(cmd string) {
	if replay.recordingWriter == nil || len(cmd) == 0 {
		return
	}
	var buf [9]byte
	binary.LittleEndian.PutUint32(buf[0:4], noxServer.Frame())
	buf[4] = replayOpConsole
	binary.LittleEndian.PutUint32(buf[5:9], uint32(len(cmd)))
	replay.recordingWriter.Write(buf[:])
	// TODO: vanilla was writing UTF-16 here
	//       since we are not aware of any replays, we will write UTF-8
	//       we could revisit this by writing a different opcode
	replay.recordingWriter.Write([]byte(cmd))
}

func (s *Server) nox_xxx_replayWriteMSgMB(pl *server.Player, data []byte) {
	if replay.recordingWriter == nil {
		return
	}
	var buf [10]byte
	binary.LittleEndian.PutUint32(buf[0:4], s.Frame())
	buf[4] = replayOpMsg
	buf[5] = byte(pl.Index())
	binary.LittleEndian.PutUint32(buf[6:10], uint32(len(data)))
	replay.recordingWriter.Write(buf[:])
	replay.recordingWriter.Write(data)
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
	replay.headerReady = false
	noxflags.UnsetEngine(noxflags.EngineReplayRead)
	observer := s.Players.ByID(replayObserverPlayerID)
	legacy.LeaveObserverMode_4E6AA0(observer)
}

func nox_xxx_replay_4D3860(pi *PlayerOpts) error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		data, err := pi.MarshalBinary()
		if err != nil {
			return err
		}
		nox_xxx_replayWriteRndCounter_415F30(replay.recordingWriter)
		replay.recordingWriter.Write(data)
		return nil
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.playbackReader != nil {
		data := make([]byte, 153)
		nox_xxx_replayReadeRndCounter_415F50(replay.playbackReader)
		replay.playbackReader.Read(data)
		if err := pi.UnmarshalBinary(data); err != nil {
			return err
		}
		return nil
	}
	return nil
}

func nox_xxx_replayWriteRndCounter_415F30(w io.Writer) {
	i := noxServer.Rand.Logic.Index()
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(i))
	w.Write(buf[:])
}

func nox_xxx_replayReadeRndCounter_415F50(r io.Reader) {
	var buf [4]byte
	r.Read(buf[:])
	i := int(binary.LittleEndian.Uint32(buf[:]))
	noxServer.Rand.Logic.Reset(i)
}

func (s *Server) nox_xxx_replayStartReadingOrSaving_4D38D0() error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		var buf [6]byte
		binary.LittleEndian.PutUint32(buf[0:4], s.Frame())
		buf[4] = replayOpInit
		mapname := legacy.CurrentMapFilename_409B30()
		buf[5] = byte(len(mapname))
		replay.recordingWriter.Write(buf[:])
		replay.recordingWriter.Write([]byte(mapname))
		binary.LittleEndian.PutUint32(buf[0:4], uint32(NOX_CLIENT_VERS_CODE))
		replay.recordingWriter.Write(buf[:4])
		return nil
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.playbackReader != nil {
		return s.nox_xxx_replayTickMB_4D3580_net_playback(false)
	}
	return nil
}

func nox_xxx_replayWriteFrame_4D39B0() {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.recordingWriter != nil {
		var buf [5]byte
		binary.LittleEndian.PutUint32(buf[0:4], noxServer.Frame())
		buf[4] = replayOpFrame
		replay.recordingWriter.Write(buf[:])
	}
}

// The replay dispatcher selects the packet and console passes at GAME.EXE 004D3644 and 004D36AA.
func (s *Server) nox_xxx_replayTickMB(consolePass bool) error {
	if err := replay.openError; err != nil {
		return err
	}
	ctx := context.Background()
	var buf [5]byte
	if !replay.headerReady {
		if _, err := io.ReadFull(replay.playbackReader, buf[:5]); err == io.EOF {
			s.stopReplayPlayback_4D3530()
			nox_game_exit_xxx2()
			return nil
		} else if err != nil {
			return fmt.Errorf("cannot read header: %w", err)
		}
		replay.headerReady = true
		replay.playbackFrame_74E74C = binary.LittleEndian.Uint32(buf[:4])
		replay.playbackOpcode_74E748 = buf[4]
	}
	var data []byte
	for {
		if s.Frame() == replay.playbackFrame_74E74C {
			return nil
		}
		switch replay.playbackOpcode_74E748 {
		case replayOpMsg:
			if consolePass {
				return nil
			}
			if _, err := io.ReadFull(replay.playbackReader, buf[:5]); err != nil {
				return fmt.Errorf("cannot read packet header: %w", err)
			}
			ind := ntype.PlayerInd(buf[0])
			sz := int(binary.LittleEndian.Uint32(buf[1:5]))
			if cap(data) < sz {
				data = make([]byte, sz)
			} else {
				data = data[:sz]
			}
			if _, err := io.ReadFull(replay.playbackReader, data); err != nil {
				return fmt.Errorf("cannot read packet: %w", err)
			}
			s.onPacket(ind, data)
		case replayOpInit:
			if consolePass {
				return nil
			}
			if _, err := io.ReadFull(replay.playbackReader, buf[:1]); err != nil {
				return fmt.Errorf("cannot read init header: %w", err)
			}
			sz := int(buf[0])
			if cap(data) < sz {
				data = make([]byte, sz)
			} else {
				data = data[:sz]
			}
			if _, err := io.ReadFull(replay.playbackReader, data); err != nil {
				return fmt.Errorf("cannot read map name: %w", err)
			}
			s.setCurrentMapFilename_409D70(string(data))
			if _, err := io.ReadFull(replay.playbackReader, buf[:4]); err != nil {
				return fmt.Errorf("cannot read version: %w", err)
			}
			versionWord := binary.LittleEndian.Uint32(buf[0:4])
			if (versionWord & 0xFF0000) != 0x10000 {
				nox_game_exit_xxx2()
				return errors.New("replay playback error")
			}
		case replayOpConsole:
			if consolePass {
				if _, err := io.ReadFull(replay.playbackReader, buf[:4]); err != nil {
					return fmt.Errorf("cannot cmd header: %w", err)
				}
				sz := int(binary.LittleEndian.Uint32(buf[:4]))
				if cap(data) < sz {
					data = make([]byte, sz)
				} else {
					data = data[:sz]
				}
				// TODO: reading as UTF-8 instead of UTF-16
				if _, err := io.ReadFull(replay.playbackReader, data); err != nil {
					return fmt.Errorf("cannot cmd: %w", err)
				}
				execConsoleCmd(ctx, string(data))
			}
		case replayOpFrame:
			if consolePass {
				return nil
			}
			nox_game_exit_xxx2()
		}
		if _, err := io.ReadFull(replay.playbackReader, buf[:5]); err != nil {
			replay.headerReady = false
			return fmt.Errorf("cannot read header: %w", err)
		}
		replay.playbackFrame_74E74C = binary.LittleEndian.Uint32(buf[:4])
		replay.playbackOpcode_74E748 = buf[4]
	}
}

func (s *Server) nox_xxx_replayTickMB_4D3580_net_playback(consolePass bool) error {
	if err := s.nox_xxx_replayTickMB(consolePass); err != nil {
		replayLog.Println(err)
		s.stopReplayPlayback_4D3530()
		nox_game_exit_xxx2()
		return err
	}
	return nil
}
