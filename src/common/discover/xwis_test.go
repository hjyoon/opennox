package discover

import (
	"testing"

	"github.com/opennox/xwis"
)

func TestXWISRoomHostName(t *testing.T) {
	for _, tc := range []struct {
		channel, want string
	}{
		{"#Westwood's_game", "Westwood"},
		{"#Alice's_game", "Alice"},
		{"#KnightO's_game2", "KnightO"},
		{"#lobby", ""},
		{"#'s_game", ""},
		{"", ""},
	} {
		if got := xwisRoomHostName(tc.channel); got != tc.want {
			t.Errorf("host for channel %q = %q, want %q", tc.channel, got, tc.want)
		}
	}
}

func TestXWISServerFilterInfoPreservesAdvertisedRules(t *testing.T) {
	game := &xwis.GameInfo{
		Access: xwis.AccessPrivate, Disallow: xwis.ClassWizard, Resolution: xwis.Res1024x768, LimitRes: true,
		Flags: 0x6000, MapType: xwis.MapTypeQuest, Map: "Estate",
		Unk3: [28]byte{0: 0xFE, 19: 0xEF, 20: 0xFD, 23: 0xDF, 24: 0xFB, 27: 0xBF},
	}
	want := ServerFilterInfo{
		Status: 0x22, Resolution: 0x82, Flags: 0x7000, MapName: "Estate",
		Spells: [20]byte{0: 0xFE, 19: 0xEF}, Weapons: [4]byte{0: 0xFD, 3: 0xDF}, Armor: [4]byte{0: 0xFB, 3: 0xBF},
	}
	if got := xwisServerFilterInfo(game); *got != want {
		t.Errorf("XWIS settings = %+v, want %+v", *got, want)
	}
}
