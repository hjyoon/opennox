package discover

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/netip"
	"testing"
	"time"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
)

func TestListWestwoodRoomsKeepsPendingReplyAliveOnCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started := make(chan context.Context, 1)
	reply := make(chan struct{})
	defer close(reply)
	finished := make(chan error, 1)
	go func() {
		_, err := listWestwoodRooms(ctx, func(work context.Context) ([]xwis.Room, error) {
			started <- work
			select {
			case <-work.Done():
				return nil, work.Err()
			case <-reply:
				return nil, nil
			}
		})
		finished <- err
	}()
	select {
	case <-ctx.Done():
		t.Fatal("relay request did not start")
	case work := <-started:
		cancel()
		select {
		case err := <-finished:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("caller error = %v, want canceled", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("caller kept waiting for the reply after canceling")
		}
		if err := work.Err(); err != nil {
			t.Errorf("relay request ended before receiving the reply: %v", err)
		}
	}
}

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

func TestListWestwoodServersPreservesAdvertisedPorts(t *testing.T) {
	ip := netip.MustParseAddr("127.0.0.1")
	rooms := []xwis.Room{
		{ID: "#Delve's_game", Game: &xwis.GameInfo{Addr: ip.String(), Port: 18600, Name: "DELVE lobby", MapType: xwis.MapTypeChat}},
		{ID: "#Tide's_game", Game: &xwis.GameInfo{Addr: ip.String(), Port: 18601, Name: "Undead Tide", MapType: xwis.MapTypeChat}},
		{ID: "#Deep's_game", Game: &xwis.GameInfo{Addr: ip.String(), Port: 18602, Name: "Deep Delve", Map: "dd_3a", MapType: xwis.MapTypeArena}},
		{ID: "#Stock's_game", Game: &xwis.GameInfo{Addr: ip.String(), Name: "Stock Port", MapType: xwis.MapTypeArena}},
	}
	// The old HTTP mirror's default port collides with a real XWIS game.
	mirror := Server{IP: ip, Source: lobbyBackend, Priority: priorityLobby, Game: *lobby.GameFromXWIS(rooms[2].Game)}
	direct := Server{IP: ip, Source: lobbyBackend, Priority: priorityLobby, Game: lobby.Game{
		Address: ip.String(), Port: 18603, Name: "HTTP only",
	}}
	original := backends
	backends = map[string]SearchFunc{lobbyBackend: func(_ context.Context, _ *slog.Logger, out chan<- Server) error {
		out <- mirror
		out <- direct
		return nil
	}}
	t.Cleanup(func() { backends = original })

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	got, err := ListWestwoodServers(ctx, log, func(context.Context) ([]xwis.Room, error) {
		return rooms, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{18590: "Stock Port", 18600: "DELVE lobby", 18601: "Undead Tide", 18602: "Deep Delve", 18603: "HTTP only"}
	if len(got) != len(want) {
		t.Fatalf("got %d rooms, want %d: %+v", len(got), len(want), got)
	}
	for _, s := range got {
		if want[s.Port] != s.Name {
			t.Errorf("port %d: got room %q, want %q", s.Port, s.Name, want[s.Port])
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
