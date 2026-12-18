package noxnet

import (
	"io"
	"strings"

	"github.com/opennox/libs/binenc"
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

const serverPasswordPayloadSize = 19

func (*MsgServerPass) NetOp() netmsg.Op {
	return netmsg.MSG_SERVER_PASSWORD
}

func (*MsgServerPass) EncodeSize() int {
	return serverPasswordPayloadSize
}

func (p *MsgServerPass) Encode(data []byte) (int, error) {
	if len(data) < serverPasswordPayloadSize {
		return 0, io.ErrShortBuffer
	}
	data[0] = p.Reserved
	password, _, _ := strings.Cut(p.Pass, "\x00")
	writeFixedUTF16(data[1:17], password)
	clear(data[17:serverPasswordPayloadSize])
	return serverPasswordPayloadSize, nil
}

func (p *MsgServerPass) Decode(data []byte) (int, error) {
	if len(data) < serverPasswordPayloadSize {
		return 0, io.ErrUnexpectedEOF
	}
	p.Reserved = data[0]
	p.Pass = binenc.CString16(data[1:serverPasswordPayloadSize])
	return serverPasswordPayloadSize, nil
}
