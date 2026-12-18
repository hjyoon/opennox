package discover

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
)

const (
	xwisBackend     = "xwis"
	xwisListTimeout = 8 * time.Second
)

func init() {
	xwisRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	xwisName := fmt.Sprintf("jack%06x", xwisRand.Intn(0x1000000))
	RegisterFallback(xwisBackend, func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		log.Info("using name", "user", xwisName)
		cli, err := xwis.NewClient(ctx, xwisName, xwisName)
		if err != nil {
			return err
		}
		defer cli.Close()
		return searchXWISRooms(ctx, log, out, false, cli.ListRooms)
	})
}

// ListWestwoodServers includes rooms advertised by the signed-in relay even
// when an HTTP or LAN source already has a server at the same endpoint.
func ListWestwoodServers(ctx context.Context, log *slog.Logger, listRooms func(context.Context) ([]xwis.Room, error)) ([]Server, error) {
	ctx, cancel := context.WithTimeout(ctx, xwisListTimeout)
	defer cancel()
	return listServers(ctx, log, func(ctx context.Context, log *slog.Logger, emit ServerFunc) error {
		sources := make(map[string]SearchFunc, len(backends)+1)
		for name, search := range backends {
			sources[name] = func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
				ctx, cancel := context.WithTimeout(ctx, discoverTimeout/2)
				defer cancel()
				return search(ctx, log, out)
			}
		}
		sources[xwisBackend] = func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			return searchXWISRooms(ctx, log, out, true, func(ctx context.Context) ([]xwis.Room, error) {
				return listWestwoodRooms(ctx, listRooms)
			})
		}
		var results []Server
		_, err := eachServerWith(ctx, log, nil, func(s Server) error {
			results = append(results, s)
			return nil
		}, sources)
		for _, s := range removeXWISLobbyPortAliases(results) {
			if err := emit(s); err != nil {
				return err
			}
		}
		return err
	})
}

func removeXWISLobbyPortAliases(servers []Server) []Server {
	type room struct {
		ip            netip.Addr
		name, mapName string
		mode          lobby.GameMode
	}
	roomOf := func(s Server) room {
		return room{s.IP, s.Name, s.Map, s.Mode}
	}
	// Older HTTP lobbies mirror XWIS games with the default port and an
	// empty version. Prefer the matching direct advertisement's port.
	advertised := make(map[room]struct{})
	for _, s := range servers {
		if s.Source == xwisBackend && s.Port != lobby.DefaultGamePort {
			advertised[roomOf(s)] = struct{}{}
		}
	}
	return slices.DeleteFunc(servers, func(s Server) bool {
		if s.Source != lobbyBackend || s.Port != lobby.DefaultGamePort || s.Vers != "" {
			return false
		}
		_, match := advertised[roomOf(s)]
		return match
	})
}

func listWestwoodRooms(ctx context.Context, listRooms func(context.Context) ([]xwis.Room, error)) ([]xwis.Room, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	type result struct {
		rooms []xwis.Room
		err   error
	}
	done := make(chan result, 1)
	go func() {
		// LIST replies have no request ID. Consume the reply after the host
		// browser closes so the signed-in connection can return to chat.
		work, cancel := context.WithTimeout(context.WithoutCancel(ctx), xwisListTimeout)
		defer cancel()
		rooms, err := listRooms(work)
		done <- result{rooms: rooms, err: err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case v := <-done:
		return v.rooms, v.err
	}
}

func searchXWISRooms(ctx context.Context, log *slog.Logger, out chan<- Server, signedIn bool, listRooms func(context.Context) ([]xwis.Room, error)) error {
	rooms, err := listRooms(ctx)
	if err != nil {
		return err
	}
	for _, r := range rooms {
		if r.Game == nil {
			continue
		}
		log := log.With("addr", r.Game.Addr, "name", r.Game.Name)
		ip, err := netip.ParseAddr(r.Game.Addr)
		if err != nil {
			log.Warn("cannot parse", "err", err)
			continue
		}
		game := lobby.GameFromXWIS(r.Game)
		if r.Game.Port != 0 {
			game.Port = int(r.Game.Port)
		}
		var channel string
		if signedIn {
			channel = r.ID
		}
		filter := xwisServerFilterInfo(r.Game)
		filter.MapX, filter.MapY = r.MapX, r.MapY
		log.Info("result", "port", game.Port)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- Server{
			IP:                      ip,
			Source:                  xwisBackend,
			HostName:                xwisRoomHostName(r.ID),
			Priority:                priorityXWIS,
			NoPing:                  true,
			Game:                    *game,
			FilterInfo:              filter,
			WestwoodChannel:         channel,
			WestwoodProtocolVersion: r.ProtocolVersion,
		}:
		}
	}
	return nil
}

func xwisServerFilterInfo(g *xwis.GameInfo) *ServerFilterInfo {
	info := &ServerFilterInfo{
		Status:                 byte(g.Access<<4) | byte(g.Disallow&0xf),
		ExperienceLimits:       g.Unk1,
		Resolution:             byte(g.Resolution),
		RestrictedPingMin:      uint16(g.MinPing), // The decoder represents 0xFFFF as -1.
		RestrictedPingMax:      uint16(g.MaxPing),
		Flags:                  uint16(g.Flags) | uint16(g.MapType),
		MapName:                g.Map,
		ScoreLimitOrQuestStage: uint16(g.FragLimit),
		TimeLimitMinutes:       byte(g.TimeLimit / time.Minute),
		NewGame:                g.NewGameRequest,
	}
	if g.LimitRes {
		info.Resolution |= 0x80
	}
	// GAME.EXE 4394D0 reads the advertised rules at bytes 35..62 of
	// the game settings record, in spell, weapon, and armor order.
	copy(info.Spells[:], g.Unk3[:20])
	copy(info.Weapons[:], g.Unk3[20:24])
	copy(info.Armor[:], g.Unk3[24:])
	return info
}

func xwisRoomHostName(channel string) string {
	// The room ID carries the account name. Game.Name is the display title.
	host, _, ok := strings.Cut(strings.TrimPrefix(channel, "#"), "'s_game")
	if !ok {
		return ""
	}
	return host
}
