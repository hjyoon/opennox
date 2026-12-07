package opennox

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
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
		{"OpenNox script output", noxnet.MsgText{Flags: noxnet.TextUTF8, Size: 6, Data: []byte("한글")},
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
