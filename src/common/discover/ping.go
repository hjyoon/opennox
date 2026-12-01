package discover

import (
	"context"
	"encoding/binary"
	"log/slog"
	"math/rand"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/opennox/libs/noxnet/discover"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/lobby"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	pingTimeout = 600 * time.Millisecond
)

// PingAll pings all servers in a list and merges the results back to the slice.
func PingAll(ctx context.Context, log *slog.Logger, pc *net.UDPConn, arr []Server) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel func()
		ctx, cancel = context.WithTimeout(ctx, pingTimeout)
		defer cancel()
	}
	p := NewPinger(log, pc)
	defer p.Close()

	var (
		last      error
		remaining int
	)
	out := make(chan *Server, len(arr))
	byKey := make(map[serverKey]*Server, len(arr))
	for i := range arr {
		s := &arr[i]
		byKey[s.key()] = s
		if err := p.sendPingServer(out, netip.AddrPortFrom(s.IP, uint16(s.Port))); err != nil {
			log.Warn("cannot ping server", "addr", s.IP, "port", s.Port, "err", err)
			last = err
		} else {
			remaining++
		}
	}
loop:
	for remaining > 0 {
		select {
		case <-ctx.Done():
			log.Info("pinged", "timeout", remaining, "total", len(arr))
			break loop
		case g := <-out:
			remaining--
			if s := byKey[serverKey{Addr: g.Address, Port: g.Port}]; s != nil {
				s.Ping = g.Ping
				s.Game = mergeInfo(s.Game, &g.Game)
				s.ProtocolVersion = g.ProtocolVersion
				s.FilterInfo = g.FilterInfo
				s.NoPing = true
			} else {
				log.Warn("cannot find server", "addr", g.Address, "port", g.Port)
			}
		}
	}
	return last
}

// NewPinger creates a pinger for game servers with an existing net.PacketConn.
func NewPinger(log *slog.Logger, pc *net.UDPConn) *Pinger {
	p := &Pinger{
		log:     log,
		pc:      pc,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		rnd:     rand.New(rand.NewSource(time.Now().UnixNano())),
		byToken: make(map[uint32]pingTarget),
	}
	go p.read()
	return p
}

type Pinger struct {
	log  *slog.Logger
	pc   *net.UDPConn
	stop chan struct{}
	done chan struct{}

	mu      sync.Mutex
	err     error
	rnd     *rand.Rand
	byToken map[uint32]pingTarget
}

// Keep the public Game-only pinger API while internal discovery retains the
// wire metadata. Exactly one destination is set for each request.
type pingTarget struct {
	games   chan<- *lobby.Game
	servers chan<- *Server
	sent    time.Time
}

func (p *Pinger) Close() error {
	if p.stop == nil {
		return nil
	}
	close(p.stop)
	p.pc.SetReadDeadline(time.Now())
	<-p.done
	p.pc.SetReadDeadline(time.Time{})
	p.stop = nil
	return nil
}

func (p *Pinger) read() {
	defer close(p.done)
	buf := make([]byte, 256)
	for {
		buf = buf[:cap(buf)]
		n, addr, err := p.pc.ReadFromUDPAddrPort(buf)
		received := time.Now()
		if err != nil {
			select {
			case <-p.stop:
				return
			default:
			}
			p.mu.Lock()
			p.err = err
			p.mu.Unlock()
			return
		}
		buf = buf[:n]
		m := decodeGameInfo(buf)
		if m == nil {
			continue
		}
		p.mu.Lock()
		target := p.byToken[m.Token]
		if target.games != nil || target.servers != nil {
			delete(p.byToken, m.Token)
		}
		p.mu.Unlock()
		if target.games == nil && target.servers == nil {
			continue
		}
		g := convGameInfo(addr, m, buf)
		if g == nil {
			continue
		}
		g.Ping = received.Sub(target.sent)
		select {
		case <-p.stop:
			return
		case target.games <- &g.Game:
		case target.servers <- g:
		}
	}
}

func (p *Pinger) SendPing(out chan<- *lobby.Game, addr netip.AddrPort) error {
	return p.sendPing(pingTarget{games: out}, addr)
}

func (p *Pinger) sendPingServer(out chan<- *Server, addr netip.AddrPort) error {
	return p.sendPing(pingTarget{servers: out}, addr)
}

func (p *Pinger) sendPing(target pingTarget, addr netip.AddrPort) error {
	p.log.Info("pinging", "addr", addr)
	p.mu.Lock()
	if err := p.err; err != nil {
		p.mu.Unlock()
		return err
	}
	token := p.rnd.Uint32()
	data := encodeGameDiscovery(token)
	target.sent = time.Now()
	p.byToken[token] = target
	p.mu.Unlock()
	_, err := p.pc.WriteTo(data, net.UDPAddrFromAddrPort(addr))
	if err != nil {
		p.mu.Lock()
		delete(p.byToken, token)
		p.mu.Unlock()
	}
	return err
}

func (p *Pinger) Ping(ctx context.Context, addr netip.AddrPort) (*lobby.Game, error) {
	out := make(chan *lobby.Game, 1)
	err := p.SendPing(out, addr)
	if err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case g := <-out:
		return g, nil
	}
}

func (p *Pinger) pingServer(ctx context.Context, addr netip.AddrPort) (*Server, error) {
	out := make(chan *Server, 1)
	if err := p.sendPingServer(out, addr); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case g := <-out:
		return g, nil
	}
}

func encodeGameDiscovery(token uint32) []byte {
	data := make([]byte, 2, 12)
	data[0] = 0
	data[1] = 0
	data, err := netmsg.Append(data, &discover.MsgDiscover{
		Token: token,
		// TODO: set the rest of the fields?
	})
	if err != nil {
		panic(err)
	}
	return data
}

func decodeGameInfo(buf []byte) *discover.MsgServerInfo {
	if len(buf) < 2 {
		return nil
	}
	buf = buf[2:] // skip header
	var p discover.MsgServerInfo
	_, err := netmsg.Decode(buf, &p)
	if err != nil {
		return nil
	}
	return &p
}

func convGameInfo(addr netip.AddrPort, m *discover.MsgServerInfo, buf []byte) *Server {
	name := m.ServerName
	mname := m.MapName
	status := buf[20] | buf[21]
	access := lobby.AccessOpen
	if status&0x10 != 0 {
		access = lobby.AccessClosed
	} else if status&0x20 != 0 {
		access = lobby.AccessPassword
	}
	flags := noxflags.GameFlag(m.Flags)
	var q *lobby.QuestInfo
	if flags.Has(noxflags.GameModeQuest) {
		q = &lobby.QuestInfo{Stage: int(binary.LittleEndian.Uint16(buf[68:]))}
	}
	protocol := binary.LittleEndian.Uint32(m.Unk19[3:7]) // datagram bytes 24..27
	filter := &ServerFilterInfo{Status: status, Resolution: m.Status1, Flags: m.Flags, MapName: mname, Spells: m.Unk45}
	// GAME.EXE 437703 copies all four bytes, including the first map-name byte.
	copy(filter.Weapons[:], buf[7:11])
	copy(filter.Armor[:], m.Unk29[:4])
	return &Server{IP: addr.Addr(), ProtocolVersion: &protocol, FilterInfo: filter, Game: lobby.Game{
		Name:    name,
		Address: addr.Addr().String(),
		Port:    int(addr.Port()),
		Map:     strings.ToLower(mname),
		Mode:    gameFlagsToMode(flags),
		Access:  access,
		Vers:    "", // The UDP protocol version is not a product version string.
		Res:     lobby.Resolution{},
		Players: lobby.PlayersInfo{
			Cur: int(buf[3]),
			Max: int(buf[4]),
		},
		Quest: q,
	}}
}
