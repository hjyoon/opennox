package discover

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net/netip"
	"strings"
	"time"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
)

func init() {
	xwisRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	xwisName := fmt.Sprintf("jack%06x", xwisRand.Intn(0x1000000))
	const backend = "xwis"
	RegisterFallback("xwis", func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		log.Info("using name", "user", xwisName)
		cli, err := xwis.NewClient(ctx, xwisName, xwisName)
		if err != nil {
			return err
		}
		defer cli.Close()

		rooms, err := cli.ListRooms(ctx)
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
			log.Info("result")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- Server{
				IP:         ip,
				Source:     backend,
				HostName:   xwisRoomHostName(r.ID),
				Priority:   priorityXWIS,
				NoPing:     true,
				Game:       *lobby.GameFromXWIS(r.Game),
				FilterInfo: xwisServerFilterInfo(r.Game),
			}:
			}
		}
		return nil
	})
}

func xwisServerFilterInfo(g *xwis.GameInfo) *ServerFilterInfo {
	info := &ServerFilterInfo{
		Status:     byte(g.Access<<4) | byte(g.Disallow&0xf),
		Resolution: byte(g.Resolution),
		Flags:      uint16(g.Flags) | uint16(g.MapType),
		MapName:    g.Map,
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
