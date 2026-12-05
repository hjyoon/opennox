package server

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

const (
	mapSendPacketSize = 512
	mapSendMaxQueue   = 2
)

type serverMapSend struct {
	s           *Server
	players     [common.MaxPlayers - 1]playerMapSend
	mapName     string
	mapPath     string
	currentData []byte // immutable, retained by active transfers
	activeCnt   int

	OnEndReceive func(pli ntype.PlayerInd)
}

func (s *serverMapSend) init(srv *Server) {
	s.s = srv
}

type playerMapSend struct {
	PlayerInd ntype.PlayerInd
	Active    bool
	MapName   string
	Data      []byte
	Sequence  uint32
	SentSize  int
	Start     time.Duration
}

func (s *serverMapSend) Active() int {
	return s.activeCnt
}

func (p *playerMapSend) Clear(pli ntype.PlayerInd) {
	if p == nil {
		return
	}
	*p = playerMapSend{
		PlayerInd: pli,
		Sequence:  1,
	}
}

func (s *serverMapSend) CountQueued(pli ntype.PlayerInd) int {
	nind := s.players[pli].PlayerInd
	if nind == 0 || pli >= 32 {
		return 0
	}
	return s.s.NetStr.ConnByPlayerInd(nind).ReliableInQueue(netmsg.MSG_MAP_SEND_START, netmsg.MSG_MAP_SEND_PACKET)
}

func (s *serverMapSend) Reset() {
	s.mapName = ""
	s.mapPath = ""
	s.currentData = nil
	s.activeCnt = 0
	for i := range s.players {
		s.players[i].Clear(ntype.PlayerInd(i))
	}
}

// ClearMapTransferCache_51A100 aborts active sends, then clears the cached map.
// GAME.EXE 0051A100 reads the active count at 0081B83C and releases the
// compressed map buffer at 0081B834 before clearing its size at 0081B838.
func (s *serverMapSend) ClearMapTransferCache_51A100() {
	if s.activeCnt != 0 {
		s.AbortAll(0)
	}
	s.currentData = nil
}

func (s *serverMapSend) abort(p *playerMapSend, errCode byte) {
	if p == nil {
		return
	}
	var buf [2]byte
	buf[0] = byte(netmsg.MSG_MAP_SEND_ABORT)
	buf[1] = byte(errCode)
	s.s.NetStr.ConnByPlayerInd(p.PlayerInd).SendReliable(buf[:2])
	if s.activeCnt != 0 {
		s.activeCnt--
	}
	format := s.s.Strings().GetStringInFile("downloadaborted", "mapsend.c")
	s.s.Print(console.ColorRed, fmt.Sprintf(format, int(p.PlayerInd), errCode))
}

func (s *serverMapSend) SendMore(p *playerMapSend) {
	if p == nil {
		return
	}
	if p.SentSize == 0 {
		if pl := s.s.Players.ByInd(p.PlayerInd); pl != nil {
			format := s.s.Strings().GetStringInFile("Downloadingmap", "mapsend.c")
			format = strings.ReplaceAll(format, "%S", "%s")
			s.s.Print(console.ColorRed, fmt.Sprintf(format, p.MapName, pl.Name()))
		}
		var buf [88]byte
		buf[0] = byte(netmsg.MSG_MAP_SEND_START)
		binary.LittleEndian.PutUint32(buf[4:], uint32(len(p.Data)))
		copy(buf[8:], p.MapName)
		s.s.NetStr.ConnByPlayerInd(p.PlayerInd).SendReliable(buf[:88])
	}
	psz := mapSendPacketSize
	packet := make([]byte, 6+psz)
	if dsz := len(p.Data) - p.SentSize; psz >= dsz {
		psz = dsz
	}
	packet[0] = byte(netmsg.MSG_MAP_SEND_PACKET)
	binary.LittleEndian.PutUint16(packet[2:], uint16(p.Sequence))
	binary.LittleEndian.PutUint16(packet[4:], uint16(psz))
	copy(packet[6:], p.Data[p.SentSize:p.SentSize+psz])
	s.s.NetStr.ConnByPlayerInd(p.PlayerInd).SendReliable(packet[:6+psz])
	p.Sequence++
	p.SentSize += psz
	if p.SentSize < len(p.Data) {
		p.Active = true
		return
	}
	var speed int
	sec := (platform.Ticks() - p.Start).Seconds()
	if sec != 0 {
		speed = int(float64(len(p.Data)) / sec)
	} else {
		speed = len(p.Data)
	}
	if pl := s.s.Players.ByInd(p.PlayerInd); pl != nil {
		format := s.s.Strings().GetStringInFile("downloaddone", "mapsend.c")
		s.s.Print(console.ColorRed, fmt.Sprintf(format, p.SentSize, p.Sequence-1, speed, int(sec), pl.Name()))
	}
	if s.activeCnt != 0 {
		s.activeCnt--
	}
	format := s.s.Strings().GetStringInFile("InProgress", "mapsend.c")
	s.s.Print(console.ColorRed, fmt.Sprintf(format, s.activeCnt))
	p.Clear(p.PlayerInd)
}

func (s *serverMapSend) AbortAll(errCode byte) {
	for i := range s.players {
		it := &s.players[i]
		if !it.Active {
			continue
		}
		it.Active = false
		s.abort(it, errCode)
		it.Clear(ntype.PlayerInd(i))
	}
}

func (s *serverMapSend) EndReceive(pli ntype.PlayerInd) {
	if s.OnEndReceive != nil {
		s.OnEndReceive(s.players[pli].PlayerInd)
	}
}

func (s *serverMapSend) StartSendShared(pli ntype.PlayerInd) {
	p := &s.players[pli]
	if p.Active {
		str := s.s.Strings().GetStringInFile("Sending", "mapsend.c")
		s.s.Print(console.ColorRed, str)
		return
	}
	s.activeCnt++
	if s.currentData == nil {
		if err := s.ReadMapFile(); err != nil {
			s.abort(p, 1)
			return
		}
	}
	p.Active = true
	p.MapName = s.mapName
	p.Data = s.currentData
	p.Sequence = 1
	p.SentSize = 0
	p.Start = platform.Ticks()
}

func (s *serverMapSend) SetMapFile(path string) {
	s.mapPath = path
	s.currentData = nil
}

func (s *serverMapSend) ReadMapFile() error {
	s.mapName = s.s.CurrentMapFilename_409B30()
	s.currentData = nil
	if s.mapName == "" || s.mapPath == "" {
		str := s.s.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.s.Print(console.ColorRed, str)
		return errors.New("compress fail: no loaded map")
	}
	data, err := mapSendData(s.mapPath)
	if err != nil {
		str := s.s.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.s.Print(console.ColorRed, str)
		return fmt.Errorf("compress fail: %w", err)
	}
	s.currentData = data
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

func (s *serverMapSend) Update() {
	if s.activeCnt == 0 {
		return
	}
	for i := range s.players {
		it := &s.players[i]
		if !it.Active {
			continue
		}
		if s.CountQueued(ntype.PlayerInd(i)) <= mapSendMaxQueue {
			s.SendMore(it)
		}
	}
}

func (s *serverMapSend) Cancel(pli ntype.PlayerInd) {
	p := &s.players[pli]
	if p.Active && s.activeCnt != 0 {
		s.activeCnt--
	}
	p.Clear(pli)
	if pl := s.s.Players.ByInd(pli); pl != nil {
		format := s.s.Strings().GetStringInFile("downloadcancelled", "mapsend.c")
		s.s.Print(console.ColorRed, fmt.Sprintf(format, pl.Name()))
	}
}
