package discover

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"testing"
	"time"

	wire "github.com/opennox/libs/noxnet/discover"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/lobby"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

var discoveryProtocolCases = []uint32{0x0001039a, 0x000f039a, 0, 0x8001039a, 0xffffffff}

// JSON deliberately exercises the public Server representation without assuming
// how the optional protocol metadata is stored internally.
func requireDiscoveryProtocol(t *testing.T, value any, want uint32) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Protocol *uint32 `json:"protocol_version"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Protocol == nil || *got.Protocol != want {
		t.Fatalf("protocol metadata = %s, want known %#08x", data, want)
	}
}

func discoveryProtocolPacket(t *testing.T, version, token uint32) []byte {
	t.Helper()
	m := &wire.MsgServerInfo{
		PlayersCur: 2, PlayersMax: 8, MapName: "WIZ01A",
		ServerName: "WireName", Flags: uint16(noxflags.GameModeArena), Token: token,
		Status1: 0x81, Status2: 0x20,
		Unk2:  [5]byte{6, 10, 1, 2, 3},
		Unk29: [8]byte{4, 5, 6, 7, 0xff, 0xff, 0x34, 0x82},
		Unk37: [4]byte{0xff, 0x7f, 0x00, 0x80},
		Unk45: [20]byte{8, 9},
		Unk65: [4]byte{0x23, 0x81, 0xab, 0xcd},
	}
	m.Unk19[0] = 0x10
	binary.LittleEndian.PutUint32(m.Unk19[3:], version)
	data, err := netmsg.Append([]byte{0, 0}, m)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(data[24:28]) != version {
		t.Fatal("fixture protocol is not at original datagram offset 24")
	}
	return data
}

func requireDiscoveryFilterInfo(t *testing.T, srv Server) {
	t.Helper()
	want := ServerFilterInfo{
		Status: 0x30, ExperienceLimits: 0xa6, Resolution: 0x81, Flags: uint16(noxflags.GameModeArena), MapName: "WIZ01A",
		RestrictedPingMin: 0xffff, RestrictedPingMax: 0x8234, MapX: 32767, MapY: -32768,
		ScoreLimitOrQuestStage: 0x8123,
		Weapons:                [4]byte{1, 2, 3, 'W'}, Armor: [4]byte{4, 5, 6, 7}, Spells: [20]byte{8, 9},
	}
	if srv.FilterInfo == nil || *srv.FilterInfo != want {
		t.Fatalf("wire filter metadata = %+v, want %+v", srv.FilterInfo, want)
	}
}

func TestDiscoveryProtocolConversionCopiesExactWireVersion(t *testing.T) {
	for _, version := range discoveryProtocolCases {
		t.Run(fmt.Sprintf("%08x", version), func(t *testing.T) {
			data := discoveryProtocolPacket(t, version, 0x12345678)
			before := bytes.Clone(data)
			m := decodeGameInfo(data)
			if m == nil {
				t.Fatal("valid response rejected")
			}
			g := convGameInfo(netip.MustParseAddrPort("127.0.0.1:18590"), m, data)
			requireDiscoveryProtocol(t, g, version)
			requireDiscoveryFilterInfo(t, *g)
			if g.Quest != nil {
				t.Fatal("Arena room exposed a Quest stage in its public game metadata")
			}
			if !bytes.Equal(data, before) {
				t.Fatal("conversion mutated the response")
			}
			clear(data)
			clear(m.Unk19[:])
			clear(m.Unk29[:])
			clear(m.Unk37[:])
			clear(m.Unk65[:])
			requireDiscoveryProtocol(t, g, version)
			requireDiscoveryFilterInfo(t, *g)
		})
	}
}

func TestDiscoveryProtocolRejectsTruncatedResponse(t *testing.T) {
	data := discoveryProtocolPacket(t, 0x000f039a, 1)
	for n := 0; n < 73; n++ {
		if decodeGameInfo(data[:n]) != nil {
			t.Fatalf("accepted %d-byte response without full fixed fields", n)
		}
	}
}

// This is a UDP wire fixture, not a running game server or a world simulation.
func discoveryProtocolResponder(t *testing.T, version uint32) (netip.AddrPort, *net.UDPConn) {
	t.Helper()
	remote, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	local, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		remote.Close()
		t.Fatal(err)
	}
	template := discoveryProtocolPacket(t, version, 0)
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 256)
		_ = remote.SetReadDeadline(time.Now().Add(3 * time.Second))
		n, addr, err := remote.ReadFromUDPAddrPort(buf)
		if err == nil {
			if n != 12 || buf[2] != byte(netmsg.MSG_SERVER_DISCOVER) {
				err = fmt.Errorf("unexpected discovery request: %x", buf[:n])
			} else {
				data := bytes.Clone(template)
				copy(data[44:48], buf[8:12])
				_, err = remote.WriteToUDPAddrPort(data, addr)
			}
		}
		done <- err
	}()
	t.Cleanup(func() {
		local.Close()
		remote.Close()
		if err := <-done; err != nil {
			t.Errorf("UDP fixture: %v", err)
		}
	})
	return remote.LocalAddr().(*net.UDPAddr).AddrPort(), local
}

func discoveryLobbyRecord(addr netip.AddrPort) Server {
	return Server{
		Game: lobby.Game{
			Name: "LobbyName", Address: addr.Addr().String(), Port: int(addr.Port()),
			Map: "estate", Mode: lobby.ModeCTF, Vers: "v1.10.0-dev",
			Res:     lobby.Resolution{HighRes: true, Width: 1920, Height: 1080},
			Players: lobby.PlayersInfo{Cur: 0, Max: 32},
		},
		IP: addr.Addr(), Source: "fixture", Priority: -2,
	}
}

func requireDiscoveryLobbyPreserved(t *testing.T, got Server, want Server, version uint32) {
	t.Helper()
	requireDiscoveryProtocol(t, got, version)
	requireDiscoveryFilterInfo(t, got)
	if got.Name != want.Name || got.Address != want.Address || got.Port != want.Port ||
		got.Map != want.Map || got.Mode != want.Mode || got.Vers != want.Vers ||
		got.Res != want.Res || got.Source != want.Source || got.Priority != want.Priority || got.IP != want.IP {
		t.Fatalf("lobby metadata changed: got %+v, want %+v", got, want)
	}
	if got.Players.Cur != 2 || got.Players.Max != 8 || !got.NoPing || got.Ping <= 0 {
		t.Fatalf("missing live ping fields: %+v", got)
	}
}

func TestDiscoveryProtocolSurvivesAllPingMergePaths(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, api := range []string{"PingAll", "PingEachServer", "ListServersWith"} {
		t.Run(api, func(t *testing.T) {
			for _, version := range discoveryProtocolCases {
				t.Run(fmt.Sprintf("%08x", version), func(t *testing.T) {
					addr, local := discoveryProtocolResponder(t, version)
					original := discoveryLobbyRecord(addr)
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					defer cancel()
					var got []Server
					if api == "PingAll" {
						got = []Server{original}
						if err := PingAll(ctx, log, local, got); err != nil {
							t.Fatal(err)
						}
					} else {
						oldBackends, oldFallback := backends, fallback
						t.Cleanup(func() { backends, fallback = oldBackends, oldFallback })
						backends = map[string]SearchFunc{"fixture": func(ctx context.Context, _ *slog.Logger, out chan<- Server) error {
							out <- original
							if api == "ListServersWith" {
								lessPreferred := original
								lessPreferred.Priority = 1
								lessPreferred.Name = "LowerPriorityName"
								out <- lessPreferred
							}
							return nil
						}}
						fallback = map[string]SearchFunc{}
						var err error
						if api == "PingEachServer" {
							err = PingEachServer(ctx, log, local, func(s Server) error { got = append(got, s); return nil })
						} else {
							got, err = ListServersWith(ctx, log, local)
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					if len(got) != 1 {
						t.Fatalf("got %d servers, want one", len(got))
					}
					requireDiscoveryLobbyPreserved(t, got[0], original, version)
				})
			}
		})
	}
}

func TestPingerAcceptsOnlyFirstValidReply(t *testing.T) {
	listen := func() *net.UDPConn {
		t.Helper()
		pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pc.Close() })
		return pc
	}
	local, remote := listen(), listen()
	p := NewPinger(slog.Default(), local)
	defer p.Close()
	out := make(chan *Server, 3)
	request := func() uint32 {
		t.Helper()
		if err := p.sendPingServer(out, remote.LocalAddr().(*net.UDPAddr).AddrPort()); err != nil {
			t.Fatal(err)
		}
		var buf [12]byte
		remote.SetReadDeadline(time.Now().Add(3 * time.Second))
		if n, _, err := remote.ReadFromUDP(buf[:]); err != nil || n != len(buf) {
			t.Fatalf("discovery request: %d bytes, %v", n, err)
		}
		return binary.LittleEndian.Uint32(buf[8:])
	}
	send := func(data []byte) {
		t.Helper()
		if _, err := remote.WriteTo(data, local.LocalAddr()); err != nil {
			t.Fatal(err)
		}
	}
	token := request()
	send(discoveryProtocolPacket(t, 1, token)[:48])
	send(discoveryProtocolPacket(t, 2, token))
	send(discoveryProtocolPacket(t, 3, token))
	// A second request on the same socket puts an observable reply after the duplicate.
	send(discoveryProtocolPacket(t, 4, request()))
	for _, want := range []uint32{2, 4} {
		select {
		case got := <-out:
			requireDiscoveryProtocol(t, *got, want)
			if got.Ping < 0 {
				t.Fatalf("negative ping: %v", got.Ping)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("missing reply %d", want)
		}
	}
}

func TestListServersPingExcludesDirectoryWait(t *testing.T) {
	const directoryWait = 300 * time.Millisecond
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	addr, local := discoveryProtocolResponder(t, 0x0001039a)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	servers, err := listServersWith(ctx, log, local, func(_ context.Context, _ *slog.Logger, emit ServerFunc) error {
		time.Sleep(directoryWait)
		return emit(discoveryLobbyRecord(addr))
	})
	if err != nil || len(servers) != 1 {
		t.Fatalf("server list = %+v, err = %v", servers, err)
	}
	ping := servers[0].Ping
	t.Logf("directory wait = %s, measured ping = %s", directoryWait, ping)
	if ping <= 0 || ping >= directoryWait {
		t.Fatalf("loopback ping = %s after waiting %s for the directory", ping, directoryWait)
	}
}

func TestPingEachServerStreamsMoreThanTheResultBuffer(t *testing.T) {
	const total = 24
	const version = 0x0001039a
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	addr, local := discoveryProtocolResponder(t, version)
	original := discoveryLobbyRecord(addr)
	oldBackends, oldFallback := backends, fallback
	t.Cleanup(func() { backends, fallback = oldBackends, oldFallback })
	fallback = map[string]SearchFunc{}
	backends = map[string]SearchFunc{"fixture": func(ctx context.Context, _ *slog.Logger, out chan<- Server) error {
		for i := range total {
			room := original
			room.Name = fmt.Sprintf("Room %d", i)
			room.NoPing = i != 0
			select {
			case out <- room:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	seen := make(map[string]bool)
	err := PingEachServer(ctx, log, local, func(room Server) error {
		if seen[room.Name] {
			t.Errorf("duplicate room %q", room.Name)
		}
		seen[room.Name] = true
		if room.Name == "Room 0" {
			requireDiscoveryProtocol(t, room, version)
			requireDiscoveryFilterInfo(t, room)
		}
		return nil
	})
	if err != nil || len(seen) != total {
		t.Fatalf("streamed %d rooms, want %d, error %v", len(seen), total, err)
	}
}

func TestPingEachServerCancelsOnCallbackError(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	addr, local := discoveryProtocolResponder(t, 0x0001039a)
	started := make(chan context.Context, 1)
	stopped := make(chan struct{})
	oldBackends, oldFallback := backends, fallback
	t.Cleanup(func() { backends, fallback = oldBackends, oldFallback })
	fallback = map[string]SearchFunc{}
	backends = map[string]SearchFunc{"fixture": func(ctx context.Context, _ *slog.Logger, out chan<- Server) error {
		defer close(stopped)
		started <- ctx
		select {
		case out <- discoveryLobbyRecord(addr):
		case <-ctx.Done():
			return ctx.Err()
		}
		<-ctx.Done()
		return ctx.Err()
	}}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	stop := errors.New("stop discovery")
	err := PingEachServer(ctx, log, local, func(Server) error {
		search := <-started
		if err := search.Err(); err != nil {
			t.Errorf("result waited for the search to stop: %v", err)
		}
		return stop
	})
	if !errors.Is(err, stop) {
		t.Fatalf("discovery returned %v, want callback error %v", err, stop)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("discovery did not cancel the provider after a callback error")
	}
}

func TestListServersKeepsRoomHostAcrossDuplicateSources(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, first := range []string{"lobby", "xwis"} {
		t.Run(first+" first", func(t *testing.T) {
			const version = 0x0001039a
			addr, local := discoveryProtocolResponder(t, version)
			preferred := discoveryLobbyRecord(addr)
			preferred.Source = "lobby"
			room := preferred
			room.Name, room.Source, room.HostName, room.Priority = "Room title", "xwis", "RoomOwner", priorityXWIS
			room.WestwoodChannel = "#RoomOwner's_game"
			room.WestwoodProtocolVersion = new(uint32(0x110f039a))
			ordered := []Server{preferred, room}
			if first == room.Source {
				ordered[0], ordered[1] = ordered[1], ordered[0]
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			servers, err := listServersWith(ctx, log, local, func(_ context.Context, _ *slog.Logger, emit ServerFunc) error {
				for _, srv := range ordered {
					if err := emit(srv); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil || len(servers) != 1 {
				t.Fatalf("server list = %+v, err = %v", servers, err)
			}
			requireDiscoveryLobbyPreserved(t, servers[0], preferred, version)
			if got := servers[0].HostName; got != room.HostName {
				t.Errorf("host name = %q, want %q", got, room.HostName)
			}
			if got := servers[0].WestwoodChannel; got != room.WestwoodChannel {
				t.Errorf("Westwood channel = %q, want %q", got, room.WestwoodChannel)
			}
			if got := servers[0].WestwoodProtocolVersion; got == nil || *got != *room.WestwoodProtocolVersion {
				t.Errorf("missing Westwood version: %+v", servers[0])
			}
		})
	}
}

func TestListServersKeepsWestwoodRulesWithoutUDPReply(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	local, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	// Reserve a silent endpoint even when a local Nox host is running.
	peer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	lobbyListing := discoveryLobbyRecord(peer.LocalAddr().(*net.UDPAddr).AddrPort())
	lobbyListing.Source, lobbyListing.Priority, lobbyListing.NoPing = lobbyBackend, priorityLobby, true
	westwood := lobbyListing
	westwood.Source, westwood.Priority = xwisBackend, priorityXWIS
	westwood.WestwoodChannel = "#RoomOwner's_game"
	westwood.WestwoodProtocolVersion = new(uint32(0))
	westwood.FilterInfo = &ServerFilterInfo{MapX: -5, MapY: -2, RestrictedPingMin: 0xffff, Resolution: 0xc2}
	for _, first := range []Server{lobbyListing, westwood} {
		t.Run(first.Source, func(t *testing.T) {
			second := westwood
			if first.Source == xwisBackend {
				second = lobbyListing
			}
			got, err := listServersWith(t.Context(), log, local, func(_ context.Context, _ *slog.Logger, emit ServerFunc) error {
				if err := emit(first); err != nil {
					return err
				}
				return emit(second)
			})
			if err != nil || len(got) != 1 {
				t.Fatalf("list = %+v, error = %v", got, err)
			}
			room := got[0]
			if room.Game.Name != lobbyListing.Game.Name || room.Source != lobbyBackend ||
				room.ProtocolVersion != nil || room.WestwoodProtocolVersion == nil || *room.WestwoodProtocolVersion != 0 ||
				room.WestwoodChannel != westwood.WestwoodChannel || room.FilterInfo == nil || *room.FilterInfo != *westwood.FilterInfo {
				t.Fatalf("duplicate endpoint lost relay settings: %+v", room)
			}
		})
	}
}

func TestMergeInfoPreservesLiveQuestStage(t *testing.T) {
	listed := lobby.Game{Mode: lobby.ModeQuest, Quest: &lobby.QuestInfo{Stage: 2}}
	reply := &lobby.Game{Mode: lobby.ModeQuest, Quest: &lobby.QuestInfo{Stage: 9}}
	if got := mergeInfo(listed, reply); got.Quest.Stage != 9 {
		t.Errorf("quest stage = %d, want live stage 9", got.Quest.Stage)
	}
	if got := mergeInfo(listed, &lobby.Game{}); got.Quest.Stage != 2 {
		t.Errorf("quest stage = %d, want listed stage 2", got.Quest.Stage)
	}
}

func TestDiscoveryProtocolKeepsPublicPingerGameAPI(t *testing.T) {
	for _, api := range []string{"Ping", "SendPing"} {
		t.Run(api, func(t *testing.T) {
			addr, local := discoveryProtocolResponder(t, 0x000f039a)
			p := NewPinger(slog.New(slog.NewTextHandler(io.Discard, nil)), local)
			defer p.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			var game *lobby.Game
			if api == "Ping" {
				var err error
				game, err = p.Ping(ctx, addr)
				if err != nil {
					t.Fatal(err)
				}
			} else {
				out := make(chan *lobby.Game, 1)
				if err := p.SendPing(out, addr); err != nil {
					t.Fatal(err)
				}
				select {
				case game = <-out:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			}
			if game.Name != "WireName" || game.Map != "wiz01a" || game.Mode != lobby.ModeArena ||
				game.Players.Cur != 2 || game.Players.Max != 8 || game.Address != addr.Addr().String() || game.Port != int(addr.Port()) ||
				game.Vers != "" || game.Res != (lobby.Resolution{}) {
				t.Fatalf("public game payload changed: %+v", game)
			}
		})
	}
}
