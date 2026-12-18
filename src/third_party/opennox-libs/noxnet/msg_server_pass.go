package noxnet

import (
	"encoding/binary"
	"io"
	"slices"
	"unicode/utf16"

	"github.com/opennox/libs/noxnet/netmsg"
)

func init() {
	netmsg.Register(&MsgServerPass{}, false)
}

// MsgServerPass carries the lobby password from GAME.EXE 0043A09D.
type MsgServerPass struct {
	Reserved byte   // Payload offset 0, which the original sender leaves untouched.
	Pass     string // Payload offsets 1–18, eight UTF-16 words and a terminator.
}

// LobbyPassword stores the original nine UTF-16 words, including the terminator.
// GAME.EXE 0055354E compares the words against the published server settings.
type LobbyPassword [9]uint16

const serverPasswordPayloadSize = 1 + 2*len(LobbyPassword{})

func NewLobbyPassword(words []uint16) LobbyPassword {
	var password LobbyPassword
	words = words[:min(len(words), len(password)-1)]
	if end := slices.Index(words, 0); end >= 0 {
		words = words[:end]
	}
	copy(password[:], words)
	return password
}

func (*LobbyPassword) NetOp() netmsg.Op {
	return netmsg.MSG_SERVER_PASSWORD
}

func (*LobbyPassword) EncodeSize() int {
	return serverPasswordPayloadSize
}

func (p *LobbyPassword) Encode(data []byte) (int, error) {
	if len(data) < serverPasswordPayloadSize {
		return 0, io.ErrShortBuffer
	}
	data[0] = 0
	for i, word := range p[:len(p)-1] {
		binary.LittleEndian.PutUint16(data[1+2*i:], word)
	}
	clear(data[serverPasswordPayloadSize-2 : serverPasswordPayloadSize])
	return serverPasswordPayloadSize, nil
}

func (p *LobbyPassword) Decode(data []byte) (int, error) {
	if len(data) < serverPasswordPayloadSize {
		return 0, io.ErrUnexpectedEOF
	}
	for i := range p {
		p[i] = binary.LittleEndian.Uint16(data[1+2*i:])
	}
	return serverPasswordPayloadSize, nil
}

// Matches compares words through the shared NUL and requires it to be in bounds.
func (p LobbyPassword) Matches(expected [9]uint16) bool {
	for i, word := range p {
		if word != expected[i] {
			return false
		}
		if word == 0 {
			return true
		}
	}
	return false
}

func (*MsgServerPass) NetOp() netmsg.Op {
	return netmsg.MSG_SERVER_PASSWORD
}

func (*MsgServerPass) EncodeSize() int {
	return serverPasswordPayloadSize
}

func (p *MsgServerPass) Encode(data []byte) (int, error) {
	password := NewLobbyPassword(utf16.Encode([]rune(p.Pass)))
	n, err := password.Encode(data)
	if err != nil {
		return n, err
	}
	data[0] = p.Reserved
	return n, nil
}

func (p *MsgServerPass) Decode(data []byte) (int, error) {
	var password LobbyPassword
	n, err := password.Decode(data)
	if err != nil {
		return n, err
	}
	words := password[:]
	if end := slices.Index(words, 0); end >= 0 {
		words = words[:end]
	}
	p.Reserved = data[0]
	p.Pass = string(utf16.Decode(words))
	return n, nil
}
