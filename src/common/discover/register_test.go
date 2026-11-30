package discover

import (
	"net/http/httptest"
	"testing"

	"github.com/opennox/lobby"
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
