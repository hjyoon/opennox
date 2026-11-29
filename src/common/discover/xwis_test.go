package discover

import "testing"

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
