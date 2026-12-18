package server

import (
	"bytes"
	"strings"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/internal/netlist"
)

func TestNetPriMsgToPlayerUsesOriginalCStringPrefix4DA2C0(t *testing.T) {
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	const recipient = 5
	const style = 0xa3
	unit := saveLoadingTestUnit419E60(recipient)
	keyAtLimit := strings.Repeat("가", 16)
	for _, tc := range []struct {
		name string
		key  string
		want string
	}{
		{"embedded terminator", "Sign:Intro\x00unused", "Sign:Intro"},
		{"48-byte prefix with trailing data", keyAtLimit + "\x00unused", keyAtLimit},
		{"leading terminator", "\x00unused", ""},
		{"prefix exceeds original limit", keyAtLimit + "x\x00unused", ""},
		{"empty key", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.NetPriMsgToPlayer(unit, strman.ID(tc.key), style)
			var want []byte
			if tc.want != "" {
				want = append([]byte{0xa9, 0x0f, style}, tc.want...)
				want = append(want, 0)
			}
			if got := s.NetList.CopyPacketsA(recipient, netlist.Kind1); !bytes.Equal(got, want) {
				t.Errorf("packet = %x, GAME.EXE = %x", got, want)
			}
		})
	}
}

func TestReadableUseTextStopsAtTheTextField53F7C0(t *testing.T) {
	var fixture struct {
		readable ReadableUseData
		end      byte
	}
	for i := range fixture.readable.Text {
		fixture.readable.Text[i] = 'x'
	}
	fixture.readable.TransientReadState = 0x41414141
	if got := fixture.readable.TextString(); got != strings.Repeat("x", len(fixture.readable.Text)) {
		t.Errorf("unterminated text consumed bytes beyond the field: length %d", len(got))
	}
}
