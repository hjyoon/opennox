package noxnet

import (
	"encoding/binary"
	"io"
	"unicode/utf16"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/noxnet/netmsg"
)

func init() {
	netmsg.Register(&MsgServerTryJoin{}, false)
	netmsg.Register(&MsgJoinOK{}, false)
	netmsg.Register(&MsgConnect{}, false)
}

// MsgServerTryJoin is the 97-byte payload built by GAME.EXE 00438A90.
// Offsets exclude the two stream bytes and the opcode.
type MsgServerTryJoin struct {
	Unk0            byte     // 0
	PlayerName      string   // 1-50
	PlayerClass     byte     // 51
	PlayerLevel     byte     // 52
	Serial          string   // 53-76
	Version         uint32   // 77-80
	PrivateTeamID   uint32   // 81-84, GAME.EXE 00438B61
	WOLNickname     [10]byte // 85-94, GAME.EXE 00438B72–00438B7E
	MissingSoloMaps byte     // 95, GAME.EXE 00438B49
	Unk96           byte     // 96
}

func (*MsgServerTryJoin) NetOp() netmsg.Op {
	return netmsg.MSG_SERVER_TRY_JOIN
}

func (*MsgServerTryJoin) EncodeSize() int {
	return 97
}

func (p *MsgServerTryJoin) Encode(data []byte) (int, error) {
	if len(data) < 97 {
		return 0, io.ErrShortBuffer
	}
	data[0] = p.Unk0
	writeFixedUTF16(data[1:51], p.PlayerName)
	data[51] = p.PlayerClass
	data[52] = p.PlayerLevel
	binenc.CStringSet(data[53:77], p.Serial)
	binary.LittleEndian.PutUint32(data[77:81], p.Version)
	binary.LittleEndian.PutUint32(data[81:85], p.PrivateTeamID)
	copy(data[85:95], p.WOLNickname[:])
	data[95] = p.MissingSoloMaps
	data[96] = p.Unk96
	return 97, nil
}

func (p *MsgServerTryJoin) Decode(data []byte) (int, error) {
	if len(data) < 97 {
		return 0, io.ErrUnexpectedEOF
	}
	p.Unk0 = data[0]
	p.PlayerName = binenc.CString16(data[1:51])
	p.PlayerClass = data[51]
	p.PlayerLevel = data[52]
	p.Serial = binenc.CString(data[53:77])
	p.Version = binary.LittleEndian.Uint32(data[77:81])
	p.PrivateTeamID = binary.LittleEndian.Uint32(data[81:85])
	copy(p.WOLNickname[:], data[85:95])
	p.MissingSoloMaps = data[95]
	p.Unk96 = data[96]
	return 97, nil
}

func writeFixedUTF16(field []byte, text string) {
	clear(field)
	words := utf16.Encode([]rune(text))
	for i, word := range words[:min(len(words), len(field)/2)] {
		binary.LittleEndian.PutUint16(field[2*i:], word)
	}
}

type MsgJoinOK struct {
}

func (*MsgJoinOK) NetOp() netmsg.Op {
	return netmsg.MSG_SERVER_JOIN_OK
}

func (*MsgJoinOK) EncodeSize() int {
	return 0
}

func (p *MsgJoinOK) Encode(data []byte) (int, error) {
	return 0, nil
}

func (p *MsgJoinOK) Decode(data []byte) (int, error) {
	return 0, nil
}

type MsgConnect struct {
}

func (*MsgConnect) NetOp() netmsg.Op {
	return netmsg.MSG_SERVER_CONNECT
}

func (*MsgConnect) EncodeSize() int {
	return 0
}

func (p *MsgConnect) Encode(data []byte) (int, error) {
	return 0, nil
}

func (p *MsgConnect) Decode(data []byte) (int, error) {
	return 0, nil
}
