// Package discover implements Nox server discovery.
package discover

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/opennox/lobby"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	discoverTimeout = 2 * time.Second
)

const (
	priorityStatic = -2
	priorityLAN    = -1
	priorityLobby  = 0
	priorityXWIS   = 1
)

type Server struct {
	lobby.Game
	Source   string
	HostName string     `json:"host_name,omitempty"`
	IP       netip.Addr // only IPv4 for now
	Priority int        // lower values mean higher priority
	Ping     time.Duration
	NoPing   bool // server doesn't support UDP pings
	// ProtocolVersion is the exact UDP wire version, not the lobby's product
	// version or resolution hint. Nil means it has not been observed; zero is
	// an observed value and must not be replaced with a guessed version.
	ProtocolVersion         *uint32           `json:"protocol_version,omitempty"`
	FilterInfo              *ServerFilterInfo `json:"-"`
	WestwoodChannel         string            `json:"-"` // obtained on the signed-in relay
	WestwoodProtocolVersion *uint32           `json:"-"` // decoded from the game channel topic
}

// ServerFilterInfo holds the advertised fields of a Nox World room record.
type ServerFilterInfo struct {
	Status                 byte
	ExperienceLimits       byte
	Resolution             byte
	RestrictedPingMin      uint16
	RestrictedPingMax      uint16
	MapX, MapY             int16
	Flags                  uint16
	MapName                string
	Spells                 [20]byte
	Weapons                [4]byte
	Armor                  [4]byte
	ScoreLimitOrQuestStage uint16
	TimeLimitMinutes       byte
	NewGame                byte
}

type SearchFunc func(ctx context.Context, log *slog.Logger, out chan<- Server) error

var (
	backends = make(map[string]SearchFunc)
	fallback = make(map[string]SearchFunc)
)

// RegisterBackend register a new server discovery backend.
func RegisterBackend(name string, fnc SearchFunc) {
	if _, ok := backends[name]; ok {
		panic("already registered: " + name)
	}
	backends[name] = func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		log = log.With("src", name)
		return fnc(ctx, log, out)
	}
}

// RegisterFallback register a new fallback server discovery backend.
func RegisterFallback(name string, fnc SearchFunc) {
	if _, ok := fallback[name]; ok {
		panic("already registered: " + name)
	}
	fallback[name] = fnc
}

func isTimeout(err error) bool {
	return err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded))
}

func serversWith(ctx context.Context, log *slog.Logger, out chan<- Server, list map[string]SearchFunc) error {
	var (
		wg   sync.WaitGroup
		errc = make(chan error, 1)
	)
	for name, fnc := range list {
		wg.Add(1)
		name, fnc := name, fnc
		go func() {
			defer wg.Done()
			if err := fnc(ctx, log, out); err != nil && !isTimeout(err) {
				log.Warn("discover error", "src", name, "err", err)
				select {
				case errc <- err:
				default:
				}
			}
		}()
	}
	wg.Wait()
	select {
	case err := <-errc:
		return err
	default:
	}
	return nil
}

type ServerFunc func(s Server) error
type eachServerFunc func(context.Context, *slog.Logger, ServerFunc) error

// EachServer discovers Nox servers and calls fnc for each of them sequentially.
// It will not ping the servers additionally. See PingEachServer.
func EachServer(ctx context.Context, log *slog.Logger, fnc ServerFunc) error {
	return eachServer(ctx, log, nil, fnc)
}

// PingEachServer discovers Nox servers, pings them via UDP and calls fnc for each of them sequentially.
// If pc is provided, it will be used to make ping requests and receive responses.
func PingEachServer(ctx context.Context, log *slog.Logger, pc *net.UDPConn, fnc ServerFunc) error {
	if pc == nil {
		l, err := net.ListenUDP("udp4", &net.UDPAddr{IP: nil, Port: 0})
		if err != nil {
			return err
		}
		defer l.Close()
		pc = l
	}
	return eachServer(ctx, log, pc, fnc)
}

func mergeInfo(g1 lobby.Game, g2 *lobby.Game) lobby.Game {
	if g2 == nil {
		return g1
	}
	if g1.Name == "" {
		g1.Name = g2.Name
	}
	if g1.Map == "" {
		g1.Map = g2.Map
	}
	if g1.Mode == "" {
		g1.Mode = g2.Mode
	}
	if g2.Quest != nil {
		g1.Quest = g2.Quest
	}
	g1.Players.Cur = g2.Players.Cur
	g1.Players.Max = g2.Players.Max
	return g1
}

func mergeDuplicateServerMetadata(preferred *Server, alternate Server) {
	if preferred.HostName == "" {
		preferred.HostName = alternate.HostName
	}
	if preferred.WestwoodChannel == "" {
		preferred.WestwoodChannel = alternate.WestwoodChannel
	}
	if preferred.WestwoodProtocolVersion == nil {
		preferred.WestwoodProtocolVersion = alternate.WestwoodProtocolVersion
	}
	if preferred.FilterInfo == nil {
		preferred.FilterInfo = alternate.FilterInfo
	}
}

func eachServer(rctx context.Context, log *slog.Logger, pc *net.UDPConn, fnc ServerFunc) error {
	log.Info("searching for servers")
	ctx1 := rctx
	dt1, dt2 := discoverTimeout, discoverTimeout
	if deadline, ok := rctx.Deadline(); ok {
		dt := time.Until(deadline)
		dt1, dt2 = dt/2, dt/2
	}
	ctx1, cancel1 := context.WithTimeout(rctx, dt1)
	defer cancel1()
	n, err1 := eachServerWith(ctx1, log, pc, fnc, backends)
	if err1 != nil {
		log.Warn("search", "err", err1)
	}
	if n != 0 {
		return err1
	}
	log.Warn("no servers, searching with fallback")
	ctx2, cancel2 := context.WithTimeout(rctx, dt2)
	defer cancel2()
	n, err2 := eachServerWith(ctx2, log, pc, fnc, fallback)
	if n != 0 {
		return err2
	}
	if err2 != nil {
		log.Error("fallback search", "err", err2)
		if err1 != nil {
			log.Error("search failed", "err", err1)
		}
	}
	return err1
}

func eachServerWith(ctx context.Context, log *slog.Logger, pc *net.UDPConn, fnc ServerFunc, blist map[string]SearchFunc) (int, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	start := time.Now()
	out := make(chan Server, 10)
	errc := make(chan error, 1)

	go func() {
		defer close(out)
		if err := serversWith(ctx, log, out, blist); err != nil {
			errc <- err
		}
	}()

	final := out
	if pc != nil {
		results := make(chan Server, 10)
		final = results
		pinger := NewPinger(log, pc)
		var workers sync.WaitGroup
		for range 3 {
			workers.Go(func() {
				for {
					var s Server
					var ok bool
					select {
					case <-ctx.Done():
						return
					case s, ok = <-out:
						if !ok {
							return
						}
					}
					if !s.NoPing {
						s.NoPing = true
						g, err := pinger.pingServer(ctx, netip.AddrPortFrom(s.IP, uint16(s.Port)))
						if err != nil {
							log.Warn("ping error", "src", s.Source, "err", err)
						} else {
							s.Ping = g.Ping
							s.Game = mergeInfo(s.Game, &g.Game)
							s.ProtocolVersion = g.ProtocolVersion
							s.FilterInfo = g.FilterInfo
						}
					}
					select {
					case results <- s:
					case <-ctx.Done():
						return
					}
				}
			})
		}
		go func() {
			workers.Wait()
			close(results)
		}()
		defer func() {
			cancel()
			workers.Wait()
			pinger.Close()
		}()
	}

	n := 0
	defer func() {
		log.Info("found servers", "n", n, "dt", time.Since(start))
	}()
	for s := range final {
		n++
		if err := fnc(s); err != nil {
			return n, err
		}
	}
	select {
	case err := <-errc:
		return n, err
	default:
	}
	return n, nil
}

func ListServers(ctx context.Context, log *slog.Logger) ([]Server, error) {
	return listServers(ctx, log, EachServer)
}

func listServers(ctx context.Context, log *slog.Logger, each eachServerFunc) ([]Server, error) {
	l, err := net.ListenUDP("udp4", &net.UDPAddr{IP: nil, Port: 0})
	if err != nil {
		return nil, err
	}
	defer l.Close()
	return listServersWith(ctx, log, l, each)
}

func ListServersWith(ctx context.Context, log *slog.Logger, pc *net.UDPConn) ([]Server, error) {
	return listServersWith(ctx, log, pc, EachServer)
}

func (a Server) key() serverKey {
	return serverKey{Addr: a.IP.String(), Port: a.Port}
}

type serverKey struct {
	Addr string
	Port int
}

func listServersWith(ctx context.Context, log *slog.Logger, pc *net.UDPConn, each eachServerFunc) ([]Server, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel func()
		ctx, cancel = context.WithTimeout(ctx, discoverTimeout)
		defer cancel()
	}
	var (
		seenMu sync.RWMutex
		seen   = make(map[serverKey]*Server)

		pingIn   = make(chan Server)
		pingResp = make(map[serverKey]*Server)
		pingDone = make(chan struct{})
	)
	go func() {
		defer close(pingDone)
		ping := NewPinger(log, pc)
		defer ping.Close()
		var (
			remaining int
			pingOut   = make(chan *Server, 50)
		)
		procPing := func(g *Server) {
			remaining--
			key := serverKey{Addr: g.Address, Port: g.Port}
			seenMu.RLock()
			s := seen[key]
			seenMu.RUnlock()
			if s != nil {
				pingResp[key] = &Server{
					Game:            g.Game,
					ProtocolVersion: g.ProtocolVersion,
					FilterInfo:      g.FilterInfo,
					Ping:            g.Ping,
					NoPing:          true,
				}
			} else {
				log.Warn("cannot find server", "addr", g.Address, "port", g.Port)
			}
		}
	pingLoop:
		for {
			select {
			case g := <-pingOut:
				procPing(g)
			case s, ok := <-pingIn:
				if !ok {
					break pingLoop
				}
				if err := ping.sendPingServer(pingOut, netip.AddrPortFrom(s.IP, uint16(s.Port))); err != nil {
					log.Warn("cannot ping server", "addr", s.IP, "port", s.Port, "err", err)
				} else {
					remaining++
				}
			}
		}
		if remaining <= 0 {
			return
		}
		ctx, cancel := context.WithTimeout(ctx, pingTimeout)
		defer cancel()
	loop:
		for remaining > 0 {
			select {
			case <-ctx.Done():
				log.Info("ping result", "timeout", remaining, "total", len(seen))
				break loop
			case g := <-pingOut:
				procPing(g)
			}
		}
	}()
	err := each(ctx, log, func(s Server) error {
		key := s.key()

		seenMu.Lock()
		s2, ok := seen[key]
		if !ok {
			seen[key] = &s
		} else if s.Priority < s2.Priority {
			mergeDuplicateServerMetadata(&s, *s2)
			*s2 = s
		} else {
			mergeDuplicateServerMetadata(s2, s)
		}
		seenMu.Unlock()
		if !ok {
			select {
			case <-ctx.Done():
			case pingIn <- s:
			}
		}
		return nil
	})
	if err != nil {
		log.Warn("list servers", "err", err)
	}
	close(pingIn)
	<-pingDone
	out := make([]Server, 0, len(seen))
	for _, v := range seen {
		if p, ok := pingResp[v.key()]; ok {
			v.Ping = p.Ping
			v.NoPing = v.NoPing || p.NoPing
			v.Game = mergeInfo(v.Game, &p.Game)
			v.ProtocolVersion = p.ProtocolVersion
			v.FilterInfo = p.FilterInfo
		}
		out = append(out, *v)
	}
	return out, err
}

func gameFlagsToMode(f noxflags.GameFlag) lobby.GameMode {
	switch {
	case f.Has(noxflags.GameModeKOTR):
		return lobby.ModeKOTR
	case f.Has(noxflags.GameModeCTF):
		return lobby.ModeCTF
	case f.Has(noxflags.GameModeFlagBall):
		return lobby.ModeFlagBall
	case f.Has(noxflags.GameModeChat):
		return lobby.ModeChat
	case f.Has(noxflags.GameModeArena):
		return lobby.ModeArena
	case f.Has(noxflags.GameModeElimination):
		return lobby.ModeElimination
	case f.Has(noxflags.GameModeQuest):
		return lobby.ModeQuest
	case f.Has(noxflags.GameModeCoop):
		return lobby.ModeCoop
	}
	return lobby.ModeCustom
}
