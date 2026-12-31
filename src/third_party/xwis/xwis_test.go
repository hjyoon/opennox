package xwis

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func init() {
	if false {
		DebugLog = log.New(os.Stderr, "", 0)
	}
}

func TestHost(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	const servUser = "testserv"
	info := GameInfo{
		Access:     AccessOpen,
		Resolution: Res640x480,
		Players:    3,
		MaxPlayers: 32,
		Map:        "headache",
		Name:       "Test Server",
		MapType:    MapTypeChat,
		FragLimit:  5,
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	cli, err := NewClient(ctx, servUser, servUser)
	require.NoError(t, err)
	defer cli.Close()

	err = cli.HostGame(ctx, info)
	require.NoError(t, err)
}

func TestRegister(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	const servUser = "testserv"
	info := GameInfo{
		Access:     AccessOpen,
		Resolution: Res640x480,
		Players:    4,
		MaxPlayers: 32,
		Map:        "headache",
		Name:       "Test Server",
		MapType:    MapTypeChat,
		FragLimit:  5,
	}
	info.setDefaults()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	cli, err := NewClient(ctx, servUser, servUser)
	require.NoError(t, err)
	defer cli.Close()

	g, err := cli.RegisterGame(ctx, info)
	require.NoError(t, err)
	defer g.Close()

	assertGame := func() {
		list, err := cli.ListRooms(ctx)
		require.NoError(t, err)

		found := false
		for _, r := range list {
			if r.Game == nil {
				continue
			}
			if r.Game.Name == info.Name {
				require.NotEmpty(t, r.Game.Addr)
				info.Addr = r.Game.Addr
				require.Equal(t, info, *r.Game)
				found = true
				break
			}
		}
		require.True(t, found)
	}

	assertGame()

	info.Name += " 1"
	info.Map += "1"
	info.Players += 2

	err = g.Update(ctx, info)
	require.NoError(t, err)

	assertGame()
}

func TestList(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	cli, err := NewClient(ctx, "", "")
	require.NoError(t, err)
	defer cli.Close()

	list, err := cli.ListRooms(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, list)
	for _, r := range list {
		if r.Game != nil {
			t.Logf("%q - %q - %s", r.ID, r.Name, r.Game.Addr)
		} else {
			t.Logf("%q - %q", r.ID, r.Name)
		}
	}
}

func TestListRoomsContinuesAfterTruncatedGameInfo(t *testing.T) {
	t.Run("connection stays open", func(t *testing.T) {
		testListRoomsAfterTruncatedGameInfo(t, false)
	})
	t.Run("connection closes after list", func(t *testing.T) {
		testListRoomsAfterTruncatedGameInfo(t, true)
	})
}

func testListRoomsAfterTruncatedGameInfo(t *testing.T, closeAfterList bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, peer := net.Pipe()
	defer client.Close()
	defer peer.Close()
	deadline, _ := ctx.Deadline()
	require.NoError(t, peer.SetDeadline(deadline))

	cli := &Client{c: client, r: newReader(client), w: newWriter(client), stop: make(chan struct{})}
	go cli.readLoop()
	defer cli.Close()

	result := make(chan error, 1)
	go func() {
		defer peer.Close()
		r := newReader(peer)
		request, err := r.ReadLine()
		if err == nil && request != "LIST -1 37" {
			err = fmt.Errorf("unexpected request %q", request)
		}
		if err == nil {
			classic := "g1P4\x9a\x03\x0f\x11" + encodedInfoHdr[fixtureRulesStart:]
			_, err = io.WriteString(peer,
				":fixture 326 probe #truncated 0 0 0 0 0 2130706433 :128::\n"+
					":fixture 326 probe #valid 0 0 0 0 0 2130706433 :"+encodedInfoHdr+"\n"+
					":fixture 326 probe #classic 1 32 37 0 -65541 2130706433 0 :"+classic+"\n"+
					":fixture 323 probe :End of list\n")
		}
		if err == nil && !closeAfterList {
			// Keep the stream open until the client finishes processing the list.
			_, err = r.WaitFor(ctx, "QUIT")
		}
		result <- err
	}()

	rooms, err := cli.ListRooms(ctx)
	require.NoError(t, err)
	require.Len(t, rooms, 3)
	require.Equal(t, Room{ID: "#truncated", Name: "truncated", gameListed: true}, rooms[0])
	require.False(t, rooms[0].IsChat())
	require.Equal(t, "#valid", rooms[1].ID)
	require.Equal(t, "NoxCommunity EU", rooms[1].Name)
	require.NotNil(t, rooms[1].Game)
	require.Equal(t, "127.0.0.1", rooms[1].Game.Addr)
	require.NotNil(t, rooms[1].ProtocolVersion)
	require.Equal(t, uint32(0x0001039a), *rooms[1].ProtocolVersion)
	require.Equal(t, "#classic", rooms[2].ID)
	require.NotNil(t, rooms[2].Game)
	require.Equal(t, "NoxCommunity EU", rooms[2].Game.Name)
	require.Equal(t, int16(-5), rooms[2].MapX)
	require.Equal(t, int16(-2), rooms[2].MapY)
	require.NotNil(t, rooms[2].ProtocolVersion)
	require.Equal(t, uint32(0x110f039a), *rooms[2].ProtocolVersion)
	require.NoError(t, cli.Close())
	require.NoError(t, <-result)
}

func TestListRoomsCancelsStalledReply(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, peer := net.Pipe()
	cli := &Client{c: client, r: newReader(client), w: newWriter(client), stop: make(chan struct{})}
	defer cli.Close()
	defer peer.Close()
	require.NoError(t, peer.SetDeadline(time.Now().Add(5*time.Second)))
	go cli.readLoop()

	result := make(chan error, 1)
	go func() {
		_, err := cli.ListRooms(ctx)
		result <- err
	}()
	request, err := newReader(peer).ReadLine()
	require.NoError(t, err)
	require.Equal(t, "LIST -1 37", request)

	cancel()
	select {
	case err := <-result:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("ListRooms did not return after cancellation")
	}
	_, err = newReader(peer).ReadLine()
	require.ErrorIs(t, err, io.EOF)
}

func TestCancelGameRegistrationKeepsConnection(t *testing.T) {
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	register, cancelRegister := context.WithCancel(ctx)
	defer cancelRegister()
	conn, peer := net.Pipe()
	defer peer.Close()
	cli := &Client{login: "HostA", c: conn, r: newReader(conn), w: newWriter(conn), stop: make(chan struct{}), done: make(chan struct{})}
	defer cli.Close()
	deadline, _ := ctx.Deadline()
	require.NoError(t, peer.SetDeadline(deadline))
	go cli.readLoop()

	registered := make(chan error, 1)
	go func() {
		_, err := cli.RegisterGame(register, GameInfo{Name: "Test Game", Map: "estate", MaxPlayers: 8})
		registered <- err
	}()
	reader := newReader(peer)
	cmd, err := reader.ReadLine()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(cmd, "JOINGAME #HostA's_game "))

	// An outstanding NAMES reply from chat must not complete JOINGAME.
	_, err = io.WriteString(peer, ":relay 366 HostA #Lob_37_0 :End of names\r\n")
	require.NoError(t, err)
	cancelRegister()
	cmd, err = reader.ReadLine()
	require.NoError(t, err)
	require.Equal(t, "PART #HostA's_game", cmd)
	require.ErrorIs(t, <-registered, context.Canceled)

	listed := make(chan error, 1)
	go func() {
		_, err := cli.ListRooms(ctx)
		listed <- err
	}()
	cmd, err = reader.ReadLine()
	require.NoError(t, err)
	require.Equal(t, "LIST -1 37", cmd)
	_, err = io.WriteString(peer, ":relay 323 HostA :End of list\r\n")
	require.NoError(t, err)
	require.NoError(t, <-listed)
}

func TestParseDirectoryService(t *testing.T) {
	for _, prefix := range []string{"0", "00", "1,0", "0,1", "1,0,3", "IRC", "irc"} {
		kind, server := parseDirectoryService("test.example 4000 '" + prefix + ":Nox Lobby' 0 0 0")
		require.Equal(t, "IRC", kind, prefix)
		require.Equal(t, LobbyServer{Addr: "test.example:4000", Name: "Nox Lobby"}, server)
	}
	for _, prefix := range []string{"1", "10,20", "1,2,3", "X,0", "", "0x10"} {
		kind, _ := parseDirectoryService("test.example 4000 '" + prefix + ":Wrong' 0 0 0")
		require.Empty(t, kind, prefix)
	}
	kind, server := parseDirectoryService("xwis.net 4000 '0:XWIS' -8 36.1083 -115.0582")
	require.Equal(t, "IRC", kind)
	require.Equal(t, LobbyServer{Addr: "xwis.net:4000", Name: "XWIS"}, server)
	kind, server = parseDirectoryService("west.example 4000 'IRC:Westwood West' -8 0 0")
	require.Equal(t, "IRC", kind)
	require.Equal(t, LobbyServer{Addr: "west.example:4000", Name: "Westwood West"}, server)
	kind, server = parseDirectoryService("west.example 4000 'LAD:Westwood Ladder' -8 0 0")
	require.Equal(t, "LAD", kind)
	require.Equal(t, LobbyServer{Addr: "west.example:4000", Name: "Westwood Ladder"}, server)
	kind, _ = parseDirectoryService("west.example 70000 '0:Bad port' 0 0 0")
	require.Empty(t, kind)
}

func TestLobbyDirectoryKeepsFirstValidGameServices(t *testing.T) {
	client, peer := net.Pipe()
	defer client.Close()
	defer peer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	require.NoError(t, client.SetDeadline(deadline))
	require.NoError(t, peer.SetDeadline(deadline))
	serverErr := make(chan error, 1)
	go func() {
		r := newReader(peer)
		for _, want := range []string{
			"verchk 32512 65551", "verchk 9472 65540", "lobcount 9472",
			"whereto TestNox TestNox 9472 65540 2227973051451322323085", "QUIT",
		} {
			line, err := r.ReadLine()
			if err != nil {
				serverErr <- err
				return
			}
			if line != want {
				serverErr <- fmt.Errorf("directory request %q, want %q", line, want)
				_ = peer.Close()
				return
			}
		}
		_, err := io.WriteString(peer, ""+
			":wol 605 TestNox :127.0.0.1 5000 '0:Westwood East' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 0 'LAD:No Port' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5001 'LAD:Primary' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5002 'lad:Secondary' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5003 'IRC:Westwood West' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5007 '1,0:Shared' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5008 '1,10:Other' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 0 'GAM:Gameres server' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5999 'GAM:Unknown service' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5004 'GAM:Gameres server' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5005 'GAM:Gameres Server' 0 0 0\r\n"+
			":wol 605 TestNox :127.0.0.1 5006 'GAM:QUEST GAMERES SERVER' 0 0 0\r\n"+
			":wol 607 TestNox :End of directory\r\n")
		serverErr <- err
	}()
	servers, err := listLobbyServers(ctx, client, "TestNox")
	require.NoError(t, err)
	require.NoError(t, <-serverErr)
	services := WestwoodGameServices{Gameres: "127.0.0.1:5004", QuestGameres: "127.0.0.1:5006"}
	require.Equal(t, []LobbyServer{
		{Addr: "127.0.0.1:5000", Name: "Westwood East", LadderAddr: "127.0.0.1:5001", GameServices: services},
		{Addr: "127.0.0.1:5003", Name: "Westwood West", LadderAddr: "127.0.0.1:5001", GameServices: services},
		{Addr: "127.0.0.1:5007", Name: "Shared", LadderAddr: "127.0.0.1:5001", GameServices: services},
	}, servers)
}

func TestListLobbyServers(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	list, err := ListLobbyServers(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "xwis.net:4000", list[0].Addr)
	require.Equal(t, "XWIS", list[0].Name)
}
