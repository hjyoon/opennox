package noxnet

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/opennox/libs/player"
)

func TestPlayerInputCodeSharedMetadata(t *testing.T) {
	for raw := range 256 {
		code, shared := CtrlCode(raw), player.CtrlCode(raw)
		if code.DataSize() != shared.DataSize() || code.String() != shared.String() {
			t.Errorf("control %d differs from the shared descriptor", raw)
		}
	}
}

func TestPlayerInputDecodeRejectsIncompleteBody(t *testing.T) {
	msg := MsgPlayerInput{Inputs: []PlayerInput{
		&PlayerInput1{Code: CCOrientation, Val: 31},
		&PlayerInput0{Code: CCAction},
	}}
	wire := make([]byte, msg.EncodeSize())
	if _, err := msg.Encode(wire); err != nil {
		t.Fatal(err)
	}
	var decoded MsgPlayerInput
	if n, err := decoded.Decode(wire); err != nil || n != len(wire) || len(decoded.Inputs) != 2 {
		t.Fatalf("complete frame consumed %d bytes and %d records with error %v", n, len(decoded.Inputs), err)
	}
	shortData := wire[:len(wire)-1]
	shortRecord := bytes.Clone(shortData)
	shortRecord[0] = byte(len(shortRecord) - 1)
	for _, incomplete := range [][]byte{shortData, shortRecord} {
		if n, err := decoded.Decode(incomplete); n != 0 || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("incomplete frame consumed %d bytes with error %v", n, err)
		}
		after := make([]byte, decoded.EncodeSize())
		if _, err := decoded.Encode(after); err != nil || !bytes.Equal(after, wire) {
			t.Fatalf("rejected frame changed the previous complete input: %v", err)
		}
	}
}
