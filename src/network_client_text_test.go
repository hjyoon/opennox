package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/strman"
)

func TestClientTextPacketPreservesWideUnits(t *testing.T) {
	sm := strman.New()
	localizations := filepath.Join(t.TempDir(), "chat.json")
	if err := os.WriteFile(localizations, []byte(`{"entries":[{"id":"Guirank.c:team","vals":[{"str":"Team"}]},{"id":"cdecode.c:Info","vals":[{"str":"안내"}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(localizations); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	for _, unit := range []uint16{0xd83d, 'A', 0xde42, 0, 'B'} {
		raw = binary.LittleEndian.AppendUint16(raw, unit)
	}
	for _, tc := range []struct {
		name   string
		packet noxnet.MsgText
		text   string
		units  []uint16
		source strman.ID
	}{
		{"native team message", noxnet.MsgText{Flags: 4 | noxnet.TextTeam, Size: 5, Data: raw},
			"Team: �A�", []uint16{'T', 'e', 'a', 'm', ':', ' ', 0xd83d, 'A', 0xde42, 0}, ""},
		{"native packet size", noxnet.MsgText{Flags: 4, Size: 2, Data: raw},
			"�A", []uint16{0xd83d, 'A', 0}, ""},
		{"original narrow team message", noxnet.MsgText{Flags: noxnet.TextNarrow | noxnet.TextTeam, Size: 5, Data: []byte("caf\xe9\x00")},
			"Team: café", []uint16{'T', 'e', 'a', 'm', ':', ' ', 'c', 'a', 'f', 'é', 0}, ""},
		{"older OpenNox script output", noxnet.MsgText{Flags: noxnet.TextUTF8, Size: 6, Data: []byte("한글")},
			"한글", []uint16{'한', '글', 0}, ""},
		{"localized notice", noxnet.MsgText{Flags: noxnet.TextLocalized | noxnet.TextTeam, Size: 5, Data: []byte("Info\x00")},
			"안내", []uint16{'안', '내', 0}, "Info"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text, units, source := decodeClientTextMessage_491ABE(&tc.packet, sm)
			if text != tc.text || source != tc.source || !slices.Equal(units, tc.units) {
				t.Fatalf("decoded text %q, units %#x, source %q", text, units, source)
			}
		})
	}
}

func TestScriptChatRewriteUsesOriginalWidePacket(t *testing.T) {
	for _, tc := range []struct {
		name string
		flag noxnet.TextFlags
	}{
		{"global", 0},
		{"team", noxnet.TextTeam},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := noxnet.MsgText{NetCode: 0x1234, Flags: noxnet.TextNarrow | tc.flag, PosX: 8, PosY: 9, Dur: 15}
			setScriptChatText(&msg, "한글")
			want := []byte{byte(msg.NetOp()), 0x34, 0x12, byte(noxnet.TextUTF16 | tc.flag), 8, 0, 9, 0, 3, 15, 0,
				0x5c, 0xd5, 0x00, 0xae, 0, 0}
			wire := make([]byte, 1+msg.EncodeSize())
			wire[0] = byte(msg.NetOp())
			if n, err := msg.Encode(wire[1:]); err != nil || n != len(want)-1 || !bytes.Equal(wire, want) {
				t.Fatalf("packet = %x (%d, %v), want %x", wire, n, err, want)
			}
		})
	}
}

func TestScriptChatRewriteFitsUTF16Size(t *testing.T) {
	for _, tc := range []struct {
		text string
		want string
		size byte
	}{
		{"한\x00글", "한", 2},
		{strings.Repeat("x", 252) + "🙂", strings.Repeat("x", 252) + "🙂", 255},
		{strings.Repeat("x", 253) + "🙂", strings.Repeat("x", 253), 254},
	} {
		var msg noxnet.MsgText
		setScriptChatText(&msg, tc.text)
		if len(msg.Data) != 2*int(tc.size) || msg.Size != tc.size || msg.Text() != tc.want {
			t.Errorf("size = %d, data length = %d, text = %q, want size %d and text %q", msg.Size, len(msg.Data), msg.Text(), tc.size, tc.want)
		}
		if binary.LittleEndian.Uint16(msg.Data[len(msg.Data)-2:]) != 0 {
			t.Error("packet lacks a zero terminator")
		}
	}
}
