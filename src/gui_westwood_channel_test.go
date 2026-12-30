package opennox

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodInitialChannelUsesOriginalCountAndRandom_41E810(t *testing.T) {
	world := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	for _, tc := range []struct {
		name     string
		counts   []int
		live     map[string]int
		seed     int
		nextSeed int
		want     string
	}{
		{name: "empty"},
		{name: "first open in list order", counts: []int{25, 24, 0}, want: "#room1"},
		{name: "live count fills the first channel", counts: []int{24, 24}, live: map[string]int{"#room0": 25}, want: "#room1"},
		{name: "live count opens the first channel", counts: []int{25, 24}, live: map[string]int{"#room0": 0}, want: "#room0"},
		{name: "one full channel draws once", counts: []int{25}, nextSeed: 1, want: "#room0"},
		{name: "all full with wrapping seed", counts: []int{25, 25, 25}, seed: 4095, want: "#room2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := westwoodLobbyScreen{roomUsers: tc.live}
			for i, count := range tc.counts {
				st.rooms = append(st.rooms, xwis.Room{ID: fmt.Sprintf("#room%d", i), Users: count})
			}
			world.Rand.Logic.Reset(tc.seed)
			got := st.chooseInitialWestwoodChatChannel_41E810(world.RandomInt415FA0)
			if next := world.Rand.Logic.Index(); got != tc.want || next != tc.nextSeed {
				t.Errorf("channel %q with random index %d, want %q and %d", got, next, tc.want, tc.nextSeed)
			}
		})
	}
}

func TestWestwoodDefaultChannelSendsJoinForSelectedRoom_41E810(t *testing.T) {
	world := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	oldServer := noxServer
	noxServer = &Server{Server: world}
	t.Cleanup(func() { noxServer = oldServer })

	for _, tc := range []struct{ name, previous, want string }{
		{"initial join", "", "#second"},
		{"saved room", "#FIRST", "#first"},
		{"removed saved room", "#missing", "#second"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			account, expectCommand := startWestwoodLobbyTestRelay(t, ctx)
			st := westwoodLobbyScreen{client: account, chat: account.Chat(), lastChannel: tc.previous,
				rooms: []xwis.Room{{ID: "#first", Users: 25}, {ID: "#second", Users: 24}, {ID: "#third", Users: 0}}}
			t.Cleanup(st.cancelRequest)
			st.joinDefaultRoom()
			expectCommand("JOIN " + tc.want)
			expectCommand("NAMES " + tc.want)
		})
	}
}
