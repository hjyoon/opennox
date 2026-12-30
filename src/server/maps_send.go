package server

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/ifs"
	netmapsend "github.com/opennox/libs/noxnet/mapsend"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

const (
	mapSendBlockBytes_519858  = 512 // GAME.EXE initializes the record's block size.
	mapSendQueuedLimit_519861 = 2   // GAME.EXE 005199C5 reads the queue threshold.
)

type serverMapSend struct {
	server                    *Server
	playerTransfers_81B260    [common.MaxPlayers - 1]playerMapSend // GAME.EXE 00519874 starts the PE32 records at 0x81B260.
	currentMapFilename_81B210 string                               // GAME.EXE 0051A070 copies the map name used by 00519A69.
	sourceMapPath             string
	compressedMap_81B834      []byte // GAME.EXE 00519B0F reads shared data. Active Go transfers retain this snapshot.
	activeTransfers_81B83C    int    // GAME.EXE 0051A130 reads the active transfer count.

	OnEndReceive func(playerIndex ntype.PlayerInd)
}

func (s *serverMapSend) init(server *Server) {
	s.server = server
}

// GAME.EXE 00519830 initializes a 0x30-byte PE32 record per remote player.
type playerMapSend struct {
	playerIndex     ntype.PlayerInd // PE32 +0x00, initialized at 00519841.
	active          bool            // PE32 +0x02, set at 00519D9F.
	mapFilename     string          // Go retains the offered filename with the compressed snapshot.
	compressedMap   []byte          // PE32 +0x08 is the private buffer. Shared transfers use 0081B834.
	nextBlock       uint32          // PE32 +0x10, initialized to 1 at 00519851.
	queuedBytes     int             // PE32 +0x18, advanced at 00519B52.
	startedAtMillis uint64          // PE32 +0x28, recorded at 00519DC0.
}

// Active returns the live transfer count at 0081B83C. GAME.EXE PE32 file offset 0x11A130.
func (s *serverMapSend) Active() int {
	return s.activeTransfers_81B83C
}

// clearPlayerMapSend_519830 resets the transfer record to its first block.
// GAME.EXE PE32 file offset 0x119830.
func (transfer *playerMapSend) clearPlayerMapSend_519830(playerIndex ntype.PlayerInd) {
	if transfer == nil {
		return
	}
	*transfer = playerMapSend{
		playerIndex: playerIndex,
		nextBlock:   1,
	}
}

// CountQueued counts reliable map offers and blocks on the player's stream.
// GAME.EXE 005199B7 passes the next transfer record to 00519930. For the
// last remote slot, that reads the low byte of the shared-start counter at
// 0081B830. OpenNox derives the stream index directly from the player slot.
func (s *serverMapSend) CountQueued(playerIndex ntype.PlayerInd) int {
	if playerIndex < 0 || int(playerIndex) >= len(s.playerTransfers_81B260) {
		return 0
	}
	peer := s.server.NetStr.ConnByPlayerInd(playerIndex)
	if peer == nil {
		return 0
	}
	return peer.ReliableInQueue(netmsg.MSG_MAP_SEND_START, netmsg.MSG_MAP_SEND_PACKET)
}

// ResetMapTransferTable_519870 resets the 31 remote slots and shared archive.
// The map selection is updated when the next archive is loaded.
// GAME.EXE PE32 file offset 0x119870.
func (s *serverMapSend) ResetMapTransferTable_519870() {
	s.compressedMap_81B834 = nil
	s.activeTransfers_81B83C = 0
	for slot := range s.playerTransfers_81B260 {
		s.playerTransfers_81B260[slot].clearPlayerMapSend_519830(ntype.PlayerInd(slot))
	}
}

// Reset clears the transfer table and the Go archive selection.
func (s *serverMapSend) Reset() {
	s.ResetMapTransferTable_519870()
	s.currentMapFilename_81B210 = ""
	s.sourceMapPath = ""
}

// ClearMapTransferCache_51A100 aborts active sends, then clears the cached map.
// GAME.EXE PE32 file offset 0x11A100 reads the active count at 0081B83C and releases the
// compressed map buffer at 0081B834 before clearing its size at 0081B838.
func (s *serverMapSend) ClearMapTransferCache_51A100() {
	if s.activeTransfers_81B83C != 0 {
		s.AbortAll(0)
	}
	s.compressedMap_81B834 = nil
}

// sendMapTransferAbort_519C80 sends MSG_MAP_SEND_ABORT with its reason code.
// GAME.EXE PE32 file offset 0x119C80.
func (s *serverMapSend) sendMapTransferAbort_519C80(transfer *playerMapSend, reason byte) {
	if transfer == nil {
		return
	}
	// GAME.EXE 005198C8 marks the slot inactive before invoking the sender.
	wasActive := transfer.active
	transfer.active = false
	s.server.NetStr.ConnByPlayerInd(transfer.playerIndex).SendReliableMsg(&netmapsend.MsgMapSendAbort{Code: reason})
	if wasActive && s.activeTransfers_81B83C != 0 {
		s.activeTransfers_81B83C--
	}
	format := s.server.Strings().GetStringInFile("downloadaborted", "mapsend.c")
	s.server.Print(console.ColorRed, fmt.Sprintf(format, int(transfer.playerIndex), reason))
}

// SendMore queues the optional offer and one block. GAME.EXE PE32 file offset 0x1199F0.
func (s *serverMapSend) SendMore(transfer *playerMapSend) {
	if transfer == nil {
		return
	}
	peer := s.server.NetStr.ConnByPlayerInd(transfer.playerIndex)
	if peer == nil {
		s.ReleasePlayerTransfer(transfer.playerIndex)
		return
	}
	if transfer.queuedBytes == 0 {
		if player := s.server.Players.ByInd(transfer.playerIndex); player != nil {
			format := s.server.Strings().GetStringInFile("Downloadingmap", "mapsend.c")
			format = strings.ReplaceAll(format, "%S", "%s")
			s.server.Print(console.ColorRed, fmt.Sprintf(format, transfer.mapFilename, player.Name()))
		}
		// GAME.EXE 00519A69 reads the current shared name. Use the name
		// saved with this player's archive so the offer and blocks agree.
		peer.SendReliableMsg(&netmapsend.MsgMapSendStart{
			MapSize: uint32(len(transfer.compressedMap)),
			MapName: binenc.String{Value: transfer.mapFilename},
		})
	}
	transfer.queueMapBlock_519AAF(peer.SendReliableMsg)
	if transfer.queuedBytes < len(transfer.compressedMap) {
		transfer.active = true
		return
	}
	nowMillis := uint64(platform.Ticks().Milliseconds())
	elapsedSeconds, bytesPerSecond := mapSendStatistics_519B83(uint32(len(transfer.compressedMap)), transfer.startedAtMillis, nowMillis)
	if player := s.server.Players.ByInd(transfer.playerIndex); player != nil {
		format := s.server.Strings().GetStringInFile("downloaddone", "mapsend.c")
		s.server.Print(console.ColorRed, fmt.Sprintf(format, int32(transfer.queuedBytes), int32(transfer.nextBlock-1), int32(bytesPerSecond), int32(elapsedSeconds), player.Name()))
	}
	if s.activeTransfers_81B83C != 0 {
		s.activeTransfers_81B83C--
	}
	format := s.server.Strings().GetStringInFile("InProgress", "mapsend.c")
	s.server.Print(console.ColorRed, fmt.Sprintf(format, s.activeTransfers_81B83C))
	transfer.clearPlayerMapSend_519830(transfer.playerIndex)
}

// queueMapBlock_519AAF builds the block from the current offset. GAME.EXE
// 00519B4C rereads the offset after the send and adds the transmitted length.
func (transfer *playerMapSend) queueMapBlock_519AAF(send func(netmsg.Message) (int, error)) {
	offset := transfer.queuedBytes
	blockBytes := min(mapSendBlockBytes_519858, len(transfer.compressedMap)-offset)
	_, _ = send(&netmapsend.MsgMapSendPacket{
		Block: uint16(transfer.nextBlock),
		Data:  transfer.compressedMap[offset : offset+blockBytes],
	})
	transfer.nextBlock++
	transfer.queuedBytes += blockBytes
}

// mapSendStatistics_519B83 divides the unsigned millisecond difference by
// 1000 and uses the low DWORD of the result when dividing the archive size.
func mapSendStatistics_519B83(size uint32, startedMillis, nowMillis uint64) (elapsedSeconds, bytesPerSecond uint32) {
	elapsedSeconds = uint32((nowMillis - startedMillis) / 1000)
	bytesPerSecond = size
	if elapsedSeconds != 0 {
		bytesPerSecond /= elapsedSeconds
	}
	return elapsedSeconds, bytesPerSecond
}

// AbortAll sends an abort for each active slot and then resets its record.
// GAME.EXE PE32 file offset 0x1198B0.
func (s *serverMapSend) AbortAll(reason byte) {
	for slot := range s.playerTransfers_81B260 {
		transfer := &s.playerTransfers_81B260[slot]
		if !transfer.active {
			continue
		}
		s.sendMapTransferAbort_519C80(transfer, reason)
		transfer.clearPlayerMapSend_519830(ntype.PlayerInd(slot))
	}
}

// EndReceive marks object synchronization after the client's map receipt.
// GAME.EXE PE32 file offset 0x119E80.
func (s *serverMapSend) EndReceive(playerIndex ntype.PlayerInd) {
	// GAME.EXE 00519E86 refreshes the player record's slot before dispatch.
	s.server.Players.ByInd(playerIndex)
	if s.OnEndReceive != nil {
		s.OnEndReceive(s.playerTransfers_81B260[playerIndex].playerIndex)
	}
}

// StartSendShared schedules the current map for a remote player.
// GAME.EXE PE32 file offset 0x119D20.
func (s *serverMapSend) StartSendShared(playerIndex ntype.PlayerInd) {
	transfer := &s.playerTransfers_81B260[playerIndex]
	if transfer.active {
		message := s.server.Strings().GetStringInFile("Sending", "mapsend.c")
		s.server.Print(console.ColorRed, message)
		return
	}
	transfer.playerIndex = playerIndex
	if s.compressedMap_81B834 == nil {
		if err := s.ReadMapFile(); err != nil {
			s.sendMapTransferAbort_519C80(transfer, 1)
			return
		}
	}
	s.activeTransfers_81B83C++
	transfer.active = true
	transfer.mapFilename = s.currentMapFilename_81B210
	transfer.compressedMap = s.compressedMap_81B834
	transfer.nextBlock = 1
	transfer.queuedBytes = 0
	transfer.startedAtMillis = uint64(platform.Ticks().Milliseconds())
	if s.server != nil {
		// GAME.EXE 00519DC7 refreshes the roster slot after reading the clock.
		s.server.Players.ByInd(playerIndex)
	}
}

func (s *serverMapSend) SetMapFile(mapPath string) {
	s.sourceMapPath = mapPath
	s.compressedMap_81B834 = nil
}

// ReadMapFile prepares the shared map payload. GAME.EXE PE32 file offset 0x119EB0.
func (s *serverMapSend) ReadMapFile() error {
	s.currentMapFilename_81B210 = s.server.CurrentMapFilename_409B30()
	s.compressedMap_81B834 = nil
	if s.currentMapFilename_81B210 == "" || s.sourceMapPath == "" {
		message := s.server.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.server.Print(console.ColorRed, message)
		return errors.New("compress fail: no loaded map")
	}
	archive, err := mapSendData(s.sourceMapPath)
	if err != nil {
		message := s.server.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.server.Print(console.ColorRed, message)
		return fmt.Errorf("compress fail: %w", err)
	}
	s.compressedMap_81B834 = archive
	return nil
}

func mapSendData(mapPath string) ([]byte, error) {
	mapPath = ifs.Normalize(mapPath)
	mapData, err := os.ReadFile(mapPath)
	if err != nil {
		return nil, err
	}
	nxzPath := strings.TrimSuffix(mapPath, filepath.Ext(mapPath)) + ".nxz"
	if data, err := os.ReadFile(ifs.Normalize(nxzPath)); err == nil && len(data) >= 4 &&
		uint64(binary.LittleEndian.Uint32(data[:4])) == uint64(len(mapData)) {
		if decoded, err := cnxz.Decode(data); err == nil && bytes.Equal(decoded, mapData) {
			return data, nil
		}
	}
	return cnxz.Encode(mapData)
}

// Update advances each active transfer once its reliable queue can accept a block.
// GAME.EXE PE32 file offset 0x119990.
func (s *serverMapSend) Update() {
	if s.activeTransfers_81B83C == 0 {
		return
	}
	for slot := range s.playerTransfers_81B260 {
		transfer := &s.playerTransfers_81B260[slot]
		if !transfer.active {
			continue
		}
		if s.CountQueued(ntype.PlayerInd(slot)) <= mapSendQueuedLimit_519861 {
			s.SendMore(transfer)
		}
	}
}

// ReleasePlayerTransfer clears the map send state for a departing remote slot.
func (s *serverMapSend) ReleasePlayerTransfer(playerIndex ntype.PlayerInd) {
	if playerIndex < 0 || int(playerIndex) >= len(s.playerTransfers_81B260) {
		return
	}
	transfer := &s.playerTransfers_81B260[playerIndex]
	if transfer.active && s.activeTransfers_81B83C != 0 {
		s.activeTransfers_81B83C--
	}
	transfer.clearPlayerMapSend_519830(playerIndex)
}

// Cancel drops the player's transfer. GAME.EXE PE32 file offset 0x119DE0.
func (s *serverMapSend) Cancel(playerIndex ntype.PlayerInd) {
	s.ReleasePlayerTransfer(playerIndex)
	if player := s.server.Players.ByInd(playerIndex); player != nil {
		format := s.server.Strings().GetStringInFile("downloadcancelled", "mapsend.c")
		s.server.Print(console.ColorRed, fmt.Sprintf(format, player.Name()))
	}
}
