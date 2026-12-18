package discover

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
)

func TestLobbyRegistrationServerName(t *testing.T) {
	service := lobby.NewLobby()
	httpServer := httptest.NewServer(lobby.NewServer(service))
	defer httpServer.Close()
	client := lobby.NewClientWith(httpServer.URL, httpServer.Client())
	ctx := t.Context()

	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", want: "OpenNox Server"},
		{name: "whitespace only", input: " \t\u3000", want: "OpenNox Server"},
		{name: "padded", input: "  User  Game\u3000", want: "User  Game"},
		{name: "valid", input: "녹스 서버", want: "녹스 서버"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			game := lobby.Game{
				Name: tc.input, Port: 18590, Map: "estate", Mode: lobby.ModeArena, Vers: "1.9.0",
				Players: lobby.PlayersInfo{Max: 8},
			}
			reg := &RegServer{cur: GameInfo{Game: game}}
			host := gameRegHost{s: reg}
			info, err := host.GameInfo(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := client.RegisterGame(ctx, info); err != nil {
				t.Fatal(err)
			}
			games, err := client.ListGames(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(games) != 1 || games[0].Name != tc.want {
				t.Fatalf("registered games = %+v, want one game named %q", games, tc.want)
			}
			if got := reg.info().Name; got != tc.input {
				t.Fatalf("stored name = %q, want %q", got, tc.input)
			}
		})
	}
}

func TestXWISRegistrationUsesSignedInHost(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	http := httptest.NewServer(lobby.NewServer(lobby.NewLobby()))
	defer http.Close()
	oldAddr := LobbyServer
	LobbyServer = http.URL
	defer func() { LobbyServer = oldAddr }()

	relay, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var accept, sessions sync.WaitGroup
	defer func() {
		cancel()
		relay.Close()
		accept.Wait()
		sessions.Wait()
	}()
	type advertisement struct{ login, room, topic string }
	var mu sync.Mutex
	var current advertisement
	published := make(chan advertisement, 2)
	parted := make(chan string, 1)
	accept.Go(func() {
		for {
			conn, err := relay.Accept()
			if err != nil {
				return
			}
			sessions.Go(func() {
				defer conn.Close()
				deadline, _ := ctx.Deadline()
				conn.SetDeadline(deadline)
				var login string
				sc := bufio.NewScanner(conn)
				for sc.Scan() {
					fields := strings.SplitN(sc.Text(), " ", 3)
					switch fields[0] {
					case "NICK":
						login = fields[1]
					case "USER":
						fmt.Fprintf(conn, ":relay 376 %s :End of MOTD\r\n", login)
					case "JOINGAME":
						fmt.Fprintf(conn, ":%s!n@h JOIN :0,0 %s\r\n:relay 366 %s %s :End of names\r\n",
							login, fields[1], login, fields[1])
					case "TOPIC":
						ad := advertisement{login, fields[1], fields[2]}
						mu.Lock()
						current = ad
						mu.Unlock()
						select {
						case published <- ad:
						case <-ctx.Done():
							return
						}
					case "PART":
						mu.Lock()
						current = advertisement{}
						mu.Unlock()
						select {
						case parted <- fields[1]:
						case <-ctx.Done():
							return
						}
					case "LIST":
						mu.Lock()
						ad := current
						mu.Unlock()
						if ad.room != "" {
							fmt.Fprintf(conn, ":relay 326 %s %s 0 0 0 0 0 2130706433 :128:%s\r\n", login, ad.room, ad.topic)
						}
						fmt.Fprintf(conn, ":relay 323 %s :End of list\r\n", login)
					case "QUIT":
						return
					}
				}
			})
		}
	})

	signIn := func(login string) *xwis.Client {
		t.Helper()
		c, err := xwis.NewAccountClientWithAddress(ctx, relay.Addr().String(), login, "abcdefgh")
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	host := signIn("HostA")
	defer host.Close()
	info := GameInfo{
		Game: lobby.Game{
			Name: "Local Match", Port: 18590, Map: "estate", Mode: lobby.ModeArena, Vers: "1.9.0",
			Players: lobby.PlayersInfo{Max: 8},
		},
		XWIS: xwis.GameInfo{
			Name: "Local Match", Map: "estate", MaxPlayers: 32, Resolution: xwis.Res640x480,
			Access: xwis.AccessPrivate, Disallow: xwis.ClassConjurer, LimitRes: true,
		},
	}
	info.XWIS.SetRoomRules(0, [28]byte{})
	reg := NewServerWithXWISClient(info, host)
	defer reg.Close()
	checkPublication := func() {
		t.Helper()
		select {
		case ad := <-published:
			if ad.login != "HostA" || ad.room != "#HostA's_game" {
				t.Fatalf("published via %q in room %q", ad.login, ad.room)
			}
		case <-ctx.Done():
			t.Fatal("host did not publish the game")
		}
	}
	checkPublication()
	info.XWIS.Players = 2
	var allowed [28]byte
	allowed[3], allowed[24] = 0x72, 0x34
	info.XWIS.SetRoomRules(0x61, allowed)
	reg.Update(info)
	checkPublication()
	for _, login := range []string{"ViewerA", "ViewerB"} {
		viewer := signIn(login)
		out := make(chan Server, 1)
		signed := login == "ViewerA"
		err := searchXWISRooms(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), out, signed, viewer.ListRooms)
		viewer.Close()
		if err != nil {
			t.Fatal(err)
		}
		select {
		case game := <-out:
			if game.HostName != "HostA" || game.Name != info.Name || game.Players.Cur != 2 || game.Players.Max != 32 {
				t.Fatalf("%s received wrong game information: %+v", login, game)
			}
			var wantChannel string
			if signed {
				wantChannel = "#HostA's_game"
			}
			if game.WestwoodChannel != wantChannel {
				t.Fatalf("%s game channel = %q, want %q", login, game.WestwoodChannel, wantChannel)
			}
			if rules := game.FilterInfo; rules == nil || rules.Resolution != 0x80 || rules.Status != 0x24 ||
				rules.Spells[3] != allowed[3] || rules.Armor[0] != allowed[24] {
				t.Fatalf("%s received wrong updated room rules: %+v", login, rules)
			}
		default:
			t.Fatalf("%s did not see the hosted game", login)
		}
	}
	if err := reg.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case room := <-parted:
		if room != "#HostA's_game" {
			t.Fatalf("left wrong room %q", room)
		}
	case <-ctx.Done():
		t.Fatal("host did not leave the game room")
	}
	if rooms, err := host.ListRooms(ctx); err != nil || len(rooms) != 0 {
		t.Fatalf("host account could not list rooms after unregistering: %v, %v", rooms, err)
	}
	if snap, _ := host.Chat().Snapshot(^uint64(0)); snap.Channel != "" {
		t.Fatalf("game membership leaked into the chat channel %q", snap.Channel)
	}
}
